package dwgo

import (
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestNumericStringCoercionFormat(t *testing.T) {
	for _, tc := range []struct {
		name, expr, want string
	}{
		{"fraction padding", `1.2 as String {format: "0.00"}`, "1.20"},
		{"leading decimal in pattern", `22 as String {format: ".00"}`, "22.00"},
		{"integer padding", `12 as String {format: "0000"}`, "0012"},
		{"optional fraction", `12.30 as String {format: "##.##"}`, "12.3"},
		{"mixed fraction", `12.30 as String {format: "0.00##"}`, "12.30"},
		{"whole with optional fraction", `12 as String {format: "0.##"}`, "12"},
		{"pattern size boundary", `1 as String {format: "` + strings.Repeat("0", 256) + `"}`, strings.Repeat("0", 255) + "1"},
		{"zero with hash", `0 as String {format: "#"}`, "0"},
		{"group width from last separator", `1234567.2 as String {format: "#,##,##0.00"}`, "1,234,567.20"},
		{"grouping after rounding", `999.995 as String {format: "#,##0.00"}`, "1,000.00"},
		{"round tie down exactly", `9007199254740993.245 as String {format: "0.00"}`, "9007199254740993.24"},
		{"negative tie up in magnitude", `-1.235 as String {format: "0.00"}`, "-1.24"},
		{"half up", `1.245 as String {format: "0.00", roundMode: "HALF_UP"}`, "1.25"},
		{"half down", `1.235 as String {format: "0.00", roundMode: "HALF_DOWN"}`, "1.23"},
		{"up", `1.231 as String {format: "0.00", roundMode: "UP"}`, "1.24"},
		{"down", `-1.239 as String {format: "0.00", roundMode: "DOWN"}`, "-1.23"},
		{"ceiling", `-1.239 as String {format: "0.00", roundMode: "CEILING"}`, "-1.23"},
		{"floor", `-1.231 as String {format: "0.00", roundMode: "FLOOR"}`, "-1.24"},
		{"below one", `0.5 as String {format: ".00"}`, ".50"},
		{"negative rounded to zero", `-0.001 as String {format: "0.00"}`, "-0.00"},
		{"exponent input", `1.234e3 as String {format: "#,##0.00"}`, "1,234.00"},
		{"no format", `1.20 as String`, "1.20"},
		{"empty format", `1.20 as String {format: ""}`, "1.20"},
		{"null format", `1.20 as String {format: null}`, "1.20"},
		{"string input", `"1.2" as String {format: "0.00"}`, "1.2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Execute(t.Context(), dataweave.Request{Source: "output text/plain\n---\n" + tc.expr})
			if err != nil {
				t.Fatal(err)
			}
			if string(result.Data) != tc.want {
				t.Fatalf("output = %q, want %q", result.Data, tc.want)
			}
		})
	}
}

func TestNumericStringCoercionFormatDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		options, want string
	}{
		{`format: "0.0.0"`, "unsupported number format"},
		{`format: "0,,000"`, "unsupported number format"},
		{`format: "0#"`, "unsupported number format"},
		{`format: "0.0%"`, "unsupported number format"},
		{`format: "0.0E0"`, "unsupported number format"},
		{`format: "0.0;[0.0]"`, "unsupported number format"},
		{`format: 100`, "format option must be a String"},
		{`format: "0.00", locale: "es"`, "unsupported locale"},
		{`format: "0.00", roundMode: "nearest"`, "unsupported roundMode"},
		{`format: ` + strconv.Quote(strings.Repeat("0", 257)), "number format exceeds size limit"},
	} {
		t.Run(tc.options, func(t *testing.T) {
			_, err := Execute(t.Context(), dataweave.Request{Source: "output text/plain\n---\n1.25 as String {" + tc.options + "}"})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
