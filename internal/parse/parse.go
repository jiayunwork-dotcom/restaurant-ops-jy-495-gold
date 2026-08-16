package parse

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"
)

// Record is a single daily operations row for one store.
type Record struct {
	Store     string
	Date      time.Time
	Revenue   float64
	Orders    int
	Customers int
}

// StoreStat holds the per-store aggregated statistics.
// Orders/Customers are stored as float64 so AvgTicket can be computed uniformly.
type StoreStat struct {
	Revenue   float64
	Orders    float64
	Customers float64
	AvgTicket float64
}

// expectedHeader is the required CSV header order.
var expectedHeader = []string{"store", "date", "revenue", "orders", "customers"}

// ParseRecords reads CSV from r and returns the parsed records.
// It requires the header "store,date,revenue,orders,customers" and returns an
// error on a malformed row, bad number, or bad date.
func ParseRecords(r io.Reader) ([]Record, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = len(expectedHeader)
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}
	if len(header) != len(expectedHeader) {
		return nil, fmt.Errorf("unexpected header: got %d fields, want %d", len(header), len(expectedHeader))
	}
	for i, h := range header {
		if h != expectedHeader[i] {
			return nil, fmt.Errorf("unexpected header field %q at index %d, want %q", h, i, expectedHeader[i])
		}
	}

	var recs []Record
	line := 2 // header is line 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading row at line %d: %w", line, err)
		}
		if len(row) != len(expectedHeader) {
			return nil, fmt.Errorf("malformed row at line %d: got %d fields, want %d", line, len(row), len(expectedHeader))
		}

		date, err := time.Parse("2006-01-02", row[1])
		if err != nil {
			return nil, fmt.Errorf("bad date %q at line %d: %w", row[1], line, err)
		}
		revenue, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return nil, fmt.Errorf("bad revenue %q at line %d: %w", row[2], line, err)
		}
		orders, err := strconv.Atoi(row[3])
		if err != nil {
			return nil, fmt.Errorf("bad orders %q at line %d: %w", row[3], line, err)
		}
		customers, err := strconv.Atoi(row[4])
		if err != nil {
			return nil, fmt.Errorf("bad customers %q at line %d: %w", row[4], line, err)
		}

		recs = append(recs, Record{
			Store:     row[0],
			Date:      date,
			Revenue:   revenue,
			Orders:    orders,
			Customers: customers,
		})
		line++
	}
	return recs, nil
}

// PerStore aggregates records into per-store statistics.
// nil or empty input returns a non-nil, empty map.
func PerStore(recs []Record) map[string]StoreStat {
	result := make(map[string]StoreStat)
	if recs == nil {
		return result
	}
	for _, r := range recs {
		s := result[r.Store]
		s.Revenue += r.Revenue
		s.Orders += float64(r.Orders)
		s.Customers += float64(r.Customers)
		if s.Orders > 0 {
			s.AvgTicket = s.Revenue / s.Orders
		}
		result[r.Store] = s
	}
	return result
}
