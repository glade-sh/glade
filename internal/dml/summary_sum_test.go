package dml

import (
	"math"
	"math/big"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSummarySumMatchesRationalAfterEveryRow(t *testing.T) {
	decimal := storage.DecimalValue
	integer := storage.IntegerValue
	for _, tc := range []struct {
		name   string
		values []storage.Value
	}{
		{"signed", []storage.Value{decimal("+009"), integer(-12), decimal("0003"), decimal("-0")}},
		{"fixed scale", []storage.Value{decimal("9.95"), decimal("-10.01"), decimal("+00.06"), decimal("7.00")}},
		{"changing scale", []storage.Value{decimal("0.10"), decimal("0.104"), integer(-1)}},
		{"scaled overflow", []storage.Value{decimal("-92233720368547758.08"), decimal("-0.01")}},
		{"unusual fractions", []storage.Value{decimal(".-1"), decimal("+.3"), decimal("."), decimal("0.2.3"), decimal("01."), decimal("1_2.3")}},
		{"overflow", []storage.Value{integer(math.MaxInt64), decimal("1"), integer(math.MinInt64)}},
		{"underflow", []storage.Value{integer(math.MinInt64), integer(-1), integer(math.MaxInt64)}},
		{"fractional", []storage.Value{integer(8), decimal("0.123456789012345678901"), decimal("2/3"), decimal("-1e-20")}},
		{"wide", []storage.Value{decimal("18446744073709551616"), integer(-1)}},
		{"alternate syntax", []storage.Value{decimal("0x10"), decimal("0b1"), decimal("1_000"), storage.StringValue("-3/8")}},
		{"invalid", []storage.Value{storage.NullValue(), decimal("3"), decimal(" 2"), decimal("2/0"), storage.BooleanValue(true), integer(-2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var acc summaryAccumulator
			var want big.Rat
			var count int64
			for i, value := range tc.values {
				number, valid := summaryNumericRat(value)
				if valid {
					want.Add(&want, number)
					count++
				}
				if got := acc.add("sum", value); got != valid {
					t.Fatalf("row %d accepted = %t, want %t", i, got, valid)
				}
				got, ok := acc.value("sum")
				if !ok || got.Kind != storage.ValueDecimal || got.Decimal != summaryDecimalString(&want) || acc.count != count {
					t.Fatalf("row %d sum = %#v (ok %t, count %d), want %s (count %d)", i, got, ok, acc.count, &want, count)
				}
			}
		})
	}

	t.Run("allocations", func(t *testing.T) {
		values := []storage.Value{
			storage.DecimalValue("12.34"),
			storage.DecimalValue("-2.10"),
			storage.DecimalValue("0.06"),
			storage.DecimalValue("4.25"),
		}
		var acc summaryAccumulator
		// Measure accumulation separately from final decimal formatting.
		allocs := testing.AllocsPerRun(100, func() {
			acc = summaryAccumulator{}
			for _, value := range values {
				acc.add("sum", value)
			}
		})
		got, ok := acc.value("sum")
		if !ok || got.Kind != storage.ValueDecimal || got.Decimal != "14.55" || acc.count != int64(len(values)) {
			t.Fatalf("sum = %#v (ok %t, count %d), want decimal 14.55 (count %d)", got, ok, acc.count, len(values))
		}
		if allocs != 0 {
			t.Fatalf("same-scale SUM accumulation allocated %g times, want 0", allocs)
		}
	})
}
