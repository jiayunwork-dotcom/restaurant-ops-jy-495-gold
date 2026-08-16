package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"

	"restaurant-ops/internal/metrics"
	"restaurant-ops/internal/parse"
	"restaurant-ops/internal/report"
)

// usageError marks errors that should cause a usage exit code (2) rather than
// a generic runtime exit code (1).
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error  { return e.err }

func main() {
	if err := run(os.Args[1:]); err != nil {
		if _, ok := err.(*usageError); ok {
			fmt.Fprintln(os.Stderr, "usage error:", err)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run parses flags and wires the internal packages together. It never panics.
func run(args []string) error {
	fs := flag.NewFlagSet("restaurant-ops", flag.ContinueOnError)
	input := fs.String("input", "", "path to CSV input file (reads stdin if omitted)")
	help := fs.Bool("help", false, "print usage and exit")
	if err := fs.Parse(args); err != nil {
		return &usageError{err}
	}
	if *help {
		fs.Usage()
		return nil
	}

	var r io.Reader
	if *input == "" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("reading stdin: %w", err)
		}
		if len(data) == 0 {
			return &usageError{fmt.Errorf("no input provided: pass -input <path> or pipe CSV via stdin")}
		}
		r = bytes.NewReader(data)
	} else {
		f, err := os.Open(*input)
		if err != nil {
			return fmt.Errorf("cannot open input %q: %w", *input, err)
		}
		defer f.Close()
		r = f
	}

	recs, err := parse.ParseRecords(r)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	total := metrics.TotalRevenue(recs)
	ranking := metrics.Ranking(recs)
	top, err := report.TopN(recs, 5)
	if err != nil {
		return fmt.Errorf("report: %w", err)
	}
	mix := report.MixByStore(recs)

	fmt.Printf("Total revenue: %.2f\n", total)
	fmt.Printf("Stores ranked (by revenue desc): %v\n", ranking)
	fmt.Println("Top stores:")
	for _, s := range top {
		fmt.Printf("  #%d %-12s %.2f\n", s.Rank, s.Store, s.Revenue)
	}
	fmt.Println("Revenue mix:")
	for _, s := range ranking {
		fmt.Printf("  %-12s %.4f\n", s, mix[s])
	}
	return nil
}
