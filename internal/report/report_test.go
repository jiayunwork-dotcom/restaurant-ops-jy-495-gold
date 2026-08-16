package report

import (
	"testing"
	"time"

	"restaurant-ops/internal/parse"
)

func rec(store string, revenue float64) parse.Record {
	return parse.Record{Store: store, Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Revenue: revenue, Orders: 1, Customers: 1}
}

// TestTopNNegative checks that n <= 0 returns an error.
func TestTopNNegative(t *testing.T) {
	recs := []parse.Record{rec("a", 100), rec("b", 200)}
	if _, err := TopN(recs, 0); err == nil {
		t.Fatal("expected error for n=0, got nil")
	}
	if _, err := TopN(recs, -1); err == nil {
		t.Fatal("expected error for n=-1, got nil")
	}
}

// TestTopNSlice checks ranking correctness and that requesting more stores
// than exist returns all stores without error.
func TestTopNSlice(t *testing.T) {
	recs := []parse.Record{rec("a", 100), rec("b", 300), rec("c", 200)}
	got, err := TopN(recs, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].Store != "b" || got[0].Rank != 1 {
		t.Errorf("top[0] = %+v, want {b, rank 1}", got[0])
	}
	if got[1].Store != "c" || got[1].Rank != 2 {
		t.Errorf("top[1] = %+v, want {c, rank 2}", got[1])
	}

	all, err := TopN(recs, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("len(all) = %d, want 3", len(all))
	}
}

// TestMixByStoreNil checks that nil input returns a non-nil empty map and that
// shares sum to 1.0 for normal input.
func TestMixByStoreNil(t *testing.T) {
	got := MixByStore(nil)
	if got == nil {
		t.Fatal("expected non-nil map for nil input")
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(got))
	}

	recs := []parse.Record{rec("a", 100), rec("b", 300)}
	mix := MixByStore(recs)
	var sum float64
	for _, v := range mix {
		sum += v
	}
	if sum < 0.9999 || sum > 1.0001 {
		t.Errorf("mix shares sum = %v, want ~1.0", sum)
	}
	if mix["b"] != 0.75 {
		t.Errorf("mix[b] = %v, want 0.75", mix["b"])
	}
}

// TestMixByStoreZeroTotal checks the divide-by-zero guard: a zero grand total
// returns a map with all shares at 0 rather than panicking.
func TestMixByStoreZeroTotal(t *testing.T) {
	recs := []parse.Record{rec("a", 0), rec("b", 0)}
	mix := MixByStore(recs)
	if mix["a"] != 0 || mix["b"] != 0 {
		t.Errorf("expected all-zero shares, got %v", mix)
	}
}
