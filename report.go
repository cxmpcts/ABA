package main

import (
	"strings"
	"testing"
	"time"
)

func TestFlattenPreservesValuesAndHidesPrivateFields(t *testing.T) {
	v := struct {
		Schema  int    `json:"schema"`
		Private string `json:"-"`
		hidden  string
		Count   uint64    `json:"count"`
		When    time.Time `json:"when"`
		Missing *int      `json:"missing"`
		Items   []string  `json:"items"`
	}{Schema: 1, Private: "SECRET", hidden: "HIDDEN", Count: 9007199254740993, When: time.Date(2026, 12, 3, 1, 2, 3, 0, time.UTC)}
	rows := flatten(v)
	got := map[string]string{}
	for _, r := range rows {
		got[r.name] = r.value
		if strings.Contains(r.value, "SECRET") || strings.Contains(r.value, "HIDDEN") {
			t.Fatal("private field exposed")
		}
	}
	if len(rows) != 4 || got["count"] != "9007199254740993" || got["when"] != "2026-12-03T01:02:03Z" || got["missing"] != "Unavailable" || got["items"] != "None" {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}
func TestPaginationBoundaries(t *testing.T) {
	for _, tc := range []struct{ page, total, start, end, normalized int }{{0, 0, 0, 0, 0}, {0, 26, 0, 25, 0}, {1, 26, 25, 26, 1}, {10, 26, 25, 26, 1}, {-1, 26, 0, 25, 0}, {2, 50, 25, 50, 1}} {
		a, b, p := pageBounds(tc.page, tc.total)
		if a != tc.start || b != tc.end || p != tc.normalized {
			t.Fatalf("%+v: %d,%d,%d", tc, a, b, p)
		}
	}
}
func BenchmarkFlattenHistoryPage(b *testing.B) {
	type row struct {
		ID    string `json:"id"`
		Count int    `json:"count"`
	}
	rows := make([]row, 25)
	for i := range rows {
		rows[i] = row{"example-alert", i}
	}
	b.ReportAllocs()
	for b.Loop() {
		flatten(rows)
	}
}
