package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/orgdescribe"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedDescribeDebugRecords(t *testing.T) {
	native := savedFieldDebugRows(t)
	var objects []string
	for entry := range native["50.0"] {
		if _, object, ok := strings.Cut(entry, ".fields"); ok {
			objects = append(objects, object)
		}
	}
	slices.Sort(objects)
	if len(objects) != 175 {
		t.Fatalf("got %d historical describe targets, want 175", len(objects))
	}
	classes := map[string]string{
		"OracleDescribeFields": readTestFile(t, "testdata/conformance/saved_field_names/OracleDescribeFields.cls"),
		"DControl": `@IsTest private class DControl {
            @IsTest static void accept() { OracleDescribeFields.probe('Account'); }
            @IsTest static void reject() { OracleDescribeFields.probe('AbsentFieldListControl__c'); }
        }`,
	}
	// The sweep assigned 24 test methods to each numbered wrapper.
	for i := 0; i < len(objects); i += 24 {
		name := fmt.Sprintf("OracleDescribeFields%02d", i/24)
		var source strings.Builder
		fmt.Fprintf(&source, "@IsTest(SeeAllData=false) private class %s {\n", name)
		for _, object := range objects[i:min(i+24, len(objects))] {
			fmt.Fprintf(&source, "@IsTest static void fields%s() { OracleDescribeFields.probe('%s'); }\n", object, object)
		}
		classes[name] = source.String() + "}"
	}
	checkPinnedSavedDebugRecords(t, classes, native, len(objects)+2)
}

// Replay the original U0001 Contract probe, including the APIs that fail
// during parent setup, against every ordered debug record in the archive.
func TestSavedContractPricebookLookupNative(t *testing.T) {
	const fixture = "testdata/conformance/historical_lookup_debug/"
	classes := map[string]string{
		"OracleNullOrder": strings.ReplaceAll(readTestFile(t, fixture+"LookupVersionXX.cls.in"), "LookupVersionXX", "OracleNullOrder"),
		"OracleNullOrder05": `@IsTest(SeeAllData=false) private class OracleNullOrder05 {
			@IsTest static void Contract_Pricebook2Id() {
				OracleNullOrder.probe('Contract', 'Pricebook2Id');
			}
		}`,
	}
	checkPinnedSavedDebugRecords(t, classes, pinnedSavedDebugRows(t, fixture+"contract-pricebook-lookup.tsv"), 1)
}

func checkPinnedSavedDebugRecords(t *testing.T, classes map[string]string, native map[string]map[string][]string, methodCount int) {
	t.Helper()
	// Use the same API-68 org metadata for every saved class version. The
	// earlier Developer org's unconfigured shape has its own conformance test.
	describe, err := os.ReadFile("testdata/conformance/saved_field_names/org-describe.json")
	if err != nil {
		t.Fatal(err)
	}
	var org orgdescribe.Catalog
	if err := json.Unmarshal(describe, &org); err != nil {
		t.Fatal(err)
	}
	snapshot, err := json.Marshal(org.ToSchema())
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			if len(native[api]) != methodCount {
				t.Fatalf("got %d native method results, want %d", len(native[api]), methodCount)
			}
			root := savedDebugRecordProject(t, api, classes)
			writeFile(t, filepath.Join(root, "snapshot.json"), string(snapshot))
			writeFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256(snapshot)))
			assertSavedDebugRecords(t, root, native[api])
		})
	}
}

func savedFieldDebugRows(t *testing.T) map[string]map[string][]string {
	t.Helper()
	return pinnedSavedDebugRows(t, "testdata/conformance/saved_field_names/debug.tsv")
}

func pinnedSavedDebugRows(t *testing.T, path string) map[string]map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if lines[0] != "api\tentry\toutcome\tdebug_json" {
		t.Fatalf("unexpected debug record header %q", lines[0])
	}
	records := map[string]map[string][]string{}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 4 {
			t.Fatalf("expected four columns at row %d", i+2)
		}
		api, entry := row[0], row[1]
		if row[2] != "Pass" {
			t.Fatalf("unexpected native outcome for API %s %s: %s", api, entry, row[2])
		}
		var debug []string
		if err := json.Unmarshal([]byte(row[3]), &debug); err != nil || debug == nil {
			t.Fatalf("invalid debug list at row %d", i+2)
		}
		if records[api] == nil {
			records[api] = map[string][]string{}
		}
		if _, exists := records[api][entry]; exists {
			t.Fatalf("duplicate native row for API %s %s", api, entry)
		}
		records[api][entry] = debug
	}
	return records
}

func savedDebugRecordProject(t *testing.T, api string, classes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for name, source := range classes {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	return root
}

func assertSavedDebugRecords(t *testing.T, root string, expected map[string][]string) {
	t.Helper()
	observed := map[string][]string{}
	run := Run(loadTestIndex(t, root), Options{
		NoDiskCache: true, Parallelism: 1,
		debugSink: func(class, method string, lines []string) {
			entry := class + "." + method
			if _, exists := observed[entry]; exists {
				t.Errorf("duplicate saved method log for %s", entry)
			}
			observed[entry] = lines
		},
	})
	seen := map[string]bool{}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			entry := result.ClassName + "." + result.MethodName
			want, ok := expected[entry]
			if !ok || seen[entry] {
				t.Errorf("unexpected or repeated saved result for %s", entry)
				continue
			}
			seen[entry] = true
			if result.Status != testreport.StatusPass || result.Problem != nil {
				t.Errorf("%s: %s %+v", entry, result.Status, result.Problem)
				continue
			}
			got, ok := observed[entry]
			if !ok {
				t.Errorf("missing method log for %s", entry)
				continue
			}
			if !slices.Equal(got, want) {
				first := 0
				for first < min(len(got), len(want)) && got[first] == want[first] {
					first++
				}
				t.Errorf("%s: got %d debug records, want %d; first difference at record %d; only in Glade %q, only native %q", entry, len(got), len(want), first+1, debugWordsMissing(got, want), debugWordsMissing(want, got))
			}
		}
	}
	for entry := range expected {
		if !seen[entry] {
			t.Errorf("missing saved result for %s", entry)
		}
	}
}

var debugWord = regexp.MustCompile(`\w+`)

// debugWordsMissing lists the words of the left records absent from the right ones.
func debugWordsMissing(left, right []string) []string {
	known := map[string]bool{}
	for _, word := range debugWord.FindAllString(strings.Join(right, " "), -1) {
		known[word] = true
	}
	missing := []string{}
	for _, word := range debugWord.FindAllString(strings.Join(left, " "), -1) {
		if !known[word] {
			missing = append(missing, word)
		}
	}
	return missing
}
