package main

import (
	"context"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const searchLimit = 3

var errSearchLimit = errors.New("search limit reached")

type searchPages struct {
	db           *pgxpool.Pool
	pages        *template.Template
	secureCookie bool
}

type searchFilters struct {
	District    string
	MaxPricePLN int64
	Rooms       int
}

type savedSearch struct {
	ID      int64
	Name    string
	Filters searchFilters
}

type catalogPage struct {
	Properties []property
	Districts  []string
	Filters    searchFilters
	Saved      []savedSearch
	Edit       *savedSearch
	Session    demoSession
	Demo       demoPanel
	NextURL    string
	Limit      int
}

type pageCursor struct {
	FirstSeen *time.Time
	ID        string
}

func parseFilters(values url.Values) (searchFilters, error) {
	f := searchFilters{District: values.Get("district")}
	if f.District != "" && !slices.Contains(districts, f.District) {
		return searchFilters{}, errors.New("Wybierz dzielnicę z listy.")
	}
	if raw := values.Get("max_price"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 || value > math.MaxInt64/100 {
			return searchFilters{}, errors.New("Podaj dodatni budżet w pełnych złotych.")
		}
		f.MaxPricePLN = value
	}
	if raw := values.Get("rooms"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 20 {
			return searchFilters{}, errors.New("Podaj liczbę pokoi od 1 do 20.")
		}
		f.Rooms = value
	}
	return f, nil
}

func (f searchFilters) Enabled() bool {
	return f.District != "" || f.MaxPricePLN != 0 || f.Rooms != 0
}

func (f searchFilters) URL(after string) string {
	values := url.Values{}
	if f.District != "" {
		values.Set("district", f.District)
	}
	if f.MaxPricePLN != 0 {
		values.Set("max_price", strconv.FormatInt(f.MaxPricePLN, 10))
	}
	if f.Rooms != 0 {
		values.Set("rooms", strconv.Itoa(f.Rooms))
	}
	if after != "" {
		values.Set("after", after)
	}
	if len(values) == 0 {
		return "/"
	}
	return "/?" + values.Encode()
}

func decodeCursor(raw string) (pageCursor, error) {
	if raw == "" {
		return pageCursor{}, nil
	}
	if len(raw) <= 512 {
		data, err := base64.RawURLEncoding.DecodeString(raw)
		var cursor pageCursor
		if err == nil && json.Unmarshal(data, &cursor) == nil &&
			cursor.FirstSeen != nil && !cursor.FirstSeen.IsZero() && cursor.ID != "" && len(cursor.ID) <= 180 {
			return cursor, nil
		}
	}
	return pageCursor{}, errors.New("Nieprawidłowa strona wyników.")
}

func scanSearch(row pgx.CollectableRow) (savedSearch, error) {
	var saved savedSearch
	err := row.Scan(&saved.ID, &saved.Name, &saved.Filters.District, &saved.Filters.MaxPricePLN, &saved.Filters.Rooms)
	saved.Filters.MaxPricePLN /= 100
	return saved, err
}

func (s searchPages) catalog(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "private, no-store")
	values := r.URL.Query()
	filters, err := parseFilters(values)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	after, err := decodeCursor(values.Get("after"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	session, err := s.session(ctx, w, r, sessionCreate)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, name, district, max_price_grosz, rooms
		FROM saved_searches WHERE session_id = $1 ORDER BY id
	`, session.ID)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	saved, err := pgx.CollectRows(rows, scanSearch)
	if err != nil {
		propertyReadError(w, err)
		return
	}

	page := catalogPage{Districts: districts, Filters: filters, Saved: saved, Session: session, Limit: searchLimit}
	page.Demo, err = s.demoPanel(ctx, session)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	if raw := values.Get("edit"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		index := slices.IndexFunc(saved, func(search savedSearch) bool { return search.ID == id })
		if err != nil || index < 0 {
			http.NotFound(w, r)
			return
		}
		page.Edit = &saved[index]
		page.Filters = page.Edit.Filters
		after = pageCursor{}
	}
	page.Properties, err = listProperties(ctx, s.db, session.ID, page.Filters, after)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	if len(page.Properties) > propertyPageSize {
		page.Properties = page.Properties[:propertyPageSize]
		last := page.Properties[propertyPageSize-1]
		raw, err := json.Marshal(pageCursor{FirstSeen: &last.FirstSeen, ID: last.ID})
		if err != nil {
			propertyReadError(w, err)
			return
		}
		page.NextURL = page.Filters.URL(base64.RawURLEncoding.EncodeToString(raw))
	}
	render(w, s.pages, "catalog.html", page)
}

func (s searchPages) formSession(ctx context.Context, w http.ResponseWriter, r *http.Request) (demoSession, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Nieprawidłowy formularz.", http.StatusBadRequest)
		return demoSession{}, false
	}
	session, err := s.session(ctx, w, r, sessionRequire)
	if err != nil && !errors.Is(err, errNoDemoSession) {
		propertyReadError(w, err)
		return demoSession{}, false
	}
	if err != nil || !hmac.Equal([]byte(session.CSRF), []byte(r.PostForm.Get("csrf"))) {
		http.Error(w, "Sesja wygasła lub formularz jest nieaktualny. Otwórz katalog ponownie.", http.StatusForbidden)
		return demoSession{}, false
	}
	return session, true
}

func (s searchPages) save(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session, ok := s.formSession(ctx, w, r)
	if !ok {
		return
	}
	filters, err := parseFilters(r.PostForm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if !utf8.ValidString(name) || name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsRune(name, 0) {
		http.Error(w, "Podaj nazwę wyszukiwania od 1 do 60 znaków.", http.StatusBadRequest)
		return
	}
	if id := r.PathValue("id"); id != "" {
		searchID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		result, err := s.db.Exec(ctx, `
			UPDATE saved_searches SET name = $3, district = $4, max_price_grosz = $5, rooms = $6
			WHERE session_id = $1 AND id = $2
		`, session.ID, searchID, name, filters.District, filters.MaxPricePLN*100, filters.Rooms)
		if err != nil {
			propertyReadError(w, err)
			return
		}
		if result.RowsAffected() == 0 {
			http.NotFound(w, r)
			return
		}
	} else if err := s.createSearch(ctx, session.ID, name, filters); errors.Is(err, errSearchLimit) {
		http.Error(w, "Możesz zapisać maksymalnie trzy wyszukiwania.", http.StatusConflict)
		return
	} else if err != nil {
		propertyReadError(w, err)
		return
	}
	http.Redirect(w, r, filters.URL(""), http.StatusSeeOther)
}

func (s searchPages) createSearch(ctx context.Context, sessionID int64, name string, filters searchFilters) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Serialize inserts for the same session across requests and app processes.
		var lockedID int64
		if err := tx.QueryRow(ctx, "SELECT id FROM demo_sessions WHERE id = $1 FOR UPDATE", sessionID).Scan(&lockedID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM saved_searches WHERE session_id = $1", lockedID).Scan(&count); err != nil {
			return err
		}
		if count >= searchLimit {
			return errSearchLimit
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO saved_searches (session_id, name, district, max_price_grosz, rooms)
			VALUES ($1, $2, $3, $4, $5)
		`, lockedID, name, filters.District, filters.MaxPricePLN*100, filters.Rooms)
		return err
	})
}

func (s searchPages) remove(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session, ok := s.formSession(ctx, w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	result, err := s.db.Exec(ctx, "DELETE FROM saved_searches WHERE session_id = $1 AND id = $2", session.ID, id)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	if result.RowsAffected() == 0 {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
