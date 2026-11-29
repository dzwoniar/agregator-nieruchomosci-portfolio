package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFeedFixtures(t *testing.T) {
	for _, test := range []struct {
		name        string
		id          string
		price, area int64
	}{
		{"a-new", "A-201", 68000000, 480000},
		{"b-new", "B-501", 67500000, 504000},
		{"b-update", "B-501", 66500000, 504000},
		{"b-withdraw", "B-501", 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := fixtures[test.name]
			raw, err := feedFixtures.ReadFile(fixture.path)
			if err != nil {
				t.Fatal(err)
			}
			items, err := parseBatch(fixture.source, raw)
			if err != nil {
				t.Fatal(err)
			}
			item := items[0]
			if item.ExternalID != test.id || item.PriceGrosz != test.price || item.AreaCM2 != test.area {
				t.Fatalf("unexpected observation: %+v", item)
			}
			if test.price != 0 && (item.District != "Wola" || item.StreetCode != "DEMO") {
				t.Fatalf("unexpected location: %+v", item)
			}
		})
	}
}

func TestBadSecondRecordRejectsEntireBatch(t *testing.T) {
	raw, err := feedFixtures.ReadFile(fixtures["b-new"].path)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Replace(raw, []byte("71000000"), []byte("invalid"), 1)
	items, err := parseBatch("agency-b", raw)
	if items != nil || err == nil || !strings.Contains(err.Error(), "CSV line 3: invalid price_grosz") {
		t.Fatalf("got items=%v error=%v", items, err)
	}
}
