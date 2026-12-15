package apextest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Fixtures whose API 67.0 rows (and, where recorded, API 62.0 rows) were
// observed natively with and without the fixture's permission set assigned.
// Each assignment record names the set to replay per API, or none.
var fixtureAssignmentRecords = []string{
	"testdata/conformance/flow_followups",
	"testdata/conformance/flow_profile_context",
	sobjectJSONNativeFixture,
	"testdata/conformance/sobject_json2",
	"testdata/conformance/sobject_json2_namespace",
	"../../testdata/conformance/custom_address_fields",
	"../../testdata/conformance/lookup_filter_relationship_paths",
}

type fixtureAssignmentRecord struct {
	entries map[string]string
}

func fixtureAssignmentRecordName(fixture string) string {
	if fixture == customAddressFixture || filepath.Base(fixture) == "sobject_json2" {
		return "RUN-FACTS.txt"
	}
	return "ASSIGNMENT-RUN.txt"
}

// fixtureTreeSHA256 digests the fixture files as they were during the assignment
// capture, excluding the assignment record. A nil entry in capturedFiles marks
// a file added by a later capture.
func fixtureTreeSHA256(t *testing.T, fixture string, capturedFiles map[string][]byte) string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(fixture, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(fixture, path)
		if err != nil || filepath.ToSlash(rel) == fixtureAssignmentRecordName(fixture) {
			return err
		}
		rel = filepath.ToSlash(rel)
		body, recorded := capturedFiles[rel]
		if recorded && body == nil {
			return nil
		}
		if !recorded {
			body, err = os.ReadFile(path)
			if err != nil {
				return err
			}
		}
		lines = append(lines, fmt.Sprintf("%s\t%x\n", rel, sha256.Sum256(body)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(lines, ""))))
}

// readFixtureAssignmentRecord loads and binds a native assignment record to the
// exact fixture tree and its retained rows.
func readFixtureAssignmentRecord(t *testing.T, fixture string) fixtureAssignmentRecord {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixture, fixtureAssignmentRecordName(fixture)))
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			if _, duplicate := entries[key]; duplicate {
				t.Fatalf("%s: duplicate native assignment record key %s", fixture, key)
			}
			entries[key] = value
		}
	}
	if entries["record_kind"] != "fresh_owned_capture" || entries["native_complete"] != "true" {
		t.Fatalf("%s: incomplete native assignment record", fixture)
	}
	rows, err := os.ReadFile(filepath.Join(fixture, entries["org_tsv"]))
	if err != nil || entries["org_tsv"] == "" {
		t.Fatalf("%s: native rows: %v", fixture, err)
	}
	capturedFiles, rows := fixtureAssignmentRecaptures(t, fixture, entries, rows)
	if fixture == sobjectJSONNativeFixture {
		// The assignment record covers the original API 62 and 67 rows.
		// The follow-up matrix is checked by TestSObjectJSONNativeConformance.
		apis := strings.Split(entries["source_apis"], ",")
		var original bytes.Buffer
		for line := range bytes.Lines(rows) {
			api, _, _ := strings.Cut(string(line), "\t")
			if api == "api" || slices.Contains(apis, api) {
				original.Write(line)
			}
		}
		rows = original.Bytes()
		if capturedFiles == nil {
			capturedFiles = map[string][]byte{}
		}
		capturedFiles[entries["org_tsv"]] = rows
		capturedFiles["RUN-FACTS.txt"] = nil
	}
	if got := fixtureTreeSHA256(t, fixture, capturedFiles); entries["fixture_sha256"] != got {
		t.Fatalf("%s: fixture changed since the native assignment capture", fixture)
	}
	if fmt.Sprintf("%x", sha256.Sum256(rows)) != entries["org_tsv_sha256"] {
		t.Fatalf("%s: assignment observations are not bound to the retained rows", fixture)
	}
	return fixtureAssignmentRecord{entries: entries}
}

// An append-only recapture can extend an existing assignment fixture. The
// original assignment record still authenticates the original row and facts
// bytes. The run facts authenticate the expanded observation table.
func fixtureAssignmentRecaptures(t *testing.T, fixture string, entries map[string]string, rows []byte) (map[string][]byte, []byte) {
	t.Helper()
	facts, err := os.ReadFile(filepath.Join(fixture, "RUN-FACTS.txt"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, rows
		}
		t.Fatal(err)
	}
	archive, extension, ok := strings.Cut(string(facts), "\nsource_apis_added=")
	if !ok {
		return nil, rows
	}
	extra := map[string]string{}
	for _, line := range strings.Split("source_apis_added="+extension, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if _, exists := extra[key]; exists {
			t.Fatalf("%s: duplicate recapture fact %s", fixture, key)
		}
		extra[key] = value
	}
	if extra["recapture_org_tsv_sha256"] != fmt.Sprintf("%x", sha256.Sum256(rows)) {
		t.Fatalf("%s: expanded native rows changed since capture", fixture)
	}

	added := map[string]bool{}
	for _, api := range strings.Split(extra["source_apis_added"], ",") {
		if api == "" || added[api] || strings.Contains(","+entries["source_apis"]+",", ","+api+",") {
			t.Fatalf("%s: invalid added source API %q", fixture, api)
		}
		added[api] = true
		for _, prefix := range []string{"deployment_success:", "unassigned_result:", "replay_assignment:", "permission_assignment_success:", "assigned_result:"} {
			key := prefix + api
			if value := extra[key]; value != "" {
				entries[key] = value
			}
		}
	}
	entries["source_apis_added"] = extra["source_apis_added"]

	historicalSize := 0
	recaptureStarted := false
	for _, row := range strings.SplitAfter(string(rows), "\n") {
		if row == "" {
			continue
		}
		api, _, _ := strings.Cut(row, "\t")
		if added[api] {
			recaptureStarted = true
		} else if recaptureStarted {
			t.Fatalf("%s: original observation follows appended rows", fixture)
		} else {
			historicalSize += len(row)
		}
	}
	historical := rows[:historicalSize]
	return map[string][]byte{
		"RUN-FACTS.txt":    []byte(archive + "\n"),
		entries["org_tsv"]: historical,
	}, historical
}

// recordedFixtureAssignment returns the permission set the native capture
// needed at api, with its retained metadata, or "" when the capture reproduced
// the rows unassigned. A permission set merely present in the fixture grants
// nothing; only a recorded, digest-checked assignment is replayed.
func recordedFixtureAssignment(t *testing.T, fixture, api string) (string, []byte) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(fixture, fixtureAssignmentRecordName(fixture))); os.IsNotExist(err) {
		return "", nil
	}
	record := readFixtureAssignmentRecord(t, fixture)
	access, ok := record.entries["replay_assignment:"+api]
	if !ok || record.entries["unassigned_result:"+api] == "" {
		t.Fatalf("%s: no native unassigned observation at %s", fixture, api)
	}
	if access == "none" {
		return "", nil
	}
	if record.entries["assigned_result:"+api] == "" || record.entries["permission_assignment_success:"+api] != "true" {
		t.Fatalf("%s: no native assigned observation at %s", fixture, api)
	}
	metadata, err := os.ReadFile(filepath.Join(fixture, record.entries["permission_file"]))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(metadata)) != record.entries["permission_sha256"] {
		t.Fatalf("%s: native permission metadata changed", fixture)
	}
	if filepath.Base(record.entries["permission_file"]) != access+".permissionset-meta.xml" {
		t.Fatalf("%s: recorded assignment %s does not name the retained permission set", fixture, access)
	}
	return access, metadata
}

// writeRecordedFixtureAssignment configures a copied project with the recorded
// assignment for api. It returns the replayed set, or "" when none is recorded.
func writeRecordedFixtureAssignment(t *testing.T, fixture, api, projectRoot, permissionDir string) string {
	t.Helper()
	access, metadata := recordedFixtureAssignment(t, fixture, api)
	if access == "" {
		return ""
	}
	writeFile(t, filepath.Join(projectRoot, permissionDir, access+".permissionset-meta.xml"), string(metadata))
	writeFile(t, filepath.Join(projectRoot, "glade.yml"), "test:\n  permissionSets: ["+access+"]\n")
	return access
}

// Each record carries with/without observations at both captured APIs and
// replays a set only where the unassigned rows failed natively.
func TestFixtureAssignmentRecords(t *testing.T) {
	for _, fixture := range fixtureAssignmentRecords {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			record := readFixtureAssignmentRecord(t, fixture)
			apis := []string{"62.0", "67.0"}
			switch filepath.Base(fixture) {
			case "custom_address_fields":
				apis = conformanceAPIs50Through68()
			case "lookup_filter_relationship_paths":
				apis = lookupFilterPathAPIs()
			}
			if record.entries["source_apis"] != strings.Join(apis, ",") {
				t.Fatalf("captured APIs = %q", record.entries["source_apis"])
			}
			for _, api := range apis {
				if record.entries["deployment_success:"+api] != "true" || record.entries["unassigned_result:"+api] == "" {
					t.Fatalf("missing native unassigned observation at %s", api)
				}
				access := record.entries["replay_assignment:"+api]
				if access == "" {
					t.Fatalf("no replay decision at %s", api)
				}
				if access != "none" {
					if name, _ := recordedFixtureAssignment(t, fixture, api); name != access {
						t.Fatalf("replay at %s = %q, record names %q", api, name, access)
					}
				}
			}
			if record.entries["replay_assignment:67.0"] == "none" || record.entries["assigned_result:67.0"] == "" {
				t.Fatal("API 67.0 assignment is not backed by an assigned observation")
			}
		})
	}
}
