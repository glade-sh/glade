package dwgo

import (
	"errors"
	"mime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestProjectStyleTransforms(t *testing.T) {
	const source = `%dw 2.0
import * from dw::core::Strings
import * from dw::Runtime
output application/json indent=false
var empty = {}
---
{
  names: "book, chair" splitBy /,\s*/ map (word) -> pluralize(word) appendIfMissing "!",
  labels: ["branch", "leaf", "die", "datum"] map (word) -> (word):pluralize(word),
  fallback: try(() -> empty.title!) orElse "untitled",
  noFallback: try(() -> 8 / 2) orElse fail("unused"),
  match: "spring" matches /spr.*/,
  version: 68
}`
	result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"names": ["books!","chairs!"],"labels": [{"branch": "branches"},{"leaf": "leaves"},{"die": "dice"},{"datum": "data"}],"fallback": "untitled","noFallback": 4,"match": true,"version": 68}`
	if string(result.Data) != want {
		t.Fatalf("output = %s, want %s", result.Data, want)
	}
}

func TestProjectTryOrElseRecoversDelegateErrors(t *testing.T) {
	for _, test := range []struct {
		name, expression, fallback string
	}{
		{"invalid contains operands", `read("{}", "application/json") contains 1`, `"no match"`},
		{"unknown reader format", `read("value", "application/x-unknown")`, `"unreadable"`},
		{"invalid binary encoding", `"value" as Binary {encoding: "invalid"}`, `"unencoded"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "%dw 2.0\nimport * from dw::Runtime\noutput application/json\n---\n" +
				"try(() -> " + test.expression + ") orElse " + test.fallback
			result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
			if err != nil || string(result.Data) != test.fallback {
				t.Fatalf("fallback = %q, %v, want %s", result.Data, err, test.fallback)
			}
		})
	}
}

func TestUnknownOutputFormatDiagnostic(t *testing.T) {
	_, err := Execute(t.Context(), dataweave.Request{Source: "output application/xlsx\n---\n[]"})
	var diagnostic *dataweave.EngineError
	if !errors.As(err, &diagnostic) || diagnostic.Message != "Unknown content type `application/xlsx`" {
		t.Fatalf("expected the Excel writer rejection, got %v", err)
	}
}

func TestTextAndMultipartFormatsThroughSource(t *testing.T) {
	source := `%dw 2.0
input payload application/x-www-form-urlencoded
output text/x-java-properties
---
payload`
	result, err := Execute(t.Context(), dataweave.Request{Source: source, Inputs: map[string]dataweave.Input{
		"payload": {Data: []byte("name=Ada+Lovelace&line=123")},
	}})
	if err != nil || string(result.Data) != "name=Ada Lovelace\nline=123\n" {
		t.Fatalf("properties output = %q, %v", result.Data, err)
	}

	source = `output multipart/form-data
---
{parts: {demo: {headers: {"Content-Type": "text/plain"}, content: "native"}}}`
	result, err = Execute(t.Context(), dataweave.Request{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	media, params, err := mime.ParseMediaType(result.MIMEType)
	if err != nil || media != "multipart/form-data" || params["boundary"] == "" {
		t.Fatalf("missing multipart media type or boundary: %q, %v", result.MIMEType, err)
	}
	source = `output text/plain
---
payload.parts.demo.content`
	result, err = Execute(t.Context(), dataweave.Request{Source: source, Inputs: map[string]dataweave.Input{
		"payload": {Data: result.Data, MIMEType: result.MIMEType},
	}})
	if err != nil || string(result.Data) != "native" {
		t.Fatalf("multipart content = %q, %v", result.Data, err)
	}
}

func TestEngineLimitsResourceSource(t *testing.T) {
	_, err := Execute(t.Context(), dataweave.Request{Source: strings.Repeat("a", maxSourceCharacters+1)})
	var diagnostic *dataweave.EngineError
	if !errors.As(err, &diagnostic) || diagnostic.Phase != "compile" {
		t.Fatalf("oversized source = %v", err)
	}
}

func BenchmarkExecuteTypedCSV(b *testing.B) {
	const source = `%dw 2.0
input rows application/csv
output application/apex
---
rows map (row) -> { FirstName: row.given, LastName: row.family } as Object {class: "Contact"}`
	request := dataweave.Request{
		Source:     source,
		APIVersion: "68.0",
		Inputs: map[string]dataweave.Input{
			"rows": {Data: []byte("given,family\nAda,Lovelace\nGrace,Hopper\n")},
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Execute(b.Context(), request); err != nil {
			b.Fatal(err)
		}
	}
}

func dwRun(t *testing.T, source string) (string, error) {
	t.Helper()
	result, err := Execute(t.Context(), dataweave.Request{Source: "%dw 2.0\noutput application/json indent=false\n---\n" + source, APIVersion: "68.0"})
	return string(result.Data), err
}

func TestEngineGapsAreUnsupportedAndScriptErrorsAreNot(t *testing.T) {
	for _, source := range []string{`java!java::lang::System::currentTimeMillis()`, `(1 to 500001) map $`, `noSuchFunction(1)`} {
		_, err := dwRun(t, source)
		var engine *dataweave.EngineError
		if !errors.As(err, &engine) || !engine.Unsupported {
			t.Fatalf("%s: want unsupported engine error, got %v", source, err)
		}
	}
	for _, source := range []string{`dw::Runtime::fail("boom")`, `"a" + 1`} {
		_, err := dwRun(t, source)
		var engine *dataweave.EngineError
		if !errors.As(err, &engine) || engine.Unsupported {
			t.Fatalf("%s: want script error, got %v", source, err)
		}
	}
}

func TestFunctionDeclarationsInBodyAreRejected(t *testing.T) {
	_, err := dwRun(t, "fun f(x: String) = \"s\"\nfun f(x: Number) = \"n\"\n---\n[f(\"a\"), f(1)]")
	var engine *dataweave.EngineError
	if !errors.As(err, &engine) || engine.Phase != "compile" || !engine.Unsupported {
		t.Fatalf("function declarations after the body separator: want unsupported compile error, got %v", err)
	}
}

func TestOverloadCoercionPreservesPrecisionLimit(t *testing.T) {
	source := `%dw 2.0
import * from dw::Runtime
output application/json
fun pick(n: Number) = n
fun pick(d: Date) = d
---
try(() -> pick("` + strings.Repeat("9", evalMaxNumberDigits+1) + `")) orElse "fallback"`
	_, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
	var engine *dataweave.EngineError
	if !errors.As(err, &engine) || !engine.Unsupported || !strings.Contains(engine.Message, "numeric precision limit exceeded") {
		t.Fatalf("overload coercion inside try: want the precision guard, got %v", err)
	}
}

func TestTemporalPartSelectors(t *testing.T) {
	got, err := dwRun(t, "[|2020-01-31|.year, |2020-01-31|.month, |2020-01-31|.day, |2020-01-31|.dayOfWeek, |2020-01-31|.dayOfYear, |2020-01-31|.quarter, |2020-01-31T10:11:12Z|.hour, |2020-01-31T10:11:12Z|.minutes, |2020-01-31T10:11:12Z|.seconds, |10:11:12|.hour]")
	if err != nil || got != "[2020,1,31,5,31,1,10,11,12,10]" {
		t.Fatalf("got %s, err %v", got, err)
	}
}
