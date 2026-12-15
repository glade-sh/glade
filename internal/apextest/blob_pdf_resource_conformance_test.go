package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// Replay the resources and their controls through the same saved class and
// Tooling request as the native matrix.
func TestBlobPDFSavedResourceConformance(t *testing.T) {
	const fixture = "testdata/conformance/blob_pdf_rendering"
	const method = "probeA"
	const prefix = "System.AssertException: Assertion Failed: TOPDF_TEST_ROUTE:"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "native-api-matrix.tsv"), "api,method,assertion_message")
	messages := map[string]string{}
	for _, row := range rows {
		if row[1] == method {
			if _, exists := messages[row[0]]; exists {
				t.Fatalf("duplicate native observation for API %s", row[0])
			}
			messages[row[0]] = row[2]
		}
	}
	decode := func(t *testing.T, message string) map[string]any {
		t.Helper()
		payload, ok := strings.CutPrefix(message, prefix)
		if !ok {
			t.Fatal("missing saved PDF assertion")
		}
		var result map[string]any
		if err := json.Unmarshal([]byte(payload), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	// Preserve the relationship between complete mixed-font documents in a
	// native assertion. Independent per-document alternatives would admit
	// orders that never occurred together in any captured run.
	mixed := []string{"malformed_html", "simple_html", "table"}
	type mixedDocuments [3]any
	readMixed := func(cases map[string]any) mixedDocuments {
		return mixedDocuments{cases[mixed[0]], cases[mixed[1]], cases[mixed[2]]}
	}
	var observed []mixedDocuments
	for _, message := range messages {
		observed = append(observed, readMixed(decode(t, message)))
	}
	subset := regexp.MustCompile(`^[A-Z]{6}\+ArialUnicodeMS$`)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			native := decode(t, messages[api])
			local := decode(t, savedPDFTestAssertion(t, api, method))
			names := slices.Sorted(maps.Keys(native))
			if got := slices.Sorted(maps.Keys(local)); len(names) != 20 || !slices.Equal(got, names) {
				t.Fatalf("saved PDF cases: Glade %v, native %v", got, names)
			}
			gotMixed := readMixed(local)
			if !slices.ContainsFunc(observed, func(run mixedDocuments) bool { return reflect.DeepEqual(run, gotMixed) }) {
				t.Errorf("mixed-font documents do not match any complete native observation: %v", gotMixed)
			}
			// Only font order varies for these three cases. Compare the
			// remaining fields to the capture at this exact version.
			for _, name := range mixed {
				native[name].(map[string]any)["fo"] = local[name].(map[string]any)["fo"]
			}

			// Pin the native and local values of the five deferred fields.
			for _, name := range []string{"img_external", "img_data_uri"} {
				image, _ := native[name].(map[string]any)
				if image["size"] != 2496.0 {
					t.Fatalf("%s: native size %v", name, image["size"])
				}
				image["size"] = 1396.0
			}
			doc, _ := native["unicode_font"].(map[string]any)
			fonts, _ := doc["fo"].([]any)
			if len(fonts) != 2 || fonts[0] != fonts[1] || !subset.MatchString(fmt.Sprint(fonts[0])) ||
				doc["n"] != 10.0 || doc["size"] != 66560.0 {
				t.Fatalf("unexpected native Unicode font observation: %v", doc)
			}
			doc["fo"], doc["n"], doc["size"] = []any{"Times-Roman"}, 6.0, 958.0
			for _, name := range names {
				if !reflect.DeepEqual(local[name], native[name]) {
					t.Errorf("%s: Glade %v, expected %v", name, local[name], native[name])
				}
			}
		})
	}
}

func savedPDFTestAssertion(t *testing.T, api, method string) string {
	t.Helper()
	const fixture = "testdata/conformance/blob_pdf_rendering"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	copyTree(t, filepath.Join(fixture, "project/main"), filepath.Join(root, "force-app/main"), api)
	report := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{"PdfProbeTest"}, SelectedMethod: method,
		ToolingAPIVersion: api, NoDiskCache: true, Parallelism: 1,
	})
	if report.ToolingAPIVersion != api || len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected named test selection: %+v", report.Summary())
	}
	result := report.Suites[0].Cases[0]
	if result.ClassName != "PdfProbeTest" || result.MethodName != method || result.Problem == nil {
		t.Fatalf("missing PdfProbeTest.%s result", method)
	}
	return result.Problem.Type + ": " + result.Problem.Message
}

// Run the complete named test so changes to pagination, metadata extraction
// or JSON serialization are caught alongside changes to trailer generation.
func TestBlobPDFSavedProbeBConformance(t *testing.T) {
	const matrix = "testdata/conformance/blob_pdf_rendering/native-api-matrix.tsv"
	const prefix = "System.AssertException: Assertion Failed: TOPDF_TEST_ROUTE:"
	rows := readReleaseGateTSV(t, matrix, "api,method,assertion_message")
	trailer := regexp.MustCompile(`^<([0-9a-f]{32})><([0-9a-f]{32})>$`)
	stable := func(t *testing.T, message string) string {
		t.Helper()
		payload, ok := strings.CutPrefix(message, prefix)
		if !ok {
			t.Fatal("missing saved probeB assertion")
		}
		var obs struct {
			Determinism map[string]json.RawMessage
		}
		if err := json.Unmarshal([]byte(payload), &obs); err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		for _, key := range []string{"info1", "info2"} {
			var info struct{ ID, CreationDate, ModDate string }
			if err := json.Unmarshal(obs.Determinism[key], &info); err != nil {
				t.Fatal(err)
			}
			const layout = "D:20060102150405Z"
			stamp, err := time.Parse(layout, info.CreationDate)
			if err != nil || stamp.Format(layout) != info.CreationDate || info.ModDate != info.CreationDate {
				t.Fatalf("%s: invalid PDF dates %q and %q", key, info.CreationDate, info.ModDate)
			}
			pair := trailer.FindStringSubmatch(info.ID)
			if pair == nil {
				t.Fatalf("%s: invalid trailer IDs", key)
			}
			for _, id := range pair[1:] {
				if ids[id] {
					t.Fatalf("%s: repeated trailer ID", key)
				}
				ids[id] = true
			}
			// Limit substitutions to the three verified fields. Everything
			// else, including the assertion's field order, compares exactly.
			for _, field := range []struct{ name, value string }{
				{"creationDate", info.CreationDate}, {"modDate", info.ModDate}, {"id", info.ID},
			} {
				token := fmt.Sprintf(`"%s":"%s"`, field.name, field.value)
				payload = strings.Replace(payload, token, fmt.Sprintf(`"%s":"<render value>"`, field.name), 1)
			}
		}
		return payload
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row[1] != "probeB" {
			continue
		}
		api := row[0]
		if seen[api] {
			t.Fatalf("duplicate probeB observation for API %s", api)
		}
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			want := stable(t, row[2])
			got := stable(t, savedPDFTestAssertion(t, api, "probeB"))
			if got != want {
				t.Errorf("saved probeB assertion differs\nGlade:  %s\nnative: %s", got, want)
			}
		})
	}
	for version := 50; version <= 68; version++ {
		if !seen[fmt.Sprintf("%d.0", version)] {
			t.Errorf("missing probeB observation for API %d.0", version)
		}
	}
}
