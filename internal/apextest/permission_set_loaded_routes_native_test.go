package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const (
	permissionSetLoadedRoutesFixture = "testdata/conformance/permission_set_loaded_routes"
	permissionSetRouteEdgesFixture   = "testdata/conformance/permission_set_loaded_route_edges"
	permissionSetRouteOtherAdmin     = "testdata/conformance/permission_set_loaded_route_other_admin"
	permissionSetNonASCIIFixture     = "testdata/conformance/permission_set_api_name_non_ascii"
)

type permissionSetNativeRow struct {
	line    int
	id, api string
	success string
	outcome string
}

func readPermissionSetNativeRows(t *testing.T, fixture string) []permissionSetNativeRow {
	t.Helper()
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	out := make([]permissionSetNativeRow, 0, len(rows)-1)
	for i, row := range rows[1:] {
		if row[2] == "istest" && row[3] == "unknown" && row[5] == "no test results: fetch failed" {
			// The capture could not fetch this run's results: no native value.
			t.Logf("org.tsv:%d %s %s has no native result", i+2, row[0], row[1])
			continue
		}
		if row[2] != "istest" || row[3] != "true" {
			t.Fatalf("org.tsv:%d unexpected row %q", i+2, row[:4])
		}
		out = append(out, permissionSetNativeRow{line: i + 2, id: row[0], api: row[1], success: row[4], outcome: row[5]})
	}
	return out
}

// runPermissionSetCapturedProject deploys a captured force-app at api, the
// way the capture's phase mode did, runs the selected classes and returns
// each case's status and debug lines.
func runPermissionSetCapturedProject(t *testing.T, fixture, api string, classes []string) (map[string]testreport.Status, map[string][]string) {
	t.Helper()
	source := filepath.Join(fixture, "force-app/main/default")
	files := make(map[string]string)
	for _, dir := range []string{"classes", "triggers"} {
		entries, err := os.ReadDir(filepath.Join(source, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), "-meta.xml") {
				continue
			}
			body, err := os.ReadFile(filepath.Join(source, dir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			files[dir+"/"+entry.Name()] = string(body)
		}
	}
	return runPermissionSetProject(t, api, files, nil, classes)
}

// runPermissionSetProject writes classes/<Name>.cls and triggers/<Name>.trigger
// sources at api, or at apis[path] when given, and runs the selected classes.
func runPermissionSetProject(t *testing.T, api string, files, apis map[string]string, classes []string) (map[string]testreport.Status, map[string][]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for name, body := range files {
		meta := "ApexClass"
		if strings.HasSuffix(name, ".trigger") {
			meta = "ApexTrigger"
		}
		version := api
		if v, ok := apis[name]; ok {
			version = v
		}
		path := filepath.Join(root, "force-app/main/default", name)
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", "<"+meta+"><apiVersion>"+version+"</apiVersion><status>Active</status></"+meta+">")
	}
	debug := make(map[string][]string)
	run := Run(loadTestIndex(t, root), Options{
		SelectedClasses: classes, NoDiskCache: true, Parallelism: 1,
		debugSink: func(class, method string, lines []string) {
			debug[class+"."+method] = append(debug[class+"."+method], lines...)
		},
	})
	status := make(map[string]testreport.Status)
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			status[c.ClassName+"."+c.MethodName] = c.Status
			if c.Problem != nil {
				debug[c.ClassName+"."+c.MethodName] = append(debug[c.ClassName+"."+c.MethodName], "PROBLEM "+c.Problem.Message)
			}
		}
	}
	return status, debug
}

var (
	permissionSetNativeMethod   = regexp.MustCompile(`(?:^|; )(\w+)=(Pass|Fail)`)
	permissionSetNativeActual   = regexp.MustCompile(`^ System\.AssertException: Assertion Failed: (\w+): Expected: .*, Actual: (.*)$`)
	permissionSetExpectedEntry  = regexp.MustCompile(`'(\w+)' => '((?:[^'\\]|\\.)*)'`)
	permissionSetRequiredDetail = regexp.MustCompile(`REQUIRED_FIELD_MISSING:Name:[^;|]*`)
	permissionSetRevokedValue   = regexp.MustCompile(`psa\.IsRevoked=[^,]*`)
)

// permissionSetNativeValues returns the value each probe method observed
// natively. A Passed method observed the value its class asserts. A failed
// assertion reports the native value as Actual. Other failures map to "".
func permissionSetNativeValues(t *testing.T, row permissionSetNativeRow, classSource string) map[string]string {
	t.Helper()
	expected := make(map[string]string)
	for _, m := range permissionSetExpectedEntry.FindAllStringSubmatch(classSource, -1) {
		expected[m[1]] = strings.ReplaceAll(m[2], `\'`, `'`)
	}
	bounds := permissionSetNativeMethod.FindAllStringSubmatchIndex(row.outcome, -1)
	out := make(map[string]string, len(bounds))
	for i, b := range bounds {
		name := row.outcome[b[2]:b[3]]
		if row.outcome[b[4]:b[5]] == "Pass" {
			value, ok := expected[name]
			if !ok {
				t.Fatalf("org.tsv:%d %s has no expected value in its class", row.line, name)
			}
			out[name] = value
			continue
		}
		end := len(row.outcome)
		if i+1 < len(bounds) {
			end = bounds[i+1][0]
		}
		if m := permissionSetNativeActual.FindStringSubmatch(row.outcome[b[5]:end]); m != nil && m[1] == name {
			out[name] = m[2]
			continue
		}
		out[name] = ""
	}
	return out
}

func permissionSetObservation(lines []string, method string) (string, bool) {
	prefix := "OBS|" + method + "|"
	for _, line := range lines {
		line = strings.ReplaceAll(line, "&#124;", "|")
		if i := strings.Index(line, prefix); i >= 0 {
			return line[i+len(prefix):], true
		}
	}
	return "", false
}

// permissionSetLoadedRoutesUnmodeled masks the native cells this branch does
// not model. Each keeps its merge-base result.
func permissionSetLoadedRoutesUnmodeled(id, api, method, value string) (string, bool) {
	switch {
	case id == "PswLoadedInsert" && method == "loadedTouched":
		// Native put('Status', ...) on a loaded group throws SObjectException
		// "Field Status is not editable" before any insert.
		return "", false
	case id == "PswName" && (method == "nameValues" || method == "nameUpdateNull"):
		// Native "Required fields are missing: [Name]" message; Glade keeps
		// its generic "API Name is required". The status code and field match.
		return permissionSetRequiredDetail.ReplaceAllString(value, "REQUIRED_FIELD_MISSING:Name:"), true
	case strings.Contains(value, "psa.IsRevoked=-"):
		// The assignment's IsRevoked is absent natively at 54.0-56.0; Glade
		// keeps its earlier loaded value. The other four fields are compared.
		return permissionSetRevokedValue.ReplaceAllString(value, "psa.IsRevoked=?"), true
	}
	return value, true
}

// NATIVE psa-name permission_set_loaded_routes/org.tsv:2-4 istest 50.0,62.0,68.0
// NATIVE psa-access-mode permission_set_loaded_routes/org.tsv:5-6 istest 62.0,68.0
// NATIVE psa-loaded permission_set_loaded_routes/org.tsv:7-9 istest 55.0,61.0,64.0
// NATIVE psa-loaded-runas permission_set_loaded_routes/org.tsv:10-11 istest 67.0,68.0
// NATIVE psa-loaded-trigger permission_set_loaded_routes/org.tsv:12-13 istest 62.0,68.0
// Each captured probe class runs at its captured API with the capture's
// trigger deployed, and every method's observation must equal the native one.
func TestPermissionSetLoadedRoutesNative(t *testing.T) {
	comparePermissionSetNativeFixture(t, permissionSetLoadedRoutesFixture, 12, 20)
}

// NATIVE psa-loaded permission_set_loaded_route_edges/org.tsv:3-6 istest 54.0,56.0,58.0,60.0
// NATIVE psa-loaded-runas-edges permission_set_loaded_route_edges/org.tsv:7,9 istest 66.0,68.0
// NATIVE psa-loaded-trigger-edges permission_set_loaded_route_edges/org.tsv:7-9 istest 66.0,67.0,68.0
// org.tsv:2 (51.0) has no fetched result and is not compared.
func TestPermissionSetLoadedRouteEdgesNative(t *testing.T) {
	comparePermissionSetNativeFixture(t, permissionSetRouteEdgesFixture, 7, 9)
}

// NATIVE psa-loaded-runas-other-admin permission_set_loaded_route_other_admin/org.tsv:2 istest 67.0
// A System.runAs of another System Administrator rejects the loaded group on
// Status and the loaded assignment on IsRevoked and IsActive at 67.0, as at
// 68.0. The probe asserted the Glade value and passed natively.
func TestPermissionSetLoadedRouteOtherAdminNative(t *testing.T) {
	comparePermissionSetNativeFixture(t, permissionSetRouteOtherAdmin, 1, 1)
}

func comparePermissionSetNativeFixture(t *testing.T, fixture string, wantRows, minCompared int) {
	t.Helper()
	rows := readPermissionSetNativeRows(t, fixture)
	classes := map[string]string{}
	byAPI := map[string][]permissionSetNativeRow{}
	for _, row := range rows {
		byAPI[row.api] = append(byAPI[row.api], row)
		class := row.id + "Test"
		if _, ok := classes[class]; !ok {
			body, err := os.ReadFile(filepath.Join(fixture, "force-app/main/default/classes", class+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			classes[class] = string(body)
		}
	}
	if len(rows) != wantRows {
		t.Fatalf("expected %d native rows, got %d", wantRows, len(rows))
	}
	apis := make([]string, 0, len(byAPI))
	for api := range byAPI {
		apis = append(apis, api)
	}
	slices.Sort(apis)
	compared := 0
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			selected := make([]string, 0, len(byAPI[api]))
			for _, row := range byAPI[api] {
				selected = append(selected, row.id+"Test")
			}
			status, debug := runPermissionSetCapturedProject(t, fixture, api, selected)
			for _, row := range byAPI[api] {
				class := row.id + "Test"
				for method, native := range permissionSetNativeValues(t, row, classes[class]) {
					want, modeled := permissionSetLoadedRoutesUnmodeled(row.id, api, method, native)
					if !modeled {
						continue
					}
					if status[class+"."+method] == "" {
						t.Errorf("org.tsv:%d %s.%s did not run", row.line, class, method)
						continue
					}
					got, ok := permissionSetObservation(debug[class+"."+method], method)
					if !ok {
						t.Errorf("org.tsv:%d %s.%s has no observation (status %s)", row.line, class, method, status[class+"."+method])
						continue
					}
					if strings.Contains(want, "psa.IsRevoked=?") {
						got = permissionSetRevokedValue.ReplaceAllString(got, "psa.IsRevoked=?")
					} else {
						got, _ = permissionSetLoadedRoutesUnmodeled(row.id, api, method, got)
					}
					compared++
					if got != want {
						t.Errorf("org.tsv:%d %s.%s:\n got    %q\n native %q", row.line, class, method, got, want)
					}
				}
			}
		})
	}
	if !t.Failed() && compared < minCompared {
		t.Fatalf("compared only %d native cells", compared)
	}
}

// NATIVE psa-name-non-ascii permission_set_api_name_non_ascii/org.tsv:2-4 istest 50.0,62.0,68.0
// Every non-ASCII Name, on insert and on update, fails with
// FIELD_INTEGRITY_EXCEPTION on Name. Both probe methods passed natively.
func TestPermissionSetAPINameNonASCIINative(t *testing.T) {
	rows := readPermissionSetNativeRows(t, permissionSetNonASCIIFixture)
	if len(rows) != 3 {
		t.Fatalf("expected 3 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		if row.success != "Passed" || row.outcome != "nonAsciiInsert=Pass; nonAsciiUpdate=Pass" {
			t.Fatalf("org.tsv:%d unexpected native row %q %q", row.line, row.success, row.outcome)
		}
		t.Run(row.api, func(t *testing.T) {
			status, debug := runPermissionSetCapturedProject(t, permissionSetNonASCIIFixture, row.api, []string{"PswNonAsciiTest"})
			for _, method := range []string{"nonAsciiInsert", "nonAsciiUpdate"} {
				if got := status["PswNonAsciiTest."+method]; got != testreport.StatusPass {
					t.Errorf("org.tsv:%d %s status %s, debug %q", row.line, method, got, debug["PswNonAsciiTest."+method])
				}
			}
		})
	}
}
