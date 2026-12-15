package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
)

const nullsOrderMessagingLookupFixture = "testdata/conformance/nulls_order_messaging_lookup"

func nullsOrderMessagingLookupRows(t *testing.T) []nullsOrderRow {
	t.Helper()
	f, err := os.Open(filepath.Join(nullsOrderMessagingLookupFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 286 {
		t.Fatalf("native observations=%d, want 285", len(rows)-1)
	}
	observations := make([]nullsOrderRow, 0, len(rows)-1)
	for _, row := range rows[1:] {
		observation := nullsOrderRow{api: row[0], object: row[1], field: row[2]}
		if err := json.Unmarshal([]byte(row[3]), &observation.observation); err != nil {
			t.Fatal(err)
		}
		observations = append(observations, observation)
	}
	return observations
}

func TestNullsOrderMessagingLookupClassification(t *testing.T) {
	checked := 0
	for _, row := range nullsOrderMessagingLookupRows(t) {
		if _, skip := row.observation["skip"]; skip {
			continue
		}
		checked++
		order := nullsOrderOf(row.observation)
		ignored := nullsOrderEqual(order, nullsOrderIgnored)
		if !ignored && !nullsOrderEqual(order, nullsOrderHonoured) {
			t.Errorf("%s %s.%s unclassified order %v", row.api, row.object, row.field, order)
			continue
		}
		if got := soql.StandardLookupIgnoresNullsClause(row.object, row.field); got != ignored {
			t.Errorf("%s %s.%s native ignores NULLS=%v; Glade=%v", row.api, row.object, row.field, ignored, got)
		}
	}
	if checked != 52 {
		t.Fatalf("classified observations=%d, want 52", checked)
	}
}

// m01 attempts BusinessHours before creating the queues and channels. Replay
// the saved method so that a refused insert leaking into mixed-DML history
// fails all three subsequent lookups.
func TestNullsOrderMessagingChannelSequenceNativeConformance(t *testing.T) {
	rows := nullsOrderMessagingLookupRows(t)
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyFixture := func(from, to string) {
				t.Helper()
				body, err := os.ReadFile(filepath.Join(nullsOrderMessagingLookupFixture, from))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, to), string(body))
			}
			copyFixture("scratch-def.json", "config/project-scratch-def.json")
			copyFixture("project/sfdx-project.json", "sfdx-project.json")
			class := "NullProbe" + api + "_00"
			for _, name := range []string{"NullCore" + api, class} {
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					path := filepath.Join("force-app/main/default/classes", name+suffix)
					copyFixture(filepath.Join("project", path), path)
				}
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "m01", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected one captured m01 observation, got %+v", run.Summary())
			}
			_, payload, ok := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "CAPTURE|MessagingChannel|")
			var actual map[string]map[string]any
			if !ok || json.Unmarshal([]byte(payload), &actual) != nil {
				t.Fatalf("invalid capture: %s", run.Suites[0].Cases[0].Problem.Message)
			}
			for _, row := range rows {
				if row.api != api+".0" || row.object != "MessagingChannel" {
					continue
				}
				got := actual[row.field]
				if want, skipped := row.observation["skip"]; skipped {
					if got["skip"] != want {
						t.Errorf("%s: skipped with %v, want %v", row.field, got["skip"], want)
					}
				} else if want := nullsOrderOf(row.observation); !nullsOrderEqual(nullsOrderOf(got), want) {
					t.Errorf("%s: order %v, want %v (skip: %v)", row.field, nullsOrderOf(got), want, got["skip"])
				}
			}
		})
	}
}
