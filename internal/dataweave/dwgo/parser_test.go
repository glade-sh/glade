package dwgo

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParseHeadersAndModules(t *testing.T) {
	source := `%dw 2.0
import upper as capitalize, lower from dw::Core
import * from helpers::Text
import helpers::Format as F
input payload application/json streaming=true
output application/csv lineSeparator="\n", header=false
var limit: Number = 2
fun pretty(x: String): String = capitalize(x)
---
F::join(payload[0 to limit] map ((x) -> pretty(x)))`
	p, err := parse(source, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	wantImports := []importDecl{
		{module: "dw::Core", name: "upper", alias: "capitalize"},
		{module: "dw::Core", name: "lower"},
		{module: "helpers::Text", name: "*"},
		{module: "helpers::Format", alias: "F"},
	}
	if len(p.imports) != len(wantImports) {
		t.Fatalf("imports = %+v", p.imports)
	}
	for i, want := range wantImports {
		if p.imports[i] != want {
			t.Fatalf("import %d = %+v, want %+v", i, p.imports[i], want)
		}
	}
	if p.output.mime != "application/csv" || p.output.options["lineSeparator"].text != "\n" ||
		p.output.options["header"].kind != "boolean" || p.output.options["header"].flag ||
		!p.inputs["payload"].options["streaming"].flag {
		t.Fatalf("formats = %+v, %+v", p.inputs, p.output)
	}
	if len(p.declarations) != 2 || !p.declarations[1].isFunc || p.declarations[1].params[0] != "x" {
		t.Fatalf("declarations = %+v", p.declarations)
	}
	call := requireParseNode(t, p.body, exprCall, "")
	requireParseNode(t, call.args[0], exprName, "F::join")
	mapped := requireParseNode(t, call.args[1], exprBinary, "map")
	index := requireParseNode(t, mapped.args[0], exprIndex, "")
	if len(index.args) != 3 {
		t.Fatalf("range has %d args", len(index.args))
	}
	requireParseNode(t, mapped.args[1], exprLambda, "")

	module, err := parse("%dw 2.0\nfun example(n) = n + 1\n", "67.0")
	if err != nil || module.body != nil || len(module.declarations) != 1 {
		t.Fatalf("module = %+v, error = %v", module, err)
	}
}

func TestParseHigherOrderXMLAndCasts(t *testing.T) {
	source := `output application/xml
---
books: {
  (products filter ($.available and $.year > 2000) map (item) -> {
    book @(year: item.year): {
      (item.prices map { price @(currency: $.currency): $.amount as Number * 2 }),
      title: item.title,
      (item.key): item.meta.*label.@name?
    }
  })
}`
	p, err := parse(source, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	root := requireParseNode(t, p.body, exprObject, "")
	spread := root.items[0].value.items[0]
	if spread.key != nil || !spread.spread {
		t.Fatalf("spread = %+v", spread)
	}
	mapped := requireParseNode(t, spread.value, exprBinary, "map")
	filtered := requireParseNode(t, mapped.args[0], exprBinary, "filter")
	requireParseNode(t, filtered.args[1], exprBinary, "and")
	book := requireParseNode(t, mapped.args[1], exprLambda, "").args[0].items[0]
	if len(book.attrs) != 1 || book.attrs[0].key.value.text != "year" {
		t.Fatalf("attributes = %+v", book.attrs)
	}
	priceMap := requireParseNode(t, book.value.items[0].value, exprBinary, "map")
	price := priceMap.args[1].items[0]
	requireParseNode(t, price.attrs[0].value, exprSelect, "currency")
	requireParseNode(t, requireParseNode(t, price.value, exprBinary, "*").args[0], exprCast, "Number")
	requireParseNode(t, book.value.items[2].key, exprSelect, "key")
	attr := requireParseNode(t, book.value.items[2].value, exprSelect, "@name?")
	requireParseNode(t, attr.args[0], exprSelect, "*label")

	p, err = parse(`rows map (row) -> row mapObject (v, k) -> {(k): v} as Object {class: "Example"}`, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	outer := requireParseNode(t, p.body, exprBinary, "map")
	inner := requireParseNode(t, outer.args[1].args[0], exprBinary, "mapObject")
	cast := requireParseNode(t, inner.args[1].args[0], exprCast, "Object")
	if cast.args[1].items[0].value.value.text != "Example" {
		t.Fatalf("cast options = %+v", cast.args[1].items)
	}
}

func TestParseMatchDoAndLiterals(t *testing.T) {
	p, err := parse(`do {
  var original = payload.name
  fun fallback(x) = x default "empty"
  ---
  original match {
    case "owned" -> [12345678901234567890.125e-4, |2024-02-29|, |01:02:03.004|]
    case null -> fallback(original)
    else -> if (payload.ok) |2024-02-29T01:02:03Z| else |P1D|
  }
}`, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	block := requireParseNode(t, p.body, exprDo, "")
	if len(block.items) != 2 || block.items[0].key.value.text != "original" {
		t.Fatalf("local declarations = %+v", block.items)
	}
	requireParseNode(t, block.items[1].value, exprLambda, "")
	match := requireParseNode(t, block.args[0], exprMatch, "")
	if len(match.args) != 7 || match.args[5] != nil {
		t.Fatalf("match args = %+v", match.args)
	}
	literals := requireParseNode(t, match.args[2], exprArray, "").args
	for i, want := range []value{
		{kind: "decimal", text: "12345678901234567890.125e-4"},
		{kind: "date", text: "2024-02-29"},
		{kind: "time", text: "01:02:03.004"},
	} {
		if literals[i].value.kind != want.kind || literals[i].value.text != want.text {
			t.Fatalf("literal %d = %+v", i, literals[i].value)
		}
	}
	conditional := requireParseNode(t, match.args[6], exprIf, "")
	if conditional.args[1].value.kind != "datetime" || conditional.args[2].value.kind != "period" {
		t.Fatalf("unexpected temporal kinds: %+v", conditional.args)
	}
}

func TestParseRegexOperands(t *testing.T) {
	for _, test := range []struct {
		source, pattern string
	}{
		{`/[.\/]/`, `[.\/]`},
		{"(/[')`]/)", "[')`]"},
		{`/\/\* literal \*\//`, `\/\* literal \*\/`},
		{`if (true) /café\d+/ else /no/`, `café\d+`},
		{`@Example(value=/\)/) /a/`, `a`},
		{`(/key/): /value/`, `value`},
	} {
		t.Run(test.source, func(t *testing.T) {
			p, err := parse(test.source, "67.0")
			if err != nil {
				t.Fatal(err)
			}
			node := p.body
			switch node.kind {
			case exprIf:
				node = node.args[1]
			case exprObject:
				key := requireParseNode(t, node.items[0].key, exprLiteral, "")
				if key.value.kind != "regex" || key.value.text != "key" {
					t.Fatalf("key = %+v", key.value)
				}
				node = node.items[0].value
			}
			v := requireParseNode(t, node, exprLiteral, "").value
			if v.kind != "regex" || v.text != test.pattern {
				t.Fatalf("literal = %+v, want regex %q", v, test.pattern)
			}
		})
	}

	for _, op := range []string{"splitBy", "contains", "matches", "scan", "match"} {
		for _, source := range []string{`"owned" ` + op + ` /* criterion */ /\w+/`, `"owned" ` + op + `(/\w+/)`, op + `("owned", /\w+/)`} {
			p, err := parse(source, "67.0")
			if err != nil {
				t.Fatalf("%s: %v", source, err)
			}
			var rhs *expression
			if p.body.kind == exprCall {
				requireParseNode(t, p.body.args[0], exprName, op)
				rhs = p.body.args[2]
			} else {
				rhs = requireParseNode(t, p.body, exprBinary, op).args[1]
			}
			v := requireParseNode(t, rhs, exprLiteral, "").value
			if v.kind != "regex" || v.text != `\w+` {
				t.Errorf("%s: operand = %+v", source, v)
			}
		}
	}
}

func TestParseSlashAndInfixPrecedence(t *testing.T) {
	source := `%dw 2.0
input payload application/json
output application/vnd.example+json
var matches = 12 // slash after a name still divides
var pattern = /[.\/]/
---
[
  matches / /* divisor */ 3 / 2 + payload.matches/2 * 4,
  "a" ++ "b/c" splitBy pattern joinBy "-" appendIfMissing "!" prependIfMissing ">",
  try(() -> 12 / 3) orElse 1 + 2,
  "selected" match { case "selected" -> 1 else -> 2 },
  "owned" match { case if ($ matches /\w+/) -> 1 else -> 2 }
]`
	p, err := parse(source, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	if p.inputs["payload"].mime != "application/json" || p.output.mime != "application/vnd.example+json" {
		t.Fatalf("formats = %+v, %+v", p.inputs, p.output)
	}
	items := requireParseNode(t, p.body, exprArray, "").args
	sum := requireParseNode(t, items[0], exprBinary, "+")
	quotient := requireParseNode(t, sum.args[0], exprBinary, "/")
	firstDivision := requireParseNode(t, quotient.args[0], exprBinary, "/")
	requireParseNode(t, firstDivision.args[0], exprName, "matches")
	product := requireParseNode(t, sum.args[1], exprBinary, "*")
	division := requireParseNode(t, product.args[0], exprBinary, "/")
	requireParseNode(t, division.args[0], exprSelect, "matches")
	prepend := requireParseNode(t, items[1], exprBinary, "prependIfMissing")
	appendSuffix := requireParseNode(t, prepend.args[0], exprBinary, "appendIfMissing")
	join := requireParseNode(t, appendSuffix.args[0], exprBinary, "joinBy")
	split := requireParseNode(t, join.args[0], exprBinary, "splitBy")
	requireParseNode(t, split.args[0], exprBinary, "++")
	requireParseNode(t, split.args[1], exprName, "pattern")
	fallback := requireParseNode(t, items[2], exprBinary, "orElse")
	call := requireParseNode(t, fallback.args[0], exprCall, "")
	requireParseNode(t, call.args[0], exprName, "try")
	requireParseNode(t, call.args[1], exprLambda, "")
	requireParseNode(t, fallback.args[1], exprBinary, "+")
	requireParseNode(t, items[3], exprMatch, "")
	scopedMatch := requireParseNode(t, items[4], exprCall, "")
	dispatch := requireParseNode(t, scopedMatch.args[0].args[0], exprMatch, "")
	requireParseNode(t, dispatch.args[1], exprBinary, "matches")
}

func TestParsePrecedenceAndMatchEvaluation(t *testing.T) {
	p, err := parse(`[
  not true or true,
  !true or true,
  "selected" match { case "selected" -> "literal" else -> "fallback" },
  7 match {
    case 5 -> "literal"
    case n if (n > 6) -> n + 1
    case is Number -> 0
    else -> $
  },
  "owned" match { case is Number -> "number" else -> $ }
]`, "67.0")
	if err != nil {
		t.Fatal(err)
	}
	v, err := evaluate(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []value{
		{kind: "boolean"},
		{kind: "boolean", flag: true},
		{kind: "string", text: "literal"},
		{kind: "decimal", text: "8"},
		{kind: "string", text: "owned"},
	}
	if len(v.items) != len(want) {
		t.Fatalf("got %+v", v)
	}
	for i, item := range v.items {
		if item.kind != want[i].kind || item.text != want[i].text || item.flag != want[i].flag {
			t.Errorf("item %d = %+v, want %+v", i, item, want[i])
		}
	}
}

func TestParseCompileDiagnostics(t *testing.T) {
	const annotated = `%dw 2.8
@Metadata(key="owned")
annotation Example(value: String)
---
@Example(value="owned")
{"note": "readUrl envVar java!"}`
	for _, api := range []string{"60.0", "61.0"} {
		_, err := parse(annotated, api)
		var d *diagnostic
		if !errors.As(err, &d) || d.at != (position{5, 1}) ||
			!strings.Contains(err.Error(), "Metadata annotations in expressions") ||
			!strings.Contains(err.Error(), "your version level is `2.5.0`") {
			t.Fatalf("API %s error = %v", api, err)
		}
	}
	for _, api := range []string{"62.0", "68.0"} {
		p, err := parse(annotated, api)
		if err != nil || p.body.kind != exprObject {
			t.Fatalf("API %s program = %+v, error = %v", api, p, err)
		}
	}
	for _, test := range []struct {
		source string
		at     position
	}{
		{"---\n  java!java::lang::System::getProperty('name')", position{2, 3}},
		{"import java!java::lang::System\n---\nnull", position{1, 8}},
		{"---\n{ x: [1, 2 }", position{2, 12}},
		{"---\n/* unfinished", position{2, 1}},
		{"---\n'broken", position{2, 1}},
		{"---\n  \"owned\" matches /unterminated\n/", position{2, 19}},
	} {
		_, err := parse(test.source, "67.0")
		var d *diagnostic
		if !errors.As(err, &d) || d.at != test.at {
			t.Errorf("%q: diagnostic = %v, want location %+v", test.source, err, test.at)
		}
	}
}

func requireParseNode(t *testing.T, e *expression, kind expressionKind, text string) *expression {
	t.Helper()
	if e == nil || e.kind != kind || e.text != text {
		t.Fatalf("expression = %+v, want kind %d and text %q", e, kind, text)
	}
	return e
}
