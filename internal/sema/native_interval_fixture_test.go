package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
)

// nativeIntervalRow is one org.tsv row of a frozen-grid fixture, with the
// interval behavior that covers it.
type nativeIntervalRow struct {
	API, Outcome, Behavior string
	Line                   int
}

// readNativeIntervalFixture loads dir/org.tsv (api, route, outcome) and
// dir/intervals.tsv, checks that every interval's cited lines hold its
// expected outcome inside [first_api, last_api], and that the intervals
// cover every org.tsv row exactly once.
func readNativeIntervalFixture(t *testing.T, dir string) []nativeIntervalRow {
	t.Helper()
	read := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		reader.LazyQuotes = true
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	org := read("org.tsv")
	if len(org) < 2 || len(org[0]) != 3 || org[0][0] != "api" || org[0][2] != "outcome" {
		t.Fatalf("%s/org.tsv header = %v", dir, org[0])
	}
	rows := make([]nativeIntervalRow, len(org))
	for i, row := range org[1:] {
		rows[i+1] = nativeIntervalRow{API: row[0], Outcome: row[2], Line: i + 2}
	}
	for _, interval := range read("intervals.tsv")[1:] {
		first, err1 := strconv.Atoi(interval[6])
		last, err2 := strconv.Atoi(interval[7])
		if err1 != nil || err2 != nil || interval[5] != "org.tsv" || first < 2 || last > len(org) || first > last {
			t.Fatalf("bad interval %v", interval)
		}
		for line := first; line <= last; line++ {
			row := &rows[line-1]
			if row.Behavior != "" {
				t.Fatalf("org.tsv:%d is in two intervals", line)
			}
			api, ok1 := apexversion.Major(row.API)
			low, ok2 := apexversion.Major(interval[2])
			high, ok3 := apexversion.Major(interval[3])
			if !ok1 || !ok2 || !ok3 || row.Outcome != interval[4] || api < low || api > high {
				t.Fatalf("org.tsv:%d (%s %q) outside interval %v", line, row.API, row.Outcome, interval)
			}
			row.Behavior = interval[0]
		}
	}
	rows = rows[1:]
	for _, row := range rows {
		if row.Behavior == "" {
			t.Fatalf("org.tsv:%d is in no interval", row.Line)
		}
	}
	return rows
}
