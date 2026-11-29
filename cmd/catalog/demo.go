package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

var demoSteps = []struct{ Fixture, Label string }{
	{"b-new", "Pierwsze publikacje drugiego biura"},
	{"a-new", "Nowe oferty na Woli"},
	{"b-update", "Obniżka ceny B-501"},
	{"b-withdraw", "Wycofanie B-501"},
	{"a-withdraw", "Wycofanie A-101"},
}

var errFutureStep = errors.New("requested demo step is ahead of the current step")

type demoPanel struct {
	Step, Total, Unread int
	Status, Label, CSRF string
	Done                bool
	CanRetry            bool
}

type notification struct {
	ID         int64
	PriceGrosz int64
	Names      []string
	Read       bool
}

type inboxPage struct {
	Items []notification
	CSRF  string
}

func (s searchPages) registerDemoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /demo/import", s.importDemo)
	mux.HandleFunc("GET /demo/status", s.demoStatus)
	mux.HandleFunc("GET /alerty", s.inbox)
	mux.HandleFunc("POST /alerty/{id}/otworz", s.openAlert)
}

func (s searchPages) demoPanel(ctx context.Context, session demoSession) (demoPanel, error) {
	panel := demoPanel{Total: len(demoSteps), CSRF: session.CSRF}
	err := s.db.QueryRow(ctx, `
		SELECT session.next_step, COALESCE(batch.status, ''),
			COALESCE(batch.error_code = 'attempts_exhausted', false),
			(SELECT count(*) FROM notifications WHERE session_id = session.id AND read_at IS NULL)
		FROM demo_sessions AS session
		LEFT JOIN import_batches AS batch
			ON batch.session_id = session.id AND batch.demo_step = session.next_step
		WHERE session.id = $1
	`, session.ID).Scan(&panel.Step, &panel.Status, &panel.CanRetry, &panel.Unread)
	if err != nil {
		return demoPanel{}, err
	}
	panel.Done = panel.Step >= len(demoSteps)
	if !panel.Done {
		panel.Label = demoSteps[panel.Step].Label
	}
	return panel, nil
}

func (s searchPages) demoStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "private, no-store")
	session, err := s.session(ctx, w, r, sessionPassive)
	if errors.Is(err, errNoDemoSession) {
		http.Error(w, "Sesja demo wygasła.", http.StatusUnauthorized)
		return
	}
	if err != nil {
		propertyReadError(w, err)
		return
	}
	panel, err := s.demoPanel(ctx, session)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	render(w, s.pages, "demo-panel", panel)
}

func (s searchPages) importDemo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	session, ok := s.formSession(ctx, w, r)
	if !ok {
		return
	}
	step, err := strconv.Atoi(r.PostForm.Get("step"))
	if err != nil || step < 0 || step >= len(demoSteps) {
		http.Error(w, "Nieznany krok demonstracji.", http.StatusBadRequest)
		return
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var current int
		if err := tx.QueryRow(ctx, "SELECT next_step FROM demo_sessions WHERE id = $1 FOR UPDATE", session.ID).Scan(&current); err != nil {
			return err
		}
		if step < current {
			return nil
		}
		if step > current {
			return errFutureStep
		}
		status, err := queueFixture(ctx, tx, session.ID, &step, demoSteps[step].Fixture)
		if err == nil && status == "failed" {
			_, err = tx.Exec(ctx, `
				UPDATE import_batches SET status = 'pending', attempts = 0, finished_at = NULL, error_code = NULL
				WHERE session_id = $1 AND demo_step = $2 AND status = 'failed' AND error_code = 'attempts_exhausted'
			`, session.ID, step)
		}
		return err
	})
	if errors.Is(err, errFutureStep) {
		http.Error(w, "Najpierw ukończ bieżący krok demonstracji.", http.StatusConflict)
		return
	}
	if err != nil {
		propertyReadError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s searchPages) inbox(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "private, no-store")
	session, err := s.session(ctx, w, r, sessionCreate)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, price_grosz, search_names, read_at IS NOT NULL
		FROM notifications WHERE session_id = $1 ORDER BY id DESC
	`, session.ID)
	if err != nil {
		propertyReadError(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (notification, error) {
		var item notification
		err := row.Scan(&item.ID, &item.PriceGrosz, &item.Names, &item.Read)
		return item, err
	})
	if err != nil {
		propertyReadError(w, err)
		return
	}
	render(w, s.pages, "inbox.html", inboxPage{Items: items, CSRF: session.CSRF})
}

func (s searchPages) openAlert(w http.ResponseWriter, r *http.Request) {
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
	var propertyID string
	err = s.db.QueryRow(ctx, `
		UPDATE notifications SET read_at = COALESCE(read_at, now())
		WHERE session_id = $1 AND id = $2 RETURNING property_id
	`, session.ID, id).Scan(&propertyID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		propertyReadError(w, err)
		return
	}
	http.Redirect(w, r, "/mieszkania/"+url.PathEscape(propertyID), http.StatusSeeOther)
}
