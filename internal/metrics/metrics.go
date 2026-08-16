package metrics

import (
	"fmt"
	"sort"
	"time"

	"restaurant-ops/internal/parse"
)

// Ranking returns store names sorted by total revenue descending.
// The sort is stable so stores with equal revenue keep their input order.
func Ranking(recs []parse.Record) []string {
	totals := make(map[string]float64)
	seen := make(map[string]bool)
	order := make([]string, 0, len(recs))

	for _, r := range recs {
		if !seen[r.Store] {
			seen[r.Store] = true
			order = append(order, r.Store)
		}
		totals[r.Store] += r.Revenue
	}

	names := append([]string(nil), order...)
	sort.SliceStable(names, func(i, j int) bool {
		return totals[names[i]] > totals[names[j]]
	})
	return names
}

// Growth computes period-over-period revenue growth for a single store:
// (total revenue on the latest date - total revenue on the earliest date) /
// total revenue on the earliest date.
// It returns an error if the store is absent, has only a single record, or
// only has records on a single date.
func Growth(recs []parse.Record, store string) (float64, error) {
	byDate := make(map[time.Time][]parse.Record)
	count := 0
	for _, r := range recs {
		if r.Store != store {
			continue
		}
		byDate[r.Date] = append(byDate[r.Date], r)
		count++
	}
	if count == 0 {
		return 0, fmt.Errorf("store %q not found", store)
	}
	if count == 1 {
		return 0, fmt.Errorf("store %q has only a single record; cannot compute growth", store)
	}

	var minD, maxD time.Time
	first := true
	for d := range byDate {
		if first || d.Before(minD) {
			minD = d
			first = false
		}
		if d.After(maxD) {
			maxD = d
		}
	}
	if minD.Equal(maxD) {
		return 0, fmt.Errorf("store %q has records only on a single date; cannot compute growth", store)
	}

	firstTotal := sumRecords(byDate[minD])
	lastTotal := sumRecords(byDate[maxD])
	if firstTotal == 0 {
		return 0, fmt.Errorf("cannot compute growth: base revenue for %q is zero", store)
	}
	return (lastTotal - firstTotal) / firstTotal, nil
}

// TotalRevenue returns the sum of revenue across all records.
func TotalRevenue(recs []parse.Record) float64 {
	var total float64
	for _, r := range recs {
		total += r.Revenue
	}
	return total
}

func sumRecords(recs []parse.Record) float64 {
	var t float64
	for _, r := range recs {
		t += r.Revenue
	}
	return t
}
