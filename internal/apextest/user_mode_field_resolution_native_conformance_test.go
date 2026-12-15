package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
)

type fieldResolutionCapture struct {
	marker      string
	observation map[string]any
}

func TestUserModeFieldResolutionNativeConformance(t *testing.T) {
	const fixtures = "testdata/conformance"
	dir := filepath.Join(fixtures, "user_mode_field_resolution", "per_api")
	cases := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "project,classes_dir,class,original_api,methods")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "source_api,class,method,capture_id,observation")
	native := make(map[[3]string]fieldResolutionCapture, len(rows))
	for i, row := range rows {
		key := [3]string{row[0], row[1], row[2]}
		var observation map[string]any
		if _, duplicate := native[key]; duplicate || row[3] == "" || json.Unmarshal([]byte(row[4]), &observation) != nil || observation == nil {
			t.Fatalf("invalid native capture at org.tsv line %d", i+2)
		}
		native[key] = fieldResolutionCapture{row[3], observation}
	}

	methodsByClass := make(map[string][]string)
	totalMethods := 0
	for _, row := range cases {
		class := row[2]
		methods := strings.Fields(row[4])
		if _, duplicate := methodsByClass[class]; duplicate || len(methods) == 0 {
			t.Fatalf("duplicate or empty class selection for %s", class)
		}
		methodsByClass[class] = methods
		totalMethods += len(methods)
	}
	if totalMethods != 19 || len(native) != 19*totalMethods {
		t.Fatalf("incomplete field resolution matrix: %d methods, %d native captures", totalMethods, len(native))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			for _, row := range cases {
				project, classesDir, class, originalAPI := row[0], row[1], row[2], row[3]
				t.Run(class, func(t *testing.T) {
					root := t.TempDir()
					if err := os.CopyFS(root, os.DirFS(filepath.Join(fixtures, project))); err != nil {
						t.Fatal(err)
					}
					for _, rel := range []string{"sfdx-project.json", filepath.Join(classesDir, class+".cls-meta.xml")} {
						path := filepath.Join(root, rel)
						content, err := os.ReadFile(path)
						if err != nil {
							t.Fatal(err)
						}
						if strings.Count(string(content), originalAPI) != 1 {
							t.Fatalf("expected one original API version in %s", rel)
						}
						writeFile(t, path, strings.Replace(string(content), originalAPI, api, 1))
					}
					index := loadTestIndex(t, root)
					opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1}
					methods := methodsByClass[class]
					var selected []TestCase
					for _, c := range Discover(index, opts) {
						if c.ClassName == class && slices.Contains(methods, c.MethodName) {
							if c.APIVersion != api {
								t.Fatalf("%s has source API %s", c.MethodName, c.APIVersion)
							}
							selected = append(selected, c)
						}
					}
					if len(selected) != len(methods) {
						t.Fatalf("discovered %d of %d methods", len(selected), len(methods))
					}
					report := RunCasesContext(t.Context(), index, opts, selected)
					if len(report.Suites) != 1 || len(report.Suites[0].Cases) != len(methods) {
						t.Fatal("incomplete class replay")
					}
					seen := make(map[string]bool)
					for _, c := range report.Suites[0].Cases {
						method := c.MethodName
						if c.ClassName != class || !slices.Contains(methods, method) || seen[method] {
							t.Fatalf("unexpected or repeated result for %s", method)
						}
						seen[method] = true
						t.Run(method, func(t *testing.T) {
							expected, ok := native[[3]string{api, class, method}]
							if !ok {
								t.Fatal("missing native capture")
							}
							checkFieldResolutionCapture(t, c, expected)
						})
					}
				})
			}
		})
	}
}

func checkFieldResolutionCapture(t *testing.T, c testreport.Case, expected fieldResolutionCapture) {
	t.Helper()
	if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" {
		t.Fatal("test did not reach its capture assertion")
	}
	got, err := parseCaptureObservation(c.Problem.Message, expected.marker)
	if err != nil {
		t.Fatal(err)
	}
	// These two context IDs appear in the C11 fixtures. Validate their
	// type and checksum before normalizing the per-org identity.
	for field, prefix := range map[string]string{"orgId": "00D", "profileId": "00e"} {
		if value, present := got[field]; present {
			id, ok := value.(string)
			if !ok || len(id) != 18 || !strings.HasPrefix(id, prefix) || storage.ValidateID(storage.ID(id)) != nil || storage.ID18(id[:15]) != id {
				t.Fatalf("invalid %s", field)
			}
			got[field] = "<" + prefix + ":1>"
		}
	}
	if !reflect.DeepEqual(normalizeCaptureIdentities(got), expected.observation) {
		t.Fatal("query capture differs from Salesforce")
	}
}
