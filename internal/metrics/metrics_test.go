package metrics

import (
	"testing"
	"time"

	"restaurant-ops/internal/parse"
)

func rec(store string, date time.Time, revenue float64) parse.Record {
	return parse.Record{Store: store, Date: date, Revenue: revenue, Orders: 1, Customers: 1}
}

// TestRanking checks that stores are ordered by total revenue descending and
// that equal totals keep input order (stable sort).
func TestRanking(t *testing.T) {
	d1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	recs := []parse.Record{
		rec("a", d1, 100),
		rec("b", d1, 300),
		rec("c", d1, 300),
		rec("a", d2, 100),
	}
	got := Ranking(recs)
	want := []string{"b", "c", "a"}
	if len(got) != len(want) {
		t.Fatalf("ranking length = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ranking[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestGrowthSingleRecord checks that a store with a single record errors.
func TestGrowthSingleRecord(t *testing.T) {
	d := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	recs := []parse.Record{rec("solo", d, 100)}
	if _, err := Growth(recs, "solo"); err == nil {
		t.Fatal("expected error for single record, got nil")
	}
}

// TestGrowthNotFound checks that an absent store errors.
func TestGrowthNotFound(t *testing.T) {
	d := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	recs := []parse.Record{rec("a", d, 100), rec("a", d.AddDate(0, 0, 1), 200)}
	if _, err := Growth(recs, "ghost"); err == nil {
		t.Fatal("expected error for absent store, got nil")
	}
}

// TestGrowthValid checks the period-over-period growth computation:
// latest-date total vs earliest-date total.
func TestGrowthValid(t *testing.T) {
	d1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	recs := []parse.Record{
		{Store: "a", Date: d1, Revenue: 100, Orders: 1, Customers: 1},
		{Store: "a", Date: d1, Revenue: 100, Orders: 1, Customers: 1}, // d1 total = 200
		{Store: "a", Date: d2, Revenue: 300, Orders: 1, Customers: 1}, // d2 total = 300
	}
	got, err := Growth(recs, "a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := (300.0 - 200.0) / 200.0 // 0.5
	if got != want {
		t.Errorf("Growth = %v, want %v", got, want)
	}
}

// TestTotalRevenue checks revenue summation including the empty case.
func TestTotalRevenue(t *testing.T) {
	d := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if TotalRevenue(nil) != 0 {
		t.Error("TotalRevenue(nil) should be 0")
	}
	recs := []parse.Record{rec("a", d, 100), rec("b", d, 250)}
	if got := TotalRevenue(recs); got != 350 {
		t.Errorf("TotalRevenue = %v, want 350", got)
	}
}
