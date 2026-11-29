package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type limitedWriter struct{ remaining int }

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.remaining <= 0 {
		return 0, errors.New("write failed")
	}
	w.remaining--
	return len(p), nil
}

func sampleTextReport() Report {
	hot := make([]Entry, 0, 10)
	for i := 0; i < 10; i++ {
		hot = append(hot, Entry{Name: "event" + string(rune('A'+i)), Count: i + 1, Rows: i, DurationMS: int64(i * 2)})
	}
	hot[0].Name = "a.very.long.event.name.that.exceeds.the.column"
	return Report{
		Events:      42,
		WallClockMS: 17,
		Hot:         hot,
		Limits:      LimitAttribution{SOQLQueries: 2, SOQLRows: 30, DML: 1, DMLRows: 5, Callouts: 3, CPUTimeMS: 9, HeapSize: 2048},
	}
}

func TestWriteTextRendersSummaryHotEventsAndNextStep(t *testing.T) {
	var out bytes.Buffer
	if err := WriteText(&out, sampleTextReport(), " run.log "); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"Glade debug profile\n",
		"Events: 42\n",
		"SOQL queries    2 query / 30 rows",
		"DML statements  1 statement / 5 rows",
		"Callouts        3",
		"CPU             9ms",
		"Wall clock      17ms",
		"Heap            2048 bytes",
		"Hot events:",
		"a.very.long.event.n... ",
		"Next:\n  glade debug explain --log  run.log  --project .\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "eventI") || strings.Contains(text, "eventJ") {
		t.Errorf("only the eight hottest events are listed:\n%s", text)
	}
}

func TestWriteTextWithoutHotEventsOrLog(t *testing.T) {
	var out bytes.Buffer
	if err := WriteText(&out, Report{Events: 1}, "  "); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Hot events") || strings.Contains(out.String(), "Next:") {
		t.Fatalf("unexpected sections:\n%s", out.String())
	}
}

func TestWriteTextPropagatesWriteErrors(t *testing.T) {
	counter := &limitedWriter{remaining: 1 << 20}
	if err := WriteText(counter, sampleTextReport(), "run.log"); err != nil {
		t.Fatal(err)
	}
	writes := 1<<20 - counter.remaining
	for n := 0; n < writes; n++ {
		if err := WriteText(&limitedWriter{remaining: n}, sampleTextReport(), "run.log"); err == nil {
			t.Fatalf("write %d: expected an error", n)
		}
	}
}

func TestWriteJSONRoundTrips(t *testing.T) {
	var out bytes.Buffer
	if err := WriteJSON(&out, Report{Format: "x", Events: 3, Hot: []Entry{{Name: "n", Count: 1}}}); err != nil {
		t.Fatal(err)
	}
	var decoded Report
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Events != 3 || len(decoded.Hot) != 1 || decoded.Hot[0].Name != "n" || !strings.Contains(out.String(), "\n  ") {
		t.Fatalf("decoded = %+v, raw %q", decoded, out.String())
	}
	if err := WriteJSON(&limitedWriter{}, Report{}); err == nil {
		t.Fatal("write errors must propagate")
	}
}

func TestIntArg(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want int
		ok   bool
	}{
		{7, 7, true}, {int64(8), 8, true}, {float64(9.9), 9, true}, {json.Number("10"), 10, true},
		{json.Number("1.5"), 0, false}, {"11", 0, false}, {nil, 0, false},
	} {
		if got, ok := intArg(tc.in); ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("intArg(%#v) = %d,%v want %d,%v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestStringArgHelpers(t *testing.T) {
	args := map[string]any{"s": "  v ", "blank": " ", "n": 3, "strs": []string{" a ", "", "b"}, "anys": []any{"c", 4, " ", " d "}, "none": []string{" "}}
	if v, ok := stringArg(args, "s"); !ok || v != "v" {
		t.Errorf("stringArg = %q %v", v, ok)
	}
	for _, key := range []string{"blank", "n", "missing"} {
		if _, ok := stringArg(args, key); ok {
			t.Errorf("stringArg(%q) must fail", key)
		}
	}
	if _, ok := stringArg(nil, "s"); ok {
		t.Error("nil args must fail")
	}
	if got, ok := stringSliceArg(args, "strs"); !ok || strings.Join(got, ",") != "a,b" {
		t.Errorf("[]string = %v %v", got, ok)
	}
	if got, ok := stringSliceArg(args, "anys"); !ok || strings.Join(got, ",") != "c,d" {
		t.Errorf("[]any = %v %v", got, ok)
	}
	for _, key := range []string{"none", "n", "missing"} {
		if _, ok := stringSliceArg(args, key); ok {
			t.Errorf("stringSliceArg(%q) must fail", key)
		}
	}
	if _, ok := stringSliceArg(nil, "strs"); ok {
		t.Error("nil args must fail")
	}

	var field string
	setStringField(&field, args, "s")
	setStringField(&field, map[string]any{"s": "other"}, "s")
	if field != "v" {
		t.Errorf("setStringField must not overwrite: %q", field)
	}
	setStringField(nil, args, "s")

	values := appendUniqueString(nil, " x ")
	values = appendUniqueString(values, "x")
	values = appendUniqueString(values, " ")
	values = appendUniqueString(values, "y")
	if strings.Join(values, ",") != "x,y" {
		t.Errorf("appendUniqueString = %v", values)
	}
}
