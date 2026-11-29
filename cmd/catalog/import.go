package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed fixtures/*
var feedFixtures embed.FS

var fixtures = map[string]struct{ path, source string }{
	"a-new":      {"fixtures/a-new.json", "agency-a"},
	"a-withdraw": {"fixtures/a-withdraw.json", "agency-a"},
	"b-new":      {"fixtures/b-new.csv", "agency-b"},
	"b-update":   {"fixtures/b-update.csv", "agency-b"},
	"b-withdraw": {"fixtures/b-withdraw.csv", "agency-b"},
}

var districts = []string{"Bemowo", "Białołęka", "Bielany", "Mokotów", "Ochota", "Praga-Południe", "Praga-Północ",
	"Rembertów", "Śródmieście", "Targówek", "Ursus", "Ursynów", "Wawer", "Wesoła", "Wilanów", "Włochy", "Wola", "Żoliborz"}

var externalIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
var areaPattern = regexp.MustCompile(`^[0-9]+([.,][0-9]{1,2})?$`)

type observation struct {
	ExternalID string `json:"external_id"`
	Revision   int64  `json:"revision"`
	Op         string `json:"op"`
	District   string `json:"district,omitempty"`
	PriceGrosz int64  `json:"price_grosz,omitempty"`
	AreaCM2    int64  `json:"area_cm2,omitempty"`
	Rooms      int    `json:"rooms,omitempty"`
	StreetCode string `json:"street_code,omitempty"`
	Building   string `json:"building_id,omitempty"`
	Unit       string `json:"unit_id,omitempty"`
}

func enqueueFixture(ctx context.Context, db *pgxpool.Pool, name string) error {
	var status string
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var err error
		status, err = queueFixture(ctx, tx, 0, nil, name)
		return err
	})
	if err == nil {
		fmt.Printf("%s: %s\n", name, status)
	}
	return err
}

func queueFixture(ctx context.Context, tx pgx.Tx, sessionID int64, step *int, name string) (string, error) {
	fixture, ok := fixtures[name]
	if !ok {
		return "", fmt.Errorf("unknown fixture %q (use a-new, a-withdraw, b-new, b-update or b-withdraw)", name)
	}
	raw, err := feedFixtures.ReadFile(fixture.path)
	if err != nil {
		return "", err
	}
	items, err := parseBatch(fixture.source, raw)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(raw)
	if _, err := tx.Exec(ctx, `
		INSERT INTO import_batches (session_id, source_id, batch_id, content_hash, items, demo_step)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (session_id, source_id, batch_id) DO NOTHING
	`, sessionID, fixture.source, name, hash[:], items, step); err != nil {
		return "", err
	}
	var status string
	var storedHash []byte
	if err := tx.QueryRow(ctx, `
		SELECT content_hash, status FROM import_batches
		WHERE session_id = $1 AND source_id = $2 AND batch_id = $3
	`, sessionID, fixture.source, name).Scan(&storedHash, &status); err != nil {
		return "", err
	}
	if !bytes.Equal(storedHash, hash[:]) {
		return "", errors.New("batch ID already exists with different content")
	}
	return status, nil
}

func parseBatch(source string, raw []byte) ([]observation, error) {
	if len(raw) > 1<<20 || !utf8.Valid(raw) {
		return nil, errors.New("batch must be UTF-8 and at most 1 MiB")
	}
	var items []observation
	var err error
	switch source {
	case "agency-a":
		items, err = parseAgencyA(raw)
	case "agency-b":
		items, err = parseAgencyB(raw)
	default:
		return nil, fmt.Errorf("unsupported source %q", source)
	}
	if err != nil {
		return nil, err
	}
	if len(items) == 0 || len(items) > 250 {
		return nil, errors.New("batch must have between 1 and 250 records")
	}
	seen := make(map[string]bool, len(items))
	for i, item := range items {
		if seen[item.ExternalID] {
			return nil, fmt.Errorf("record %d: duplicate external ID %q", i+1, item.ExternalID)
		}
		seen[item.ExternalID] = true
	}
	return items, nil
}

func parseAgencyA(raw []byte) ([]observation, error) {
	var feed struct {
		Listings []struct {
			ID       string `json:"id"`
			Version  int64  `json:"version"`
			Action   string `json:"action"`
			District string `json:"district"`
			PLN      int64  `json:"pln"`
			Area     string `json:"area_m2"`
			Rooms    int    `json:"rooms"`
			Street   string `json:"street"`
			Building string `json:"building"`
			Unit     string `json:"unit"`
		} `json:"listings"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&feed); err != nil {
		return nil, fmt.Errorf("JSON: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return nil, errors.New("JSON: expected a single document")
	}
	var items []observation
	for i, row := range feed.Listings {
		item := observation{ExternalID: row.ID, Revision: row.Version, Op: row.Action}
		if row.Action == "upsert" {
			if row.PLN <= 0 || row.PLN > math.MaxInt64/100 {
				return nil, fmt.Errorf("record %d: invalid pln", i+1)
			}
			item.District, item.PriceGrosz, item.Rooms = row.District, row.PLN*100, row.Rooms
			item.StreetCode, item.Building, item.Unit = row.Street, row.Building, row.Unit
		}
		normalized, err := normalize(item, row.Area)
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", i+1, err)
		}
		items = append(items, normalized)
	}
	return items, nil
}

func parseAgencyB(raw []byte) ([]observation, error) {
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = ';'
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{
		"reference", "revision", "operation", "district", "price_grosz",
		"area_m2", "rooms", "street_code", "building_id", "unit_id",
	}) {
		return nil, errors.New("CSV: unexpected header")
	}
	var items []observation
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return items, nil
		}
		if err != nil {
			return nil, fmt.Errorf("CSV: %w", err)
		}
		line, _ := reader.FieldPos(0)
		revision, err := strconv.ParseInt(row[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("CSV line %d: invalid revision", line)
		}
		item := observation{ExternalID: row[0], Revision: revision, Op: row[2]}
		if item.Op == "upsert" {
			item.District, item.StreetCode, item.Building, item.Unit = row[3], row[7], row[8], row[9]
			item.PriceGrosz, err = strconv.ParseInt(row[4], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("CSV line %d: invalid price_grosz", line)
			}
			item.Rooms, err = strconv.Atoi(row[6])
			if err != nil {
				return nil, fmt.Errorf("CSV line %d: invalid rooms", line)
			}
		}
		normalized, err := normalize(item, row[5])
		if err != nil {
			return nil, fmt.Errorf("CSV line %d: %w", line, err)
		}
		items = append(items, normalized)
	}
}

func normalize(item observation, rawArea string) (observation, error) {
	if !externalIDPattern.MatchString(item.ExternalID) || item.Revision <= 0 {
		return observation{}, errors.New("invalid external ID or revision")
	}
	switch item.Op {
	case "withdraw":
		return item, nil
	case "upsert":
	default:
		return observation{}, errors.New("invalid operation")
	}
	index := slices.IndexFunc(districts, func(name string) bool {
		return strings.EqualFold(name, strings.TrimSpace(item.District))
	})
	if index < 0 || item.PriceGrosz <= 0 || item.Rooms < 1 || item.Rooms > 20 {
		return observation{}, errors.New("invalid district, price or room count")
	}
	if !areaPattern.MatchString(rawArea) {
		return observation{}, errors.New("invalid area_m2")
	}
	whole, fraction, _ := strings.Cut(strings.ReplaceAll(rawArea, ",", "."), ".")
	hundredths, err := strconv.ParseInt(whole+(fraction + "00")[:2], 10, 64)
	if err != nil || hundredths <= 0 || hundredths > math.MaxInt64/100 {
		return observation{}, errors.New("area_m2 out of range")
	}
	item.District, item.AreaCM2 = districts[index], hundredths*100
	item.StreetCode = strings.TrimSpace(strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(item.StreetCode)), "UL."))
	item.Building = strings.ToUpper(strings.TrimSpace(item.Building))
	item.Unit = strings.ToUpper(strings.TrimSpace(item.Unit))
	return item, nil
}
