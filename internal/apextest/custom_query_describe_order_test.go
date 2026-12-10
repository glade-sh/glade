package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const customOrderDir = "testdata/conformance/custom_query_describe_order"

type orderObservation struct {
	shape, outcome, citation string
	success                  bool
}

// NATIVE mdt_query internal/apextest/testdata/conformance/custom_query_describe_order/org.tsv:782 anonymous 62.0
// NATIVE mdt_query internal/apextest/testdata/conformance/custom_query_describe_order/org.tsv:827 anonymous 67.0
// NATIVE record_types internal/apextest/testdata/conformance/custom_query_describe_order/org.tsv:688 anonymous 62.0
// NATIVE record_types internal/apextest/testdata/conformance/custom_query_describe_order/org.tsv:760 anonymous 67.0
func TestCustomQueryDescribeOrder(t *testing.T) {
	releaseRuntimeCachesAfterTest(t)
	family := gapFamily{dir: customOrderDir, adminFrom: []string{"RankOrderAccess"}}
	cases := family.readCases(t)
	rows := readCustomOrderRows(t, cases)
	for _, api := range []string{"62.0", "67.0"} {
		for order := 1; order <= 8; order++ {
			t.Run(fmt.Sprintf("order%d/api%s", order, api), func(t *testing.T) {
				index, org := customOrderProject(t, family, api, order)
				machine := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).newMachine()
				if order != 5 && order != 6 {
					seed := fmt.Sprintf("project/anonymous/seed%d.apex", 1+(order-1)%2)
					if _, err := runEdgeAnonymous(t, machine, index, api, customOrderSource(t, seed), vm.LimitModeStrict); err != nil {
						t.Fatal(err)
					}
				}
				prefix := fmt.Sprintf("o%d_", order)
				for _, c := range cases {
					if c.api != api || !strings.HasPrefix(c.id, prefix) {
						continue
					}
					t.Run(c.id, func(t *testing.T) {
						machine.ResetLimits()
						if err := machine.ResetStatics(); err != nil {
							t.Fatal(err)
						}
						res, err := runEdgeAnonymous(t, machine, index, api, customOrderSource(t, c.file), vm.LimitModeStrict)
						checkCustomOrderRows(t, rows[c.id], res, err, machine.Org)
					})
				}
			})
		}
	}
}

func customOrderSource(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(customOrderDir, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func readCustomOrderRows(t *testing.T, cases []gapCase) map[string][]orderObservation {
	t.Helper()
	manifest := make(map[string]gapCase, len(cases))
	for _, c := range cases {
		if _, ok := manifest[c.id]; ok || c.route != "anonymous" {
			t.Fatalf("invalid case %s", c.id)
		}
		manifest[c.id] = c
	}
	r := csv.NewReader(strings.NewReader(customOrderSource(t, "org.tsv")))
	r.Comma = '\t'
	table, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(table) != 865 || len(cases) != 120 || strings.Join(table[0], " ") != "id api route shape compiled success outcome" {
		t.Fatalf("incomplete capture: %d cases, %d TSV lines", len(cases), len(table))
	}
	byCase := map[string][]orderObservation{}
	for i, row := range table[1:] {
		c, ok := manifest[row[0]]
		if !ok || c.api != row[1] || c.route != row[2] || row[4] != "true" || (row[5] != "true" && row[5] != "false") {
			t.Fatalf("invalid observation on org.tsv:%d", i+2)
		}
		cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row[3], customOrderDir, i+2, c.route, c.api)
		byCase[c.id] = append(byCase[c.id], orderObservation{row[3], row[6], cite, row[5] == "true"})
	}
	if len(byCase) != len(cases) {
		t.Fatal("case without native observations")
	}
	return byCase
}

func customOrderProject(t *testing.T, family gapFamily, api string, order int) (typesys.Index, storage.OrgState) {
	t.Helper()
	root := family.writeProject(t, api)
	meta := filepath.Join(root, "force-app", "main", "default")
	if order == 3 || order == 4 || order >= 7 {
		const file = "Alpha.recordType-meta.xml"
		writeFile(t, filepath.Join(meta, "objects", "RankParent__c", "recordTypes", file), customOrderSource(t, "project/supplemental/"+file))
	}
	if order == 5 || order == 6 {
		dir := filepath.Join(meta, "customMetadata")
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(dir, os.DirFS(filepath.Join(customOrderDir, "project/supplemental/customMetadata"))); err != nil {
			t.Fatal(err)
		}
	}
	// These are the singleton schema deployment inputs recorded in RUN-FACTS.
	var deployments []string
	switch order {
	case 3, 7:
		deployments = []string{"Cfg__mdt", "RankParent__c", "RankText__c", "RankList__c", "RankIndex__c", "RankAuto__c"}
	case 4, 8:
		deployments = []string{"RankList__c", "RankParent__c", "RankAuto__c", "RankIndex__c", "RankText__c", "Cfg__mdt"}
	}
	if len(deployments) > 0 {
		writeCustomOrderPackageDirectories(t, root, meta, api, deployments)
	}
	index := loadTestIndex(t, root)
	// The native metadata-record reads deployed one record at a time.
	seedIndex := index
	seedIndex.CustomMetadataRecords = nil
	org := orgFromIndex(seedIndex)
	org.APIVersion = api
	byLabel := map[string]schema.CustomMetadataRecord{}
	for _, r := range index.CustomMetadataRecords {
		byLabel[r.Label] = r
	}
	if len(byLabel) != 17 {
		t.Fatal("expected seventeen distinct metadata labels")
	}
	if order == 3 || order == 4 || order >= 7 {
		if err := storage.ApplyCustomMetadataRecords(&org, index.CustomMetadataRecords); err != nil {
			t.Fatal(err)
		}
		return index, org
	}
	for i := 0; i < 17; i++ {
		n := (7*i + 3) % 17
		if order%2 == 0 {
			n = (5*i + 9) % 17
		}
		label := fmt.Sprintf("Key%02d", n)
		if order == 5 || order == 6 {
			label = fmt.Sprintf("Label%02d", 16-n)
		}
		record, ok := byLabel[label]
		if !ok {
			t.Fatalf("missing metadata label %s", label)
		}
		if err := storage.ApplyCustomMetadataRecords(&org, []schema.CustomMetadataRecord{record}); err != nil {
			t.Fatal(err)
		}
	}
	return index, org
}

func writeCustomOrderPackageDirectories(t *testing.T, root, meta, api string, deployments []string) {
	t.Helper()
	config := struct {
		PackageDirectories []project.PackageDirectory `json:"packageDirectories"`
		SourceAPIVersion   string                     `json:"sourceApiVersion"`
	}{
		PackageDirectories: []project.PackageDirectory{{Path: "force-app", Default: true}},
		SourceAPIVersion:   api,
	}
	for _, object := range deployments {
		rel := filepath.Join("objects", object, object+".object-meta.xml")
		source := filepath.Join(meta, rel)
		data, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		pkg := "deploy-" + object
		writeFile(t, filepath.Join(root, pkg, rel), string(data))
		if err := os.Remove(source); err != nil {
			t.Fatal(err)
		}
		config.PackageDirectories = append(config.PackageDirectories, project.PackageDirectory{Path: pkg})
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), string(data))
}

func checkCustomOrderRows(t *testing.T, rows []orderObservation, res vm.Result, err error, org *storage.OrgState) {
	t.Helper()
	if !rows[0].success || err != nil {
		var e *vm.RuntimeError
		if len(rows) != 1 || rows[0].success || !errors.As(err, &e) {
			t.Fatalf("%s: got %v, want %s", rows[0].citation, err, rows[0].outcome)
		}
		if got := e.TestExceptionType() + ": " + e.ExceptionMessage(); got != rows[0].outcome {
			t.Fatalf("%s: got %q, want %q", rows[0].citation, got, rows[0].outcome)
		}
		return
	}
	var lines []string
	for _, line := range res.Debug {
		if _, payload, ok := strings.Cut(line, "OBS|"); ok {
			lines = append(lines, payload)
		}
	}
	if len(lines) != len(rows) {
		t.Fatalf("%s: got %d observations, want %d", rows[0].citation, len(lines), len(rows))
	}
	for i, row := range rows {
		shape, got, ok := strings.Cut(lines[i], "|")
		if !row.success || !ok || shape != row.shape {
			t.Fatalf("%s: unexpected observation %q", row.citation, lines[i])
		}
		want := row.outcome
		if shape == "mdt_id_control" {
			// Metadata IDs differ by org. Compare multiplicity before
			// checking the sequence against the replay's own IDs.
			actual, expected := strings.Split(got, ","), strings.Split(want, ",")
			slices.Sort(actual)
			slices.Sort(expected)
			if !slices.Equal(actual, expected) {
				t.Errorf("%s: got %q, want members %q", row.citation, got, want)
				continue
			}
			records := org.Objects["Cfg__mdt"].Records
			var byID []string
			for _, id := range slices.Sorted(maps.Keys(records)) {
				name, _ := records[id].GetField("DeveloperName")
				byID = append(byID, name.String)
			}
			want = strings.Join(byID, ",")
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", row.citation, got, want)
		}
	}
}
