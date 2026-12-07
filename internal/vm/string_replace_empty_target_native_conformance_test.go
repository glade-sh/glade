package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestStringReplaceEmptyTargetNativeConformance(t *testing.T) {
	file, err := os.Open("testdata/conformance/string_replace_empty_target/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 195 || len(rows[0]) != 4 {
		t.Fatalf("unexpected native matrix: %d rows", len(rows))
	}
	for _, row := range rows[1:] {
		api, route, shape, want := row[0], row[1], row[2], row[3]
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			inputs := map[string]string{
				"lone_high": "hi", "lone_low": "lo", "pair": "hi + lo", "ascii": "'AB'",
				"pair_high": "hi + lo + hi", "low_pair": "lo + hi + lo",
			}
			input, ok := inputs[shape]
			if !ok {
				t.Fatalf("unknown input %q", shape)
			}
			source := fmt.Sprintf(`String hi = String.fromCharArray(new List<Integer>{55357});
String lo = String.fromCharArray(new List<Integer>{56832});
String src = %s;
System.assertEquals('%s', JSON.serialize(src.replace('', '|').getChars()));`, input, want)
			opts := CompileOptions{APIVersion: api}
			program, err := CompileAnonymousWithOptions(source, opts)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			switch route {
			case "anonymous":
				_, err = machine.Execute(program)
			case "test":
				const name = "ReplaceNeighbor"
				machine.EnableTestContext()
				if err := machine.RegisterClass(Class{
					Name: name, APIVersion: api, IsTest: true,
					Methods: map[string]Method{"observe": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: program}},
				}); err != nil {
					t.Fatal(err)
				}
				entry, compileErr := CompileAnonymousWithOptions("observe();", opts)
				if compileErr != nil {
					t.Fatal(compileErr)
				}
				_, err = machine.ExecuteTestInClass(entry, name)
			default:
				t.Fatalf("unknown route %q", route)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
