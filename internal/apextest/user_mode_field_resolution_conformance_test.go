package apextest_test

import (
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

func TestUserModeFieldResolutionAcrossAPIVersions(t *testing.T) {
	family := filepath.Join("testdata", "conformance")
	const familyName = "user_mode_field_resolution/serialized"
	native := map[[3]string]string{}
	for _, row := range fieldResolutionRows(t, filepath.Join(family, familyName, "org.tsv"), "api_version", "class", "method", "outcome") {
		key := [3]string{row[0], row[1], row[2]}
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate native observation for %v", key)
		}
		native[key] = row[3]
	}
	type fixture struct {
		project, version, class string
		methods                 map[string]string
	}
	var fixtures []*fixture
	byClass := map[string]*fixture{}
	cases := fieldResolutionRows(t, filepath.Join(family, familyName, "cases.tsv"), "project", "fixture_api", "class", "method", "capture_id")
	for _, row := range cases {
		class, method := row[2], row[3]
		f := byClass[class]
		if f == nil {
			f = &fixture{row[0], row[1], class, map[string]string{}}
			byClass[class] = f
			fixtures = append(fixtures, f)
		}
		if _, exists := f.methods[method]; exists || f.project != row[0] || f.version != row[1] {
			t.Fatalf("invalid case for %s.%s", class, method)
		}
		f.methods[method] = row[4]
	}
	if len(cases) != 12 || len(native) != 19*12 {
		t.Fatalf("incomplete matrix: %d methods and %d observations", len(cases), len(native))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			for _, f := range fixtures {
				t.Run(f.class, func(t *testing.T) {
					root := t.TempDir()
					if err := os.CopyFS(root, os.DirFS(filepath.Join(family, f.project))); err != nil {
						t.Fatal(err)
					}
					err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
						if err != nil || entry.IsDir() || !(entry.Name() == "sfdx-project.json" || strings.HasSuffix(path, ".cls-meta.xml")) {
							return err
						}
						body := strings.ReplaceAll(string(c12Read(t, path)), f.version, api)
						return os.WriteFile(path, []byte(body), 0600)
					})
					if err != nil {
						t.Fatal(err)
					}
					index := c12LoadIndex(t, root)
					c12VerifyContext(t, index, f.class, "", api)
					for _, method := range slices.Sorted(maps.Keys(f.methods)) {
						t.Run(method, func(t *testing.T) {
							run := apextest.Run(index, apextest.Options{
								SelectedClasses: []string{f.class}, SelectedMethod: method,
								NoDiskCache: true, Parallelism: 1,
							})
							if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
								t.Fatal("expected one selected Apex method")
							}
							raw, err := c12CapturePayload(run.Suites[0].Cases[0], f.class, method, f.methods[method])
							if err != nil {
								t.Fatal("missing complete capture assertion from the selected method")
							}
							key := [3]string{api, f.class, method}
							want, ok := native[key]
							if !ok {
								t.Fatal("missing native observation")
							}
							got := string(raw)
							if strings.HasPrefix(f.methods[method], "c11.") {
								got = fieldResolutionRedactIDs(t, raw)
							}
							if got != want {
								t.Fatal("serialized Apex capture differs from native")
							}
						})
					}
				})
			}
		})
	}
}

func fieldResolutionRows(t *testing.T, path string, header ...string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true // The final TSV column contains unquoted Apex JSON.
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], header) {
		t.Fatalf("invalid capture table %s: %v", path, err)
	}
	return rows[1:]
}

func fieldResolutionRedactIDs(t *testing.T, raw []byte) string {
	t.Helper()
	object, err := c12JSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	payload := string(raw)
	for key, prefix := range map[string]string{"orgId": "00D", "userId": "005", "profileId": "00e"} {
		id, ok := object[key].(string)
		if !ok || !originalValid18(id) || !strings.HasPrefix(id, prefix) {
			t.Fatalf("invalid identity at %s", key)
		}
		payload = strings.ReplaceAll(payload, fmt.Sprintf("%q", id), fmt.Sprintf("%q", "<ID:"+prefix+">"))
	}
	return payload
}
