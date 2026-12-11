package dwgo

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestDataWeaveSyntaxExamples(t *testing.T) {
	// Examples adapted from MuleSoft's DataWeave 2 type system, selectors,
	// pattern matching, types, variables, and flow control documentation.
	for _, tc := range []struct {
		name, source, want string
		input              dataweave.Input
		unsupported        bool
	}{
		{name: "typeAlias", source: `%dw 2.0
type User = {firstName: String, lastName: String, age: Number}
fun first(user: User) = user.firstName
---
first({firstName: "John", lastName: "Smith", age: 34})`, want: `"John"`, unsupported: true},
		{name: "namespaceDirective", source: `%dw 2.0
ns html http://www.w3.org/TR/html4/
---
"Apples"`, want: `"Apples"`},
		{name: "genericFunction", source: `%dw 2.0
fun head<ItemType>(elements: Array<ItemType>): ItemType = elements[0]!
---
[head([1,2,3]), head(["DataWeave"])]`, want: `[1,"DataWeave"]`},
		{name: "functionType", source: `%dw 2.0
fun applyIDsChange(ids: Array<Number>, changeTo: (Number) -> Number): Array<Number> =
    ids map ((id) -> changeTo(id))
---
applyIDsChange([1,-6,3,-8], abs)`, want: `[1,6,3,8]`, unsupported: true},
		{name: "unionType", source: `%dw 2.0
fun parseEmail(email: String | Null) = email
---
[parseEmail(null), parseEmail("example")]`, want: `[null,"example"]`, unsupported: true},
		{name: "objectType", source: `%dw 2.0
fun first(user: {firstName: String, lastName: String, age?: Number}) = user.firstName
---
first({firstName: "John", lastName: "Smith"})`, want: `"John"`, unsupported: true},
		{name: "typedLambda", source: `((f: (x: Number) -> Number, input: {value: Number|Null}) -> f(input.value))(abs, {value: -6})`, want: `6`, unsupported: true},
		{name: "descendants", source: `payload..name`, want: `["Weave","BAT","BDD"]`, input: dataweave.Input{
			Data: []byte(`<users><user><name>Weave</name><user><name>BAT</name><name>Munit</name><user><name>BDD</name></user></user></user></users>`), MIMEType: "application/xml",
		}},
		{name: "keyValuePair", source: `payload.book.&author`, want: `{"author":"Ada"}`, input: dataweave.Input{
			Data: []byte(`<book><title>Example</title><author>Ada</author></book>`), MIMEType: "application/xml",
		}},
		{name: "conditionalObject", source: `[{name: "transform", (extension: "zip") if true}, {name: "transform", (extension: fail("unused")) if false}]`, want: `[{"name":"transform","extension":"zip"},{"name":"transform"}]`},
		{name: "conditionalArray", source: `[(1) if true, (2) if false, 3, (null) if true]`, want: `[1,3,null]`},
		{name: "parenthesizedPairs", source: `{(a: 1), (b: 2)}`, want: `{"a":1,"b":2}`},
		{name: "arrayDeconstruction", source: `[1,2,3,4] match {
    case [head ~ tail] -> {head: head, tail: tail}
    case [] -> null
}`, want: `{"head":1,"tail":[2,3,4]}`},
		{name: "objectDeconstruction", source: `{hello: "world", test: true} match {
    case {headKey: headValue ~ tail} -> {key: headKey as String, value: headValue, tail: tail}
    case {} -> null
}`, want: `{"key":"hello","value":"world","tail":{"test":true}}`},
		{name: "attributedKeyComparison", source: `(payload match {case {k: v ~ tail} -> k}) ==
			({book: null} match {case {k: v ~ tail} -> k})`, want: `false`, input: dataweave.Input{
			Data: []byte(`<book edition="2"/>`), MIMEType: "application/xml",
		}},
		{name: "namedRegex", source: `"hello world" match {
    case word matches /(hello)\s\w+/ -> word[1] ++ " was matched"
    else -> $
}`, want: `"hello was matched"`},
		{name: "unnamedRegex", source: `"hello world" match {
    case matches /hello/ -> "partial"
    case matches /(hello)\s\w+/ -> $
    else -> "no match"
}`, want: `["hello world","hello"]`},
		{name: "using", source: `[{bookId: "101", title: "DataWeave"}] map (item) -> using (id = item.bookId) {
    id: id, topic: item.title
}`, want: `[{"id":"101","topic":"DataWeave"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := dataweave.Request{Source: tc.source}
			if tc.input.Data != nil {
				request.Inputs = map[string]dataweave.Input{"payload": tc.input}
			}
			got, err := Execute(t.Context(), request)
			if tc.unsupported {
				var host *dataweave.HostError
				if !errors.As(err, &host) || host.Kind != "unsupported-feature" || len(got.Data) != 0 || got.Typed != nil {
					t.Fatalf("expected unsupported-feature and no output, got %v and %s", err, got.Data)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var actual, expected any
			if json.Unmarshal(got.Data, &actual) != nil || json.Unmarshal([]byte(tc.want), &expected) != nil || !reflect.DeepEqual(actual, expected) {
				t.Fatalf("output = %s, want %s", got.Data, tc.want)
			}
		})
	}
}

func TestDataWeaveSyntaxUnsupported(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"namespaceSelector", `%dw 2.0
ns html http://www.w3.org/TR/html4/
---
payload.root.html#table`},
		{"boundTypeParameter", `%dw 2.0
fun addName<User <: {}>(user: User): User & {name: String} = user ++ {name: "DataWeave"}
---
addName({developers: 3})`},
		{"aliasCast", `type Name = String
---
"Ada" as Name`},
		{"closedObjectType", `type Exact = {|name: String|}
---
{}`},
		{"nestedDeconstruction", `[1,2,3] match {case [head ~ [next ~ tail]] -> next}`},
		{"combinedDescendant", `{name: "Weave"}..&name`},
		{"unnamedDescendant", `{name: "Weave"}..`},
		{"javaSpecificCaseRegex", `"hello" match {case matches /(?=hello)hello/ -> true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Execute(t.Context(), dataweave.Request{Source: tc.source})
			var host *dataweave.HostError
			if !errors.As(err, &host) || host.Kind != "unsupported-feature" {
				t.Fatalf("expected unsupported-feature, got %v", err)
			}
		})
	}
}

func TestDataWeaveAttributedKeyReconstruction(t *testing.T) {
	const input = `<book edition="2"><title lang="en">Weave</title></book>`
	const header = "%dw 2.0\noutput application/xml writeDeclaration=false\n"
	for _, tc := range []struct{ name, source string }{
		{"direct", "---\npayload match { case {k: v ~ tail} -> {(k): v, (tail)} }"},
		{"helper", "fun bind(k, v) = {(k): v}\n---\npayload match { case {k: v ~ tail} -> {(bind(k, v)), (tail)} }"},
		{"copyAttributes", "---\npayload match { case {k: v ~ tail} -> {(k as String) @((k.@)): v, (tail)} }"},
		{"copyAttributesHelper", "fun attrs(k) = k.@\n---\npayload match { case {k: v ~ tail} -> {(k as String) @((attrs(k))): v, (tail)} }"},
		{"castKey", "---\npayload match { case {k: v ~ tail} -> {(k as Key): v, (tail)} }"},
		{"castKeyHelper", "fun cast(k) = k as Key\n---\npayload match { case {k: v ~ tail} -> {(cast(k)): v, (tail)} }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Execute(t.Context(), dataweave.Request{
				Source: header + tc.source,
				Inputs: map[string]dataweave.Input{"payload": {Data: []byte(input), MIMEType: "application/xml"}},
			})
			var host *dataweave.HostError
			if !errors.As(err, &host) || host.Kind != "unsupported-feature" || len(got.Data) != 0 {
				t.Fatalf("expected unsupported-feature and no output, got %v and %s", err, got.Data)
			}
		})
	}
}

func TestDataWeaveHeaderlessDirectiveNames(t *testing.T) {
	for _, tc := range []struct{ source, want string }{
		{"type as String", `"value"`},
		{"type is String", "true"},
		{`ns default "fallback"`, `"value"`},
	} {
		t.Run(tc.source, func(t *testing.T) {
			input := dataweave.Input{Data: []byte(`"value"`), MIMEType: "application/json"}
			got, err := Execute(t.Context(), dataweave.Request{
				Source: tc.source, Inputs: map[string]dataweave.Input{"type": input, "ns": input},
			})
			if err != nil || string(got.Data) != tc.want {
				t.Fatalf("output = %s, error = %v, want %s", got.Data, err, tc.want)
			}
		})
	}
}

func TestDataWeaveContextualExpressionNames(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"usingFunction", "fun using(x) = x\n---\nusing(7)", "7"},
		{"unlessFunction", "fun unless(x) = x\n---\nunless(7)", "7"},
		{"unlessVariable", "var unless = 7\n---\nunless + 1", "8"},
		{"matchesGuardAlias", `true match {case matches if matches -> "yes" else -> "no"}`, `"yes"`},
		{"unnamedMatchesGuard", "fun matches(x) = x\n---\ntrue match {case if matches($) -> 1 else -> 0}", "1"},
		{"matchesCallCase", `true match {case matches("A", /^A$/) -> 1 else -> 0}`, "1"},
		{"matchesDivisionCase", "var matches = 4\n---\n2 match {case matches / 2 -> 1 else -> 0}", "1"},
		{"matchesTypeAlias", `"a" match {case matches is String -> matches else -> null}`, `"a"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Execute(t.Context(), dataweave.Request{Source: tc.source})
			if err != nil || string(got.Data) != tc.want {
				t.Fatalf("output = %s, error = %v, want %s", got.Data, err, tc.want)
			}
		})
	}
}
