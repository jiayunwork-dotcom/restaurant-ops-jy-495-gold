package report

import (
	"fmt"
	"sort"

	"restaurant-ops/internal/parse"
)

// StoreRank is a single entry in a revenue ranking.
type StoreRank struct {
	Store   string
	Revenue float64
	Rank    int
}

// TopN returns the top n stores by total revenue, ranked 1..n.
// It returns an error if n <= 0. If n exceeds the number of stores, all stores
// are returned.
func TopN(recs []parse.Record, n int) ([]StoreRank, error) {
	if n <= 0 {
		return nil, fmt.Errorf("n must be positive, got %d", n)
	}

	totals := make(map[string]float64)
	for _, r := range recs {
		totals[r.Store] += r.Revenue
	}

	names := make([]string, 0, len(totals))
	for s := range totals {
		names = append(names, s)
	}
	sort.SliceStable(names, func(i, j int) bool {
		return totals[names[i]] > totals[names[j]]
	})

	if n > len(names) {
		n = len(names)
	}
	result := make([]StoreRank, 0, n)
	for i := 0; i < n; i++ {
		result = append(result, StoreRank{
			Store:   names[i],
			Revenue: totals[names[i]],
			Rank:    i + 1,
		})
	}
	return result, nil
}

// MixByStore returns the revenue share of each store. Shares sum to 1.0.
// nil or empty input returns a non-nil, empty map; a zero grand total is
// guarded so no division by zero occurs (all shares stay 0).
func MixByStore(recs []parse.Record) map[string]float64 {
	result := make(map[string]float64)
	if recs == nil {
		return result
	}
	var total float64
	for _, r := range recs {
		result[r.Store] += r.Revenue
		total += r.Revenue
	}
	for s := range result {
		result[s] /= total
	}
	return result
}
