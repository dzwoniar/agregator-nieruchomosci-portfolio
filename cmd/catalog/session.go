package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const demoCookie = "catalog_session"
const sessionLifetime = 24 * time.Hour

var errNoDemoSession = errors.New("no active demo session")

type demoSession struct {
	ID      int64
	CSRF    string
	Expired bool
}

type sessionMode int

const (
	sessionCreate sessionMode = iota
	sessionRequire
	sessionPassive
)

func (s searchPages) session(ctx context.Context, w http.ResponseWriter, r *http.Request, mode sessionMode) (demoSession, error) {
	var session demoSession
	var token []byte
	cookie, err := r.Cookie(demoCookie)
	if err == nil && len(cookie.Value) == base64.RawURLEncoding.EncodedLen(32) {
		token, err = base64.RawURLEncoding.DecodeString(cookie.Value)
		if err == nil && len(token) == 32 {
			hash := sha256.Sum256(token)
			query := `
				UPDATE demo_sessions SET last_seen_at = now()
				WHERE id > 0 AND token_hash = $1 AND last_seen_at > now() - interval '24 hours'
				RETURNING id`
			if mode == sessionPassive {
				query = `SELECT id FROM demo_sessions
					WHERE id > 0 AND token_hash = $1 AND last_seen_at > now() - interval '24 hours'`
			}
			err = s.db.QueryRow(ctx, query, hash[:]).Scan(&session.ID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return demoSession{}, err
			}
			session.Expired = errors.Is(err, pgx.ErrNoRows)
		}
	}
	if session.ID == 0 {
		if mode != sessionCreate {
			return demoSession{}, errNoDemoSession
		}
		token = make([]byte, 32)
		rand.Read(token)
		hash := sha256.Sum256(token)
		err = createDemoSession(ctx, s.db, hash[:], &session.ID)
		if err != nil {
			return demoSession{}, err
		}
	}

	mac := hmac.New(sha256.New, token)
	mac.Write([]byte("catalog:saved-search-form"))
	session.CSRF = base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if mode != sessionPassive {
		http.SetCookie(w, &http.Cookie{
			Name: demoCookie, Value: base64.RawURLEncoding.EncodeToString(token), Path: "/",
			HttpOnly: true, Secure: r.TLS != nil || s.secureCookie, SameSite: http.SameSiteLaxMode,
			MaxAge: int(sessionLifetime.Seconds()),
		})
	}
	return session, nil
}

func createDemoSession(ctx context.Context, db *pgxpool.Pool, hash []byte, id *int64) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "INSERT INTO demo_sessions (token_hash) VALUES ($1) RETURNING id", hash).Scan(id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "SELECT seed_demo_catalog($1)", *id)
		return err
	})
}

func cleanupDemoSessions(ctx context.Context, db *pgxpool.Pool) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		cleanup, cancel := context.WithTimeout(ctx, 5*time.Second)
		_, err := db.Exec(cleanup, "DELETE FROM demo_sessions WHERE id > 0 AND last_seen_at <= now() - interval '24 hours'")
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("clean up expired demo sessions", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
