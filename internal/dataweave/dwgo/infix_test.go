package dwgo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Public DataWeave examples and prefix controls. See testdata/infix/org.tsv.
func TestDataWeaveInfixSpec(t *testing.T) {
	for _, test := range []struct{ name, header, infix, prefix, want string }{
		{"pluck", "", `{"a":"b","c":"d"} pluck (value,key,index)->{(index):{(value):key}}`, `pluck({"a":"b","c":"d"},(value,key,index)->{(index):{(value):key}})`, `[{"0": {"b": "a"}},{"1": {"d": "c"}}]`},
		{"distinctBy", "", `[0,1,2,3,3,2,1,4] distinctBy (v)->{"unique":v}`, `distinctBy([0,1,2,3,3,2,1,4],(v)->{"unique":v})`, `[0,1,2,3,4]`},
		{"maxBy", "", `[{a:1},{a:3},{a:2}] maxBy $.a`, `maxBy([{a:1},{a:3},{a:2}],(v)->v.a)`, `{"a": 3}`},
		{"minBy", "", `[{a:1},{a:2},{a:3}] minBy (v)->v.a`, `minBy([{a:1},{a:2},{a:3}],(v)->v.a)`, `{"a": 1}`},
		{"startsWith", "", `["Mari" startsWith("Mar"),"Mari" startsWith("Em")]`, `[startsWith("Mari","Mar"),startsWith("Mari","Em")]`, `[true,false]`},
		{"endsWith", "", `["Mariano" endsWith "no","Mariano" endsWith "to"]`, `[endsWith("Mariano","no"),endsWith("Mariano","to")]`, `[true,false]`},
		{"replace", "", `"my123" replace /(\d+)/ with("ID")`, `replace("my123", /(\d+)/) with("ID")`, `"myID"`},
		{"with", "", `"admin123" replace "123" with("ID")`, `with(replace("admin123","123"), (matches,i)->"ID")`, `"adminID"`},
		{"find", "", `[["Bond","James","Bond"] find "Bond","aabccdbce" find "a","I heart DataWeave" find /\w*ea\w*(\b)/]`, `[find(["Bond","James","Bond"],"Bond"),find("aabccdbce","a"),find("I heart DataWeave", /\w*ea\w*(\b)/)]`, `[[0,2],[0,1],[[2,7],[8,17]]]`},
		{"zip", "", `[0,1] zip ["a","b"]`, `zip([0,1],["a","b"])`, `[[0,"a"],[1,"b"]]`},
		{"indexOf", "", `[["a","b","c","c"] indexOf "c","abcdc" indexOf "c"]`, `[indexOf(["a","b","c","c"],"c"),indexOf("abcdc","c")]`, `[2,2]`},
		{"lastIndexOf", "", `[["a","b","c","c"] lastIndexOf "c","abcdc" lastIndexOf "c"]`, `[lastIndexOf(["a","b","c","c"],"c"),lastIndexOf("abcdc","c")]`, `[3,4]`},
		{"then", "", `["mariano","de Achaval"] map ((item,index)->upper(item)) then {name:$[0],lastName:$[1],length:sizeOf($)}`, `then(map(["mariano","de Achaval"],(item,index)->upper(item)),(v)->{name:v[0],lastName:v[1],length:sizeOf(v)})`, `{"name": "MARIANO","lastName": "DE ACHAVAL","length": 2}`},
		{"sumBy", "import * from dw::core::Arrays\n", `[{a:1},{a:2},{a:3}] sumBy $.a`, `sumBy([{a:1},{a:2},{a:3}], (v)->v.a)`, `6`},
		{"some", "import * from dw::core::Arrays\n", `[1,2,3] some (($ mod 2) == 0)`, `some([1,2,3],(v)->(v mod 2) == 0)`, `true`},
		{"every", "import * from dw::core::Arrays\n", `[[1,1,1] every ($ == 1),[1,2,3] every ($ == 1),[] every true]`, `[every([1,1,1],(v)->v == 1),every([1,2,3],(v)->v == 1),every([],(v)->true)]`, `[true,false,true]`},
		{"take", "import * from dw::core::Arrays\n", `["Mariano","Leandro","Julian"] take 2`, `take(["Mariano","Leandro","Julian"],2)`, `["Mariano","Leandro"]`},
		{"drop", "import * from dw::core::Arrays\n", `["Mariano","Leandro","Julian"] drop 2`, `drop(["Mariano","Leandro","Julian"],2)`, `["Julian"]`},
		{"partition", "import * from dw::core::Arrays\nfun isEven(item) = (item mod 2) == 0\n", `[0,1,2,3,4,5] partition (item)->isEven(item)`, `partition([0,1,2,3,4,5],(item)->isEven(item))`, `{"success": [0,2,4],"failure": [1,3,5]}`},
		{"divideBy", "import * from dw::core::Arrays\n", `[1,2,3,4,5] divideBy 2`, `divideBy([1,2,3,4,5],2)`, `[[1,2],[3,4],[5]]`},
		{"divideByObject", "import * from dw::core::Objects\nimport dw::core::Objects\n", `{a:1,b:true,a:2,b:false,c:3} divideBy 2`, `Objects::divideBy({a:1,b:true,a:2,b:false,c:3},2)`, `[{"a": 1,"b": true},{"a": 2,"b": false},{"c": 3}]`},
		{"firstWith", "import * from dw::core::Arrays\nvar users = [{name:\"Julian\"},{name:\"Mariano\"},{name:\"Mariano\", other:true}]\n", `users firstWith ((user,index)->user.name == "Mariano")`, `firstWith(users,(user,index)->user.name == "Mariano")`, `{"name": "Mariano"}`},
		{"mergeWith", "import * from dw::core::Objects\nimport dw::core::Objects\n", `{a:true,b:1} mergeWith {a:false,c:"Test"}`, `mergeWith({a:true,b:1},{a:false,c:"Test"})`, `{"b": 1,"a": false,"c": "Test"}`},
		{"update", "import * from dw::util::Values\n", `[{name:"Mariano"} update "name" with "Data Weave",[1,2,3] update 1 with 5]`, `[with(update({name:"Mariano"},"name"),(v)->"Data Weave"),with(update([1,2,3],1),(v)->5)]`, `[{"name": "Data Weave"},[1,5,3]]`},
		{"userFunction", "fun infix(a,b) = a ++ b\n", `"Data" infix "Weave"`, `infix("Data","Weave")`, `"DataWeave"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, form := range []struct{ name, body string }{
				{"infix", test.infix}, {"prefix", test.prefix},
			} {
				t.Run(form.name, func(t *testing.T) {
					source := "%dw 2.0\n" + test.header + "output application/json indent=false\n---\n" + form.body
					result, err := Execute(context.Background(), dataweave.Request{Source: source, APIVersion: "67.0"})
					if form.name == "prefix" && (test.name == "distinctBy" || test.name == "update") {
						assertInfixCompileError(t, result, err, "Expects `2` argument but got `1`")
						return
					}
					if err != nil || string(result.Data) != test.want {
						t.Fatalf("got %s, %v, want %s", result.Data, err, test.want)
					}
				})
			}
		})
	}
}

// The overload and short-circuit controls run in both rounds in testdata/infix/org.tsv.
func TestDataWeaveInfixOverloads(t *testing.T) {
	const source = `%dw 2.0
import * from dw::core::Arrays
import * from dw::core::Objects
import * from dw::util::Values
import * from dw::Runtime
fun pair(a,b) = [a,b]
output application/json indent=false
---
[
  {a:"b",a:"b",A:"b",a:"B"} distinctBy $,
  null pluck $,
  [] minBy $,
  null startsWith "x",
  null endsWith "x",
  null find "x",
  null then fail("unreachable"),
  [1,2,3] some (if ($ == 2) fail("unreachable") else true),
  [1,2,3] every (if ($ == 2) fail("unreachable") else false),
  [1] firstWith ($ == 2),
  [1,2,3] zip [4],
  [1,2,3] take -1,
  [1,2,3] drop 5,
  null mergeWith {a:1},
  "ab12cd34" replace /(\d+)/ with ((groups,i) -> groups[1] ++ (i as String)),
  {user:{name:"Mariano"}} update ["user",field("name")] with "Data Weave",
  [{role:"a"},{role:"b"}] update "role" with upper($),
  [1,2,3] update index(1) with ($ + 3),
  "a" pair "b" pair "c",
  do { fun local(a,b) = a + b --- 2 local 3 },
  do { fun then(a,b) = a + b --- 2 then 3 }
]`
	const want = `[{"a": "b","a": "B"},null,null,false,false,[],null,true,false,null,[[1,4]],[],[],{"a": 1},"ab120cd341",{"user": {"name": "Data Weave"}},[{"role": "A"},{"role": "B"}],[1,5,3],[["a","b"],"c"],5,5]`
	result, err := Execute(context.Background(), dataweave.Request{Source: source, APIVersion: "67.0"})
	if err != nil || string(result.Data) != want {
		t.Fatalf("got %s, %v, want %s", result.Data, err, want)
	}
}

// Salesforce rejects the unresolvable function at deployment. The other
// controls in testdata/infix/org.tsv produce values once deployment succeeds.
func TestDataWeaveInfixNativeControls(t *testing.T) {
	const header = "%dw 2.0\noutput application/json indent=false\n---\n"
	for _, test := range []struct {
		name, source, want string
	}{
		{"update-case-block", header + `{age:30} update {case age at .age -> age + 1}`, `{"age": 31}`},
		{"replace-lookbehind", header + `"my123" replace /(?<=my)\d+/ with "ID"`, `"myID"`},
		{"find-lookbehind", header + `"my123" find /(?<=my)\d+/`, `[[2]]`},
		{"update-missing", "%dw 2.0\nimport * from dw::util::Values\noutput application/json indent=false\n---\n" + `{a:1} update "missing" with 2`, `{"a": 1}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := Execute(context.Background(), dataweave.Request{Source: test.source, APIVersion: "67.0"})
			if err != nil || string(result.Data) != test.want {
				t.Fatalf("got %s, %v, want %s", result.Data, err, test.want)
			}
		})
	}
	t.Run("unknown-function", func(t *testing.T) {
		result, err := Execute(context.Background(), dataweave.Request{
			Source: header + `1 unavailableFunction 2`, APIVersion: "67.0",
		})
		assertInfixCompileError(t, result, err, "Unable to resolve reference of: `unavailableFunction`.")
	})
}

func assertInfixCompileError(t *testing.T, result dataweave.Result, err error, message string) {
	t.Helper()
	var diagnostic *dataweave.EngineError
	if !errors.As(err, &diagnostic) || diagnostic.Phase != "compile" ||
		diagnostic.Type != "DataWeaveCompileError" || !strings.Contains(diagnostic.Message, message) || len(result.Data) != 0 {
		t.Fatalf("got %q, %v, want a compile error containing %q", result.Data, err, message)
	}
}

// NATIVE testdata/infix/org.tsv records deployment and anonymous Apex outcomes
// for every resource and caller API from 50.0 through 68.0, twice.
func TestDataWeaveInfixNative(t *testing.T) {
	cases := make(map[string]string)
	for _, line := range infixCaptureLines(t, "cases.tsv", "id\tsource") {
		id, encoded, ok := strings.Cut(line, "\t")
		if _, duplicate := cases[id]; !ok || id == "" || duplicate {
			t.Fatalf("invalid or duplicate native case %q", id)
		}
		var source string
		if err := json.Unmarshal([]byte(encoded), &source); err != nil || source == "" {
			t.Fatalf("invalid source for %s: %v", id, err)
		}
		cases[id] = source
	}
	if len(cases) != 56 {
		t.Fatalf("got %d cases, want 56", len(cases))
	}

	seen := make(map[string]bool)
	for _, line := range infixCaptureLines(t, "org.tsv", "api\trepeat\tid\toutcome\tresult") {
		columns := strings.SplitN(line, "\t", 5)
		if len(columns) != 5 {
			t.Fatal("invalid native evidence row")
		}
		api, repeat, id, outcome, want := columns[0], columns[1], columns[2], columns[3], columns[4]
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil || major < 50 || major > 68 || api != fmt.Sprintf("%d.0", major) ||
			(repeat != "1" && repeat != "2") || cases[id] == "" || want == "" {
			t.Fatalf("invalid native evidence coordinates %q / %q / %q", api, repeat, id)
		}
		key := api + "/" + repeat + "/" + id
		if seen[key] {
			t.Fatalf("duplicate native evidence row %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			if major < 58 {
				// This row records the Metadata API gate before a script exists.
				deployError := "Not available for deploy for this API version"
				if major >= 53 {
					deployError = fmt.Sprintf("Property 'isGlobal' not valid in version %s", api)
				}
				if outcome != "deploy-error" || want != deployError {
					t.Fatalf("got %s %q, want deploy-error %q", outcome, want, deployError)
				}
				return
			}
			result, err := Execute(context.Background(), dataweave.Request{Source: cases[id], APIVersion: api})
			switch outcome {
			case "value":
				if err != nil {
					t.Fatal(err)
				}
				var actualJSON, nativeJSON bytes.Buffer
				if json.Compact(&actualJSON, result.Data) != nil || json.Compact(&nativeJSON, []byte(want)) != nil ||
					!bytes.Equal(actualJSON.Bytes(), nativeJSON.Bytes()) {
					t.Fatalf("got %s, want native %s", result.Data, want)
				}
			case "deploy-error":
				message := "Expects `2` argument but got `1`"
				switch id {
				case "distinctBy/prefix", "update/prefix":
				case "unknown-function":
					message = "Unable to resolve reference of: `unavailableFunction`."
				default:
					t.Fatalf("unexpected compile error for %s: %s", id, want)
				}
				if !strings.HasPrefix(want, "Dataweave compile error at ") || !strings.Contains(want, message) {
					t.Fatalf("unexpected native compile diagnostic: %s", want)
				}
				assertInfixCompileError(t, result, err, message)
			default:
				t.Fatalf("unexpected outcome %q: %s", outcome, want)
			}
		})
	}
	if want := 19 * 2 * len(cases); len(seen) != want {
		t.Fatalf("got %d evidence rows, want %d", len(seen), want)
	}
}

func infixCaptureLines(t *testing.T, name, header string) []string {
	t.Helper()
	raw, err := os.ReadFile("testdata/infix/" + name)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if lines[0] != header {
		t.Fatalf("unexpected header in %s: %q", name, lines[0])
	}
	return lines[1:]
}
