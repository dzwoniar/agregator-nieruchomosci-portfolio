package main

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql templates/*.html static/*
var assets embed.FS

type property struct {
	ID, District string
	PriceGrosz   int64
	AreaCM2      int64
	Rooms        int
	Sources      int
	FirstSeen    time.Time
}

func migrate(ctx context.Context, db *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// Concurrent starts must check migration state in the same order.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(8254613501)"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY)
		`); err != nil {
			return err
		}

		for _, version := range []string{"001_catalog", "002_import", "003_property_cards", "004_saved_searches", "005_demo_alerts", "006_catalog_read_path"} {
			var applied bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", version).Scan(&applied); err != nil {
				return err
			}
			if applied {
				continue
			}
			migration, err := assets.ReadFile("migrations/" + version + ".sql")
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(migration)); err != nil {
				return fmt.Errorf("migration %s: %w", version, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
				return err
			}
		}
		return nil
	})
}

func catalogHandler(db *pgxpool.Pool, secureCookie bool) http.Handler {
	pages := template.Must(template.New("pages").Funcs(template.FuncMap{
		"price": formatPrice,
		"area":  formatArea,
	}).ParseFS(assets, "templates/*.html"))

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(assets))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			http.Error(w, "Baza danych niedostępna", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	searches := searchPages{db: db, pages: pages, secureCookie: secureCookie}
	mux.HandleFunc("GET /{$}", searches.catalog)
	mux.HandleFunc("POST /wyszukiwania", searches.save)
	mux.HandleFunc("POST /wyszukiwania/{id}", searches.save)
	mux.HandleFunc("POST /wyszukiwania/{id}/usun", searches.remove)
	searches.registerPropertyRoutes(mux)
	searches.registerDemoRoutes(mux)
	return mux
}

func render(w http.ResponseWriter, pages *template.Template, name string, data any) {
	var html bytes.Buffer
	if err := pages.ExecuteTemplate(&html, name, data); err != nil {
		slog.Error("render template", "template", name, "error", err)
		http.Error(w, "Nie udało się wyświetlić strony.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = html.WriteTo(w)
}

const propertyPageSize = 20

func listProperties(ctx context.Context, db *pgxpool.Pool, sessionID int64, filters searchFilters, after pageCursor) ([]property, error) {
	rows, err := db.Query(ctx, `
		SELECT canonical_id, district, price_grosz, area_cm2, rooms, sources, first_seen_at
		FROM active_property_cards
		WHERE session_id = $7
			AND ($1::text = '' OR district = $1)
			AND ($2::bigint = 0 OR price_grosz <= $2)
			AND ($3::smallint = 0 OR rooms = $3)
			AND ($4::timestamptz IS NULL OR (first_seen_at, canonical_id) < ($4, $5))
		ORDER BY first_seen_at DESC, canonical_id DESC
		LIMIT $6
	`, filters.District, filters.MaxPricePLN*100, filters.Rooms, after.FirstSeen, after.ID, propertyPageSize+1, sessionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (property, error) {
		var p property
		err := row.Scan(&p.ID, &p.District, &p.PriceGrosz, &p.AreaCM2, &p.Rooms, &p.Sources, &p.FirstSeen)
		return p, err
	})
}

func formatPrice(grosz int64) string {
	digits := strconv.FormatInt(grosz/100, 10)
	for position := len(digits) - 3; position > 0; position -= 3 {
		digits = digits[:position] + " " + digits[position:]
	}
	if remainder := grosz % 100; remainder != 0 {
		digits += fmt.Sprintf(",%02d", remainder)
	}
	return digits + " zł"
}

func formatArea(cm2 int64) string {
	whole, hundredths := cm2/10000, cm2%10000/100
	if hundredths == 0 {
		return strconv.FormatInt(whole, 10) + " m²"
	}
	return fmt.Sprintf("%d,%02d m²", whole, hundredths)
}
