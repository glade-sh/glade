package apextest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/soql"
)

const nullsOrderStandardLookupsFixture = "testdata/conformance/nulls_order_standard_lookups"

var nullsOrderTails = []string{"NULLS FIRST", "NULLS LAST", "ASC", "DESC", "DESC NULLS LAST"}

// N holds the null lookup, L and H the lower and higher parent Id.
var (
	nullsOrderHonoured = []string{"NLH", "LHN", "NLH", "NHL", "HLN"}
	nullsOrderIgnored  = []string{"NLH", "NLH", "NLH", "HLN", "HLN"}
)

// nullsOrderUnexplained is the one probed field whose rows match neither
// shape: every order returned insertion order. Glade does not model it.
var nullsOrderUnexplained = map[string]bool{"CommSubscriptionConsent.DataUsePurposeId": true}

type nullsOrderRow struct {
	api, object, field, source string
	observation                map[string]any
}

func nullsOrderRows(t *testing.T) []nullsOrderRow {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(nullsOrderStandardLookupsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if lines[0] != "api\tobject\tfield\tsource\tobservation" {
		t.Fatal("invalid nulls order header")
	}
	wantCounts := map[string]int{
		"50.0": 480, "51.0": 480, "52.0": 480, "53.0": 480,
		"54.0": 480, "55.0": 480, "56.0": 480,
		"62.0": 465, "67.0": 467,
	}
	counts := make(map[string]int, len(wantCounts))
	var rows []nullsOrderRow
	for _, line := range lines[1:] {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 {
			t.Fatal("invalid nulls order row")
		}
		row := nullsOrderRow{api: cells[0], object: cells[1], field: cells[2], source: cells[3]}
		if err := json.Unmarshal([]byte(cells[4]), &row.observation); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, row)
		counts[row.api]++
	}
	if !maps.Equal(counts, wantCounts) {
		t.Fatalf("native row counts by API = %v, want %v", counts, wantCounts)
	}
	return rows
}

func nullsOrderOf(observation map[string]any) []string {
	out := make([]string, len(nullsOrderTails))
	for i, tail := range nullsOrderTails {
		out[i], _ = observation[tail].(string)
	}
	return out
}

func nullsOrderEqual(a, b []string) bool {
	return strings.Join(a, ",") == strings.Join(b, ",")
}

// Native rows: nulls_order_standard_lookups org.tsv. Every probed lookup either
// honours the NULLS clause or ignores it, and the Glade classification
// follows every probed field.
func TestNullsOrderStandardLookupsClassification(t *testing.T) {
	probed, historicalProbed := 0, 0
	for _, row := range nullsOrderRows(t) {
		if _, skipped := row.observation["skip"]; skipped {
			continue
		}
		probed++
		if row.api == "62.0" || row.api == "67.0" {
			historicalProbed++
		}
		name := row.object + "." + row.field
		order := nullsOrderOf(row.observation)
		if nullsOrderUnexplained[name] {
			continue
		}
		ignored := nullsOrderEqual(order, nullsOrderIgnored)
		if !ignored && !nullsOrderEqual(order, nullsOrderHonoured) {
			t.Errorf("%s %s: unclassified native order %v", row.api, name, order)
			continue
		}
		if got := soql.StandardLookupIgnoresNullsClause(row.object, row.field); got != ignored {
			t.Errorf("%s %s: native ignores the NULLS clause=%v; Glade=%v", row.api, name, ignored, got)
		}
	}
	if historicalProbed != 270 || probed-historicalProbed != 1097 {
		t.Fatalf("probed rows = %d historical and %d new, want 270 and 1097", historicalProbed, probed-historicalProbed)
	}
}

// The hand-written probe classes replay in Glade at each captured API.
// Every natively probed core lookup returns the five native orders.
func TestNullsOrderStandardLookupsNativeConformance(t *testing.T) {
	want := map[string][]string{}
	apiVersions := map[string]bool{}
	for _, row := range nullsOrderRows(t) {
		if _, skipped := row.observation["skip"]; row.source == "hand" && !skipped {
			want[row.api+"|"+row.object+"|"+row.field] = nullsOrderOf(row.observation)
			apiVersions[row.api] = true
		}
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	classes := filepath.Join(nullsOrderStandardLookupsFixture, "project", "force-app", "main", "default", "classes")
	var selected []string
	for api := range apiVersions {
		name := "NullCoreHand" + strings.TrimSuffix(api, ".0")
		template, templateAPI := "NullCoreHand67", "67.0"
		if api == "62.0" {
			template, templateAPI = name, api
		}
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			body, err := os.ReadFile(filepath.Join(classes, template+suffix))
			if err != nil {
				t.Fatal(err)
			}
			source := strings.ReplaceAll(string(body), template, name)
			source = strings.Replace(source, "<apiVersion>"+templateAPI+"</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
			writeFile(t, filepath.Join(root, "force-app", "main", "default", "classes", name+suffix), source)
		}
		selected = append(selected, name)
	}
	sort.Strings(selected)
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("project compilation: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
	seen := 0
	for _, suite := range run.Suites {
		for _, tc := range suite.Cases {
			if tc.Problem == nil {
				t.Errorf("%s.%s: no observation", tc.ClassName, tc.MethodName)
				continue
			}
			_, capture, ok := strings.Cut(tc.Problem.Message, "CAPTURE|")
			parts := strings.SplitN(capture, "|", 3)
			if !ok || len(parts) != 3 {
				t.Errorf("%s.%s: %s", tc.ClassName, tc.MethodName, tc.Problem.Message)
				continue
			}
			key := strings.TrimPrefix(tc.ClassName, "NullCoreHand") + ".0|" + parts[0] + "|" + parts[1]
			native, captured := want[key]
			if !captured {
				continue
			}
			seen++
			var observation map[string]any
			if err := json.Unmarshal([]byte(strings.TrimSpace(parts[2])), &observation); err != nil {
				t.Errorf("%s: %v", key, err)
				continue
			}
			if got := nullsOrderOf(observation); !nullsOrderEqual(got, native) {
				t.Errorf("%s: native %v; Glade %v (%v)", key, native, got, observation["skip"])
			}
		}
	}
	if seen != len(want) {
		t.Fatalf("replayed %d of %d native rows", seen, len(want))
	}
}
