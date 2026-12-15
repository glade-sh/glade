package dwgo

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestInterpolationLexerStartsAtExpression(t *testing.T) {
	l := newSourceLexer(`"Hello $(payload)"`)
	if tok := l.next(); tok.text != "Hello " {
		t.Fatalf("first token text = %q, want %q", tok.text, "Hello ")
	}
	if tok := l.next(); tok.text != "payload" {
		t.Fatalf("second token text = %q, want payload", tok.text)
	}
}

func TestInterpolationLexerPreservesLiteralEscapes(t *testing.T) {
	for _, tt := range []struct{ source, text string }{
		{`"plain \uD83D\uDE00 \t \""`, "plain 😀 \t \""},
		{`"\$(payload) \u0024(payload) $5"`, "$(payload) $(payload) $5"},
		{`'escaped \$(payload) and \''`, "escaped $(payload) and '"},
	} {
		l := newSourceLexer(tt.source)
		tok := l.next()
		if tok.kind != tokenString || tok.text != tt.text || l.next().kind != tokenEOF {
			t.Errorf("%s yielded %#v, want literal %q", tt.source, tok, tt.text)
		}
	}
}

func parseInterpolationForTest(source string) (parts []*expression, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			if d, ok := failure.(*diagnostic); ok {
				err = d
				return
			}
			panic(failure)
		}
	}()
	p := sourceParser{lexer: newSourceLexer(source), apiVersion: "68.0"}
	start := p.expectKind(tokenInterpolationStart, "an interpolated string")
	parts = p.interpolationParts(start)
	p.expectKind(tokenEOF, "end of source")
	return parts, nil
}

func TestInterpolationParts(t *testing.T) {
	for _, tt := range []struct{ source, want string }{
		{`"Hello $(payload)"`, "Hello Ada"},
		{`'$(payload) has $((1 + 2) * 3) cats'`, "Ada has 9 cats"},
		{`"a$("(\")")$(true)z"`, "a(\")truez"},
		{`"\$(payload) \\$(payload)"`, "$(payload) \\Ada"},
		{`"before $(/* ) */ 8 / 2) after"`, "before 4 after"},
		{`"$(matches(")", /\)/))"`, "true"},
	} {
		t.Run(tt.source, func(t *testing.T) {
			parts, err := parseInterpolationForTest(tt.source)
			if err != nil {
				t.Fatal(err)
			}
			e := evaluator{ctx: context.Background()}
			scope := &evalScope{bindings: map[string]*evalBinding{"payload": {value: evalText("Ada")}}}
			got, err := e.interpolate(parts, scope)
			if err != nil || got.kind != "string" || got.text != tt.want {
				t.Fatalf("interpolate = %#v, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestInterpolationDiagnostics(t *testing.T) {
	for _, tt := range []struct {
		source, message string
		at              position
	}{
		{`"$()"`, "expected an expression", position{1, 4}},
		{`"$(payload`, "close string interpolation", position{1, 11}},
		{`"$(payload 7)"`, "close string interpolation", position{1, 12}},
		{`"$(payload)`, "unterminated string", position{1, 1}},
		{"\"é$(\r\n  1 + )\"", "expected an expression", position{2, 7}},
	} {
		_, err := parseInterpolationForTest(tt.source)
		var d *diagnostic
		if !errors.As(err, &d) || d.at != tt.at || !strings.Contains(d.message, tt.message) {
			t.Errorf("%q: got %v, want %s at %v", tt.source, err, tt.message, tt.at)
		}
	}
	for _, tt := range []struct{ source, message string }{
		{`"$(missing)"`, "missing"},
		{`"$([1])"`, "cannot coerce list to String"},
	} {
		parts, err := parseInterpolationForTest(tt.source)
		if err != nil {
			t.Fatal(err)
		}
		e := evaluator{ctx: context.Background()}
		_, err = e.interpolate(parts, &evalScope{})
		var d *diagnostic
		if !errors.As(err, &d) || d.at != (position{1, 4}) || !strings.Contains(d.message, tt.message) {
			t.Errorf("%q: got %v, want %s at 1:4", tt.source, err, tt.message)
		}
	}
}

func TestInterpolationLimits(t *testing.T) {
	deep := strings.Repeat("(", 513) + "0" + strings.Repeat(")", 513)
	if _, err := parseInterpolationForTest(`"$(` + deep + `)"`); err == nil || !strings.Contains(err.Error(), "parser limit") {
		t.Fatalf("deep interpolation error = %v", err)
	}

	parts, err := parseInterpolationForTest(`"x$(payload)"`)
	if err != nil {
		t.Fatal(err)
	}
	scope := &evalScope{bindings: map[string]*evalBinding{"payload": {value: evalText(strings.Repeat("x", evalMaxBytes))}}}
	ctx := context.Background()
	for _, tt := range []struct {
		e       evaluator
		message string
	}{
		{evaluator{ctx: ctx}, "byte limit"},
		{evaluator{ctx: ctx, depth: evalMaxNesting}, "depth limit"},
		{evaluator{ctx: ctx, steps: evalMaxSteps}, "work limit"},
		{evaluator{ctx: ctx, allocated: evalMaxAllocation}, "allocation limit"},
	} {
		if _, err := tt.e.interpolate(parts, scope); err == nil || !strings.Contains(err.Error(), tt.message) {
			t.Errorf("interpolation error = %v, want %s", err, tt.message)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	e := evaluator{ctx: canceled}
	if _, err := e.interpolate(parts, scope); !errors.Is(err, context.Canceled) {
		t.Errorf("interpolation error = %v, want context canceled", err)
	}
}

func TestInterpolationThroughExecute(t *testing.T) {
	const source = `%dw 2.0
input who text/plain
output application/json
---
["Hello $(who)", 1 to 3 map (n) -> "item $(n)"]`
	result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0",
		Inputs: map[string]dataweave.Input{"who": {Data: []byte("Ada")}},
	})
	var got []any
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(result.Data, &got); err != nil {
		t.Fatal(err)
	}
	want := []any{"Hello Ada", []any{"item 1", "item 2", "item 3"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("interpolated result = %#v, want %#v", got, want)
	}
}
