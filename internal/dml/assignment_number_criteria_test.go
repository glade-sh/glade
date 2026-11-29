package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestAssignmentNumberCriteria(t *testing.T) {
	dec := func(s string) storage.Value { return storage.DecimalValue(s) }
	tests := []struct {
		name                        string
		op                          string
		blank                       bool
		value                       storage.Value
		want                        string
		matched, handled, supported bool
	}{
		{"equals integer", "equals", false, storage.IntegerValue(5), "5", true, true, true},
		{"equals list member", "equals", false, dec("2.50"), "1, 2.5 ,9", true, true, true},
		{"equals miss", "equals", false, storage.IntegerValue(5), "4,6", false, true, true},
		{"equals ignores unparsable list member", "equals", false, storage.IntegerValue(5), "x,5", true, true, true},
		{"equals blank", "equals", true, storage.IntegerValue(0), "0", false, true, true},
		{"equals non number", "equals", false, storage.StringValue("a"), "1", false, false, false},
		{"notequal differs", "notequal", false, storage.IntegerValue(5), "4", true, true, true},
		{"notequal same", "notequal", false, storage.IntegerValue(5), "5", false, true, true},
		{"greaterthan", "greaterthan", false, storage.IntegerValue(5), "4", true, true, true},
		{"greaterthan equal", "greaterthan", false, storage.IntegerValue(5), "5", false, true, true},
		{"greaterorequal", "greaterorequal", false, storage.IntegerValue(5), "5", true, true, true},
		{"lessthan", "lessthan", false, dec("1.5"), "2", true, true, true},
		{"lessthan equal", "lessthan", false, dec("2"), "2", false, true, true},
		{"lessorequal", "lessorequal", false, dec("2"), "2", true, true, true},
		{"lessorequal above", "lessorequal", false, dec("3"), "2", false, true, true},
		{"blank notequal", "notequal", true, storage.NullValue(), "1", true, true, true},
		{"blank lessthan", "lessthan", true, storage.NullValue(), "1", true, true, true},
		{"blank lessorequal", "lessorequal", true, storage.NullValue(), "1", true, true, true},
		{"blank greaterthan", "greaterthan", true, storage.NullValue(), "1", false, true, true},
		{"blank greaterorequal", "greaterorequal", true, storage.NullValue(), "1", false, true, true},
		{"list bound not handled", "greaterthan", false, storage.IntegerValue(5), "1,2", false, false, false},
		{"unparsable bound not handled", "lessthan", false, storage.IntegerValue(5), "abc", false, false, false},
		{"non number value not handled", "lessthan", false, storage.BooleanValue(true), "5", false, false, false},
		{"unknown operation not handled", "contains", false, storage.IntegerValue(5), "5", false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			matched, handled, supported := assignmentNumberCriteria(tc.op, tc.blank, tc.value, tc.want)
			if matched != tc.matched || handled != tc.handled || supported != tc.supported {
				t.Fatalf("got (%v,%v,%v), want (%v,%v,%v)", matched, handled, supported, tc.matched, tc.handled, tc.supported)
			}
		})
	}
}

func TestAssignmentNumberParsesDecimalFallbacks(t *testing.T) {
	if n, ok := assignmentNumber(storage.Value{Kind: storage.ValueDecimal, String: " 7.5 "}); !ok || n != 7.5 {
		t.Fatalf("string fallback = %v, %v", n, ok)
	}
	if _, ok := assignmentNumber(storage.DecimalValue("not-a-number")); ok {
		t.Fatal("garbage decimal must not parse")
	}
	if _, ok := assignmentNumber(storage.StringValue("1")); ok {
		t.Fatal("string kind is not numeric")
	}
}
