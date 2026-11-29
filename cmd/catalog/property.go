package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type publication struct {
	CardID, SourceID, ExternalID, District string
	PriceGrosz, AreaCM2                    int64
	Rooms                                  int
	Active                                 bool
	PreviousPrice                          *int64
	PriceChangedAt                         string
}

type propertyDetail struct {
	Selected     publication
	Publications []publication
	ActiveCount  int
	PriceGap     int64
}

const publicationFields = `
	SELECT l.canonical_id, l.source_id, l.external_id, l.district, l.price_grosz,
		l.area_cm2, l.rooms, l.active, change.previous_price_grosz,
		COALESCE(to_char(change.recorded_at AT TIME ZONE 'Europe/Warsaw', 'YYYY-MM-DD HH24:MI'), '')
	FROM listings AS l
	LEFT JOIN LATERAL (
		SELECT previous_price_grosz, recorded_at FROM listing_prices
		WHERE session_id = l.session_id AND listing_id = l.property_id AND previous_price_grosz IS NOT NULL
		ORDER BY revision DESC LIMIT 1
	) AS change ON true
`

func scanPublication(row pgx.CollectableRow) (publication, error) {
	var p publication
	err := row.Scan(&p.CardID, &p.SourceID, &p.ExternalID, &p.District, &p.PriceGrosz,
		&p.AreaCM2, &p.Rooms, &p.Active, &p.PreviousPrice, &p.PriceChangedAt)
	return p, err
}

func (s searchPages) registerPropertyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /mieszkania/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "private, no-store")
		session, err := s.session(ctx, w, r, sessionCreate)
		if err != nil {
			propertyReadError(w, err)
			return
		}
		rows, err := s.db.Query(ctx, publicationFields+`
			WHERE l.session_id = $1 AND l.canonical_id = $2
			ORDER BY l.active DESC, l.price_grosz, l.source_id, l.external_id
		`, session.ID, r.PathValue("id"))
		if err != nil {
			propertyReadError(w, err)
			return
		}
		publications, err := pgx.CollectRows(rows, scanPublication)
		if err != nil {
			propertyReadError(w, err)
			return
		}
		if len(publications) == 0 {
			http.NotFound(w, r)
			return
		}
		detail := propertyDetail{Selected: publications[0], Publications: publications}
		for _, p := range publications {
			if p.Active {
				detail.ActiveCount++
				detail.PriceGap = p.PriceGrosz - detail.Selected.PriceGrosz
			}
		}
		render(w, s.pages, "property.html", detail)
	})

	mux.HandleFunc("GET /publikacje/{source}/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "private, no-store")
		session, err := s.session(ctx, w, r, sessionCreate)
		if err != nil {
			propertyReadError(w, err)
			return
		}
		rows, err := s.db.Query(ctx, publicationFields+`
			WHERE l.session_id = $1 AND l.source_id = $2 AND l.external_id = $3 AND l.canonical_id IS NOT NULL
		`, session.ID, r.PathValue("source"), r.PathValue("id"))
		if err != nil {
			propertyReadError(w, err)
			return
		}
		p, err := pgx.CollectOneRow(rows, scanPublication)
		if err == pgx.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			propertyReadError(w, err)
			return
		}
		render(w, s.pages, "publication.html", p)
	})
}

func propertyReadError(w http.ResponseWriter, err error) {
	slog.Error("load property or publication", "error", err)
	http.Error(w, "Dane są chwilowo niedostępne.", http.StatusServiceUnavailable)
}
