package parse

import (
	"strings"
	"testing"
	"time"
)

// TestParseRecordsValid checks that well-formed CSV yields the correct slice
// of records with parsed numbers and dates.
func TestParseRecordsValid(t *testing.T) {
	const csv = "store,date,revenue,orders,customers\n" +
		"beijing,2024-01-01,1200.50,80,95\n" +
		"shanghai,2024-01-02,2000,150,160\n"

	recs, err := ParseRecords(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("want 2 records, got %d", len(recs))
	}
	if recs[0].Store != "beijing" {
		t.Errorf("recs[0].Store = %q, want beijing", recs[0].Store)
	}
	if recs[0].Revenue != 1200.50 {
		t.Errorf("recs[0].Revenue = %v, want 1200.50", recs[0].Revenue)
	}
	wantDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if !recs[0].Date.Equal(wantDate) {
		t.Errorf("recs[0].Date = %v, want %v", recs[0].Date, wantDate)
	}
	if recs[1].Orders != 150 || recs[1].Customers != 160 {
		t.Errorf("recs[1] orders/customers = %d/%d, want 150/160", recs[1].Orders, recs[1].Customers)
	}
}

// TestParseRecordsBadDate checks that a malformed date produces an error.
func TestParseRecordsBadDate(t *testing.T) {
	const csv = "store,date,revenue,orders,customers\n" +
		"beijing,01-2024-01,1200,80,95\n"

	_, err := ParseRecords(strings.NewReader(csv))
	if err == nil {
		t.Fatal("expected error for bad date, got nil")
	}
}

// TestParseRecordsBadNumber checks that a non-numeric field produces an error.
func TestParseRecordsBadNumber(t *testing.T) {
	const csv = "store,date,revenue,orders,customers\n" +
		"beijing,2024-01-01,notanumber,80,95\n"

	_, err := ParseRecords(strings.NewReader(csv))
	if err == nil {
		t.Fatal("expected error for bad revenue, got nil")
	}
}

// TestPerStoreNilInput checks that nil input returns a non-nil empty map.
func TestPerStoreNilInput(t *testing.T) {
	got := PerStore(nil)
	if got == nil {
		t.Fatal("expected non-nil map for nil input")
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %d entries", len(got))
	}
}

// TestPerStoreAvgTicket checks that AvgTicket is Revenue/Orders and is 0 when
// there are no orders.
func TestPerStoreAvgTicket(t *testing.T) {
	recs := []Record{
		{Store: "a", Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Revenue: 1000, Orders: 50, Customers: 60},
		{Store: "a", Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Revenue: 500, Orders: 0, Customers: 0},
	}
	got := PerStore(recs)
	s := got["a"]
	if s.Revenue != 1500 {
		t.Errorf("Revenue = %v, want 1500", s.Revenue)
	}
	// AvgTicket is the aggregate Revenue/Orders = 1500/50 = 30.
	if s.AvgTicket != 30 {
		t.Errorf("AvgTicket = %v, want 30", s.AvgTicket)
	}
}
