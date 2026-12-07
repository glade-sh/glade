package vm

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestOrderDraftOriginalNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/order_draft_original"
	readRows := func(file string) [][]string {
		t.Helper()
		reader := csv.NewReader(strings.NewReader(readFixture(t, filepath.Join(dir, file))))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	cases, observations := readRows("cases.tsv"), readRows("org.tsv")
	inputs := map[string][]string{}
	for _, row := range cases[1:] {
		inputs[row[0]] = row
	}
	type result struct{ code, message, fields string }
	want := map[string]result{}
	for _, row := range observations[1:] {
		key := row[1] + "/" + row[6]
		if _, duplicate := want[key]; duplicate || row[7] != "200" {
			t.Fatalf("invalid native observation %s", key)
		}
		want[key] = result{row[2], row[3], row[4]}
	}
	const cells = 19 * 2 * 2
	if len(cases)-1 != cells || len(want) != 2*cells {
		t.Fatalf("got %d cases and %d observations", len(cases)-1, len(want))
	}
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		for _, route := range []string{"anonymous", "istest"} {
			for _, parent := range []string{"draft", "activated"} {
				id := fmt.Sprintf("%s-%d-%s", route, api, parent)
				t.Run(id, func(t *testing.T) {
					input := inputs[id]
					if len(input) != 6 || input[1] != version || input[2] != route || input[3] != parent {
						t.Fatal("missing or mismatched case")
					}
					first, ok1 := want[id+"/1"]
					second, ok2 := want[id+"/2"]
					if !ok1 || !ok2 || first != second || first.code != input[5] {
						t.Fatal("missing or inconsistent native repetitions")
					}
					var source strings.Builder
					for _, file := range strings.Split(input[4], "+") {
						source.WriteString(readFixture(t, filepath.Join(dir, file)))
						source.WriteByte('\n')
					}
					program, err := CompileAnonymousWithOptions(source.String(), CompileOptions{APIVersion: version})
					if err != nil {
						t.Fatal(err)
					}
					machine := newFinanceOrderProbeVM(version)
					storage.ApplyProjectOrgShape(machine.Org, []string{"ReductionOrders"})
					if route == "istest" {
						machine.EnableTestContext()
						_, err = machine.ExecuteTestInClass(program, fmt.Sprintf("OrderSuffix%d", api))
					} else {
						_, err = machine.Execute(program)
					}
					if first.code == "SUCCESS" {
						if err != nil {
							t.Fatal(err)
						}
						return
					}
					if err == nil {
						t.Fatal("Glade accepted the rejected reduction")
					}
					_, payload, found := strings.Cut(err.Error(), "OBS=")
					var got []string
					if !found || json.NewDecoder(strings.NewReader(payload)).Decode(&got) != nil {
						t.Fatalf("missing DML observation: %v", err)
					}
					if len(got) != 4 || got[0] != first.code || got[1] != first.message || got[2] != first.fields || got[3] != "1" {
						t.Fatalf("Glade %q, native %+v (one error)", got, first)
					}
				})
			}
		}
	}
}
