package dwgo

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func evalTestName(name string) *expression {
	return &expression{kind: exprName, text: name}
}

func evalTestValue(kind, text string) *expression {
	return &expression{kind: exprLiteral, value: value{kind: kind, text: text}}
}

func evalTestExpr(kind expressionKind, op string, args ...*expression) *expression {
	return &expression{kind: kind, text: op, args: args}
}

func TestEvaluateExactNumbersAndLazyBranches(t *testing.T) {
	number := func(s string) *expression { return evalTestValue("decimal", s) }
	denied := evalTestExpr(exprCall, "", evalTestName("dw::System::envVar"), evalTestValue("string", "OWNED_TEST"))
	branch := evalTestExpr(exprIf, "", &expression{kind: exprLiteral, value: value{kind: "boolean"}},
		denied, evalTestExpr(exprBinary, "*", number("1234567890123456789012345678.125"), number("2")))
	main := &program{body: evalTestExpr(exprBinary, "default", branch, denied)}
	got, err := evaluate(context.Background(), main, nil, nil)
	if err != nil || got.text != "2469135780246913578024691356.25" {
		t.Fatalf("value = %+v, error = %v", got, err)
	}
	main.body = denied
	_, err = evaluate(context.Background(), main, nil, nil)
	var diagnosticError *diagnostic
	if !errors.As(err, &diagnosticError) {
		t.Fatalf("expected evaluation diagnostic, got %v", err)
	}
}

func TestEvaluateExplicitModulesAndLexicalShadowing(t *testing.T) {
	modules := map[string]*program{
		"Owned": {declarations: []declaration{
			{name: "increment", body: evalTestValue("decimal", "5")},
			{name: "add", params: []string{"x"}, isFunc: true,
				body: evalTestExpr(exprBinary, "+", evalTestName("x"), evalTestName("increment"))},
		}},
	}
	main := &program{
		imports: []importDecl{{module: "Owned", name: "add", alias: "readUrl"}},
		declarations: []declaration{
			{name: "increment", body: evalTestValue("decimal", "99")},
			{name: "envVar", params: []string{"x"}, isFunc: true,
				body: evalTestExpr(exprCall, "", evalTestName("readUrl"), evalTestName("x"))},
		},
		body: evalTestExpr(exprCall, "", evalTestName("envVar"), evalTestValue("decimal", "7")),
	}
	got, err := evaluate(context.Background(), main, nil, modules)
	if err != nil || got.text != "12" {
		t.Fatalf("value = %+v, error = %v", got, err)
	}
	modules["Owned"].imports = []importDecl{{module: "Other", name: "*"}}
	modules["Other"] = &program{imports: []importDecl{{module: "Owned", name: "*"}}}
	if _, err := evaluate(context.Background(), main, nil, modules); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("module cycle = %v", err)
	}
}

func TestEvaluateQueryProjectionAndDuplicateKeys(t *testing.T) {
	rows := value{kind: "query-list", items: []value{
		{kind: "object", fields: []field{{name: "Id", value: value{kind: "string", text: "a"}},
			{name: "Id", value: value{kind: "string", text: "b"}}}},
		{kind: "object", fields: []field{{name: "Id", value: value{kind: "string", text: "c"}}}},
		{kind: "object"},
	}}
	main := &program{body: evalTestExpr(exprSelect, "*Id", evalTestName("records"))}
	for _, tc := range []struct{ selector, want string }{{"*Id", "abc"}, {"Id", "ac"}} {
		main.body.text = tc.selector
		got, err := evaluate(context.Background(), main, map[string]value{"records": rows}, nil)
		var joined strings.Builder
		for _, item := range got.items {
			joined.WriteString(item.text)
		}
		if err != nil || got.kind != "list" || joined.String() != tc.want {
			t.Fatalf("%s: value = %+v, error = %v", tc.selector, got, err)
		}
	}
}

func TestEvaluateHigherOrderAndCancellation(t *testing.T) {
	n := func(s string) *expression { return evalTestValue("decimal", s) }
	items := evalTestExpr(exprArray, "", n("2"), n("3"), n("4"))
	mapped := evalTestExpr(exprBinary, "map", items,
		evalTestExpr(exprBinary, "+", evalTestName("$"), evalTestName("$$")))
	filter := evalTestExpr(exprBinary, "filter", mapped,
		evalTestExpr(exprBinary, ">", evalTestName("$"), n("2")))
	main := &program{body: evalTestExpr(exprBinary, "reduce", filter,
		evalTestExpr(exprBinary, "+", evalTestName("$"), evalTestName("$$")))}
	got, err := evaluate(context.Background(), main, nil, nil)
	if err != nil || got.text != "10" {
		t.Fatalf("value = %+v, error = %v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := evaluate(ctx, main, nil, nil); err != context.Canceled {
		t.Fatalf("expected plain cancellation, got %v", err)
	}
}

func TestEvaluateTemporalBinaryAndLimits(t *testing.T) {
	date := evalTestExpr(exprBinary, "+", evalTestValue("date", "2024-02-28"), evalTestValue("period", "P1D"))
	datetime := evalTestExpr(exprBinary, "+", evalTestValue("datetime", "2024-02-28T23:59:59Z"), evalTestValue("period", "PT1S"))
	formatOptions := &expression{kind: exprObject, items: []objectItem{
		{key: evalTestValue("string", "format"), value: evalTestValue("string", "yyyy-MM-dd HH:mm:ss")},
	}}
	main := &program{body: evalTestExpr(exprArray, "",
		evalTestExpr(exprCast, "String", date), evalTestExpr(exprCast, "String", datetime, formatOptions),
		evalTestExpr(exprCast, "Binary", evalTestValue("string", "owned-bytes")))}
	got, err := evaluate(context.Background(), main, nil, nil)
	if err != nil || len(got.items) != 3 || got.items[0].text != "2024-02-29" ||
		got.items[1].text != "2024-02-29 00:00:00" || got.items[2].kind != "blob" ||
		got.items[2].text != "b3duZWQtYnl0ZXM=" {
		t.Fatalf("value = %+v, error = %v", got, err)
	}
	main.body = evalTestExpr(exprBinary, "to", evalTestValue("decimal", "0"), evalTestValue("decimal", "10000000000"))
	_, err = evaluate(context.Background(), main, nil, nil)
	var diagnosticError *diagnostic
	if !errors.As(err, &diagnosticError) || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("expected bounded range, got %v", err)
	}
}

func TestEvaluateOwnedSourceRoutes(t *testing.T) {
	req := dataweave.Request{
		APIVersion: "67.0",
		Inputs: map[string]dataweave.Input{
			"records": {Data: []byte("name,revenue\nFirst Owned,1.25\nSecond Owned,2.5")},
		},
		Source: `%dw 2.0
input records application/csv
output application/apex
---
records map (record) -> {Name: record.name, AnnualRevenue: record.revenue as Number}
  as Object {class: "Account"}`,
	}
	result, err := Execute(t.Context(), req)
	if err != nil || result.Typed == nil || len(result.Typed.Elements) != 2 {
		t.Fatalf("typed transform = %+v, %v", result, err)
	}
	for i, want := range []string{"1.25", "2.5"} {
		item := result.Typed.Elements[i]
		if item.Kind != "object" || item.Type != "Account" || len(item.Fields) != 2 ||
			item.Fields[1].Name != "AnnualRevenue" || item.Fields[1].Value.Kind != "decimal" ||
			item.Fields[1].Value.Text != want {
			t.Fatalf("typed field %d = %+v", i, item)
		}
	}

	req.Source = `%dw 2.0
import add from Owned
import envVar as environment from dw::System
fun readUrl(n) = add(n, 5)
var reader = dw::Core::readUrl
output application/json indent=false
---
if (false) reader("unread")
else if (false) environment("unread")
else readUrl(7) default environment("unread")`
	req.Inputs = nil
	req.Modules = map[string]dataweave.Module{
		"Owned": {Name: "Owned", APIVersion: "67.0", Source: "%dw 2.0\nfun add(x, y) = x + y"},
	}
	result, err = Execute(t.Context(), req)
	if err != nil || string(result.Data) != "12" {
		t.Fatalf("lexical transform = %+v, %v", result, err)
	}
}

func TestEvaluateOwnedLegacyRecipes(t *testing.T) {
	tests := []struct {
		name, source, want string
	}{
		{"ordered map and match", `fun rename(key: Key) = key match {
  case "first" -> "FirstName"
  else -> key
}
output application/json indent=false
---
{first:"Ada", last:"Lovelace", first:"Grace"} mapObject (val, key) -> {(rename(key)): val}`,
			`{"FirstName": "Ada","last": "Lovelace","FirstName": "Grace"}`},
		{"formatted UTC date", `output application/json indent=false
---
(|2026-05-02T14:00:00+02:00| >> "UTC") as String {format:"hh:mm:ss a, MMMM dd, uuuu"}`,
			`"12:00:00 PM, May 02, 2026"`},
		{"scoped attributes and spreads", `output application/json indent=false
var book = {book @(year: 2005): {(flatMap(["Ada","Grace"], (n) -> [{author:n}]))}}.book
---
{year: book.@year, authors: book.*author, present: book.author?, missing: book.other?}`,
			`{"year": 2005,"authors": ["Ada","Grace"],"present": true,"missing": false}`},
		{"range slice", `output application/json indent=false
---
["a","b","c"][-1 to 1]`,
			`["c","b"]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Execute(t.Context(), dataweave.Request{APIVersion: "67.0", Source: "%dw 2.0\n" + tc.source})
			if err != nil || string(result.Data) != tc.want {
				t.Fatalf("result = %s, %v, want %s", result.Data, err, tc.want)
			}
		})
	}
}

func TestEvaluateOwnedXMLRecipe(t *testing.T) {
	req := dataweave.Request{
		APIVersion: "65.0",
		Source: `%dw 2.0
input products application/json
input attributes application/json
input exchangeRates application/json
output application/xml
---
books: {
  (products filter ($.year > attributes.publishedAfter) map (item) -> {
    book @(year:item.year): {
      (exchangeRates.USD map {price @(currency:$.currency): $.ratio * item.price}),
      authors: {(item.authors map {author:$})}
    }
  })
}`,
		Inputs: map[string]dataweave.Input{
			"products":      {Data: []byte(`[{"year":2005,"price":30,"authors":["Ada","Grace"]},{"year":1999}]`)},
			"attributes":    {Data: []byte(`{"publishedAfter":2004}`)},
			"exchangeRates": {Data: []byte(`{"USD":[{"currency":"EUR","ratio":0.92},{"currency":"ARS","ratio":8.76}]}`)},
		},
	}
	result, err := Execute(t.Context(), req)
	actual := string(result.Data)
	if err != nil || strings.Count(actual, "<book ") != 1 ||
		!strings.Contains(actual, "<book year=\"2005\">") ||
		!strings.Contains(actual, "<price currency=\"ARS\">262.8</price>") ||
		!strings.Contains(actual, "<author>Grace</author>") {
		t.Fatalf("XML recipe = %s, %v", actual, err)
	}
}

func TestEvaluateOwnedQueryWriterBoundary(t *testing.T) {
	records := dataweave.TypedValue{Kind: "list", Elements: []dataweave.TypedValue{
		{Kind: "object", Type: "Account", Fields: []dataweave.TypedField{
			{Name: "Id", Value: dataweave.TypedValue{Kind: "string", Text: "record"}},
			{Name: "Contacts", Value: dataweave.TypedValue{Kind: "query-list"}},
		}},
	}}
	req := dataweave.Request{
		APIVersion: "66.0",
		Inputs:     map[string]dataweave.Input{"records": {Typed: &records}},
	}
	const script = "%dw 2.0\ninput records application/java\noutput application/apex\n---\n"
	req.Source = script + "records"
	_, err := Execute(t.Context(), req)
	var engineError *dataweave.EngineError
	if !errors.As(err, &engineError) || engineError.Phase != "execute" ||
		engineError.Message != `Invalid type: "Map_Wrapper", while writing application/apex at records.` {
		t.Fatalf("query writer error = %T %v", err, err)
	}
	req.Source = script + "records.Id"
	result, err := Execute(t.Context(), req)
	if err != nil || result.Typed == nil || len(result.Typed.Elements) != 1 ||
		result.Typed.Elements[0].Text != "record" {
		t.Fatalf("projected query result = %+v, %v", result, err)
	}
}

func TestEvaluateHostLimitClassification(t *testing.T) {
	main := &program{body: evalTestExpr(exprBinary, "++", evalTestName("payload"), evalTestName("payload"))}
	input := map[string]value{"payload": evalText(strings.Repeat("a", evalMaxBytes/2+1))}
	_, err := evaluate(t.Context(), main, input, nil)
	var diag *diagnostic
	var host *dataweave.HostError
	if !errors.As(err, &diag) || !errors.As(err, &host) || host.Kind != "output-limit" {
		t.Fatalf("oversized result = %T %v", err, err)
	}

	_, err = Execute(t.Context(), dataweave.Request{APIVersion: "67.0", Source: `%dw 2.0
output application/json
---
write(7, "application/java")`})
	if !errors.As(err, &host) || host.Kind != "unsupported-output-format" {
		t.Fatalf("unsupported write = %T %v", err, err)
	}
}
