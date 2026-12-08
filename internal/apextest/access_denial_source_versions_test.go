package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Replay the saved test method and the sharing helper at the source version
// used in the native capture. SamFmt, which only formats the observation,
// retains its deployed API. Each selected method gets its own test transaction.
func TestAccessDenialSourceVersions(t *testing.T) {
	const root = "testdata/conformance"
	file, err := os.Open(filepath.Join(root, "access_denial_source_versions", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 4
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != "api,family,method,message" {
		t.Fatal("missing native observation header")
	}
	type group struct{ family, api string }
	expected := make(map[group]map[string]string)
	for _, row := range rows[1:] {
		key := group{row[1], row[0]}
		if expected[key] == nil {
			expected[key] = make(map[string]string)
		}
		if _, ok := expected[key][row[2]]; ok || row[3] == "" {
			t.Fatalf("duplicate or empty row for %v %s", key, row[2])
		}
		expected[key][row[2]] = row[3]
	}

	if len(expected) != 3*19 {
		t.Fatalf("got %d family/version groups, want 57", len(expected))
	}

	for _, fixture := range []struct {
		family  string
		entry   string
		helpers []string
		methods int
	}{
		{"sharing_access_gate", "SamGate55", nil, 9},
		{"sharing_access_modes", "SamProbe62", []string{"SamShW62", "SamShWo62"}, 20},
		{"standard_custom_field_scoped", "Probe62", nil, 3},
	} {
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			t.Run(fixture.family+"/"+api, func(t *testing.T) {
				want := expected[group{fixture.family, api}]
				methodCount := fixture.methods
				if fixture.family == "sharing_access_gate" && major <= 54 {
					methodCount++ // Mixed-row partial insert captured at APIs 50–54.
				}
				if len(want) != methodCount {
					t.Fatalf("got %d native methods, want %d", len(want), methodCount)
				}
				project := t.TempDir()
				if err := os.CopyFS(project, os.DirFS(filepath.Join(root, fixture.family, "project"))); err != nil {
					t.Fatal(err)
				}
				for _, class := range append([]string{fixture.entry}, fixture.helpers...) {
					path := filepath.Join(project, "force-app", "main", "default", "classes", class+".cls-meta.xml")
					body, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					before, tail, found := strings.Cut(string(body), "<apiVersion>")
					_, after, closed := strings.Cut(tail, "</apiVersion>")
					if !found || !closed {
						t.Fatalf("missing apiVersion in %s", class)
					}
					writeFile(t, path, before+"<apiVersion>"+api+"</apiVersion>"+after)
				}
				index := loadTestIndex(t, project)
				opts := Options{SelectedClasses: []string{fixture.entry}, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict}
				var cases []TestCase
				for _, test := range Discover(index, opts) {
					if _, ok := want[test.MethodName]; ok {
						if test.APIVersion != api {
							t.Fatalf("%s compiled at %s, want %s", test.MethodName, test.APIVersion, api)
						}
						cases = append(cases, test)
					}
				}
				results := RunCasesContext(t.Context(), index, opts, cases)
				if len(cases) != len(want) || len(results.Suites) != 1 || len(results.Suites[0].Cases) != len(want) {
					t.Fatalf("incomplete fixture replay, discovered %d methods and ran %+v", len(cases), results.Summary())
				}
				for _, test := range results.Suites[0].Cases {
					if test.Problem == nil {
						t.Errorf("%s did not report a native observation", test.MethodName)
						continue
					}
					got := test.Problem.Type + ": " + test.Problem.NativeResultMessage()
					if got != want[test.MethodName] {
						t.Errorf("%s\nnative: %q\n glade: %q", test.MethodName, want[test.MethodName], got)
					}
				}
			})
		}
	}
}
