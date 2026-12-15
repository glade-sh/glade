package testutil

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func ApexCaptureAPIs() []string {
	var apis []string
	for v := 50; v <= 68; v++ {
		apis = append(apis, strconv.Itoa(v)+".0")
	}
	return apis
}

func BodyCaptureAPIs(dir string) []string {
	switch filepath.Base(dir) {
	case "conditional_reachability", "query_keyword_comments", "query_keyword_locals":
		return ApexCaptureAPIs()
	default:
		return []string{"62.0", "67.0"}
	}
}

// RequireBodyCaptureRows requires one observation for each API, route and case.
func RequireBodyCaptureRows(t *testing.T, rows [][]string, apis, cases []string) {
	t.Helper()
	want := make(map[[3]string]bool)
	for _, api := range apis {
		for _, c := range cases {
			for _, route := range []string{"anonymous", "named", "istest"} {
				want[[3]string{api, route, c}] = true
			}
		}
	}
	if len(rows) != len(want)+1 || len(want) != len(apis)*3*len(cases) {
		t.Fatalf("native matrix contains %d data rows, want %d", len(rows)-1, len(apis)*3*len(cases))
	}
	for i, row := range rows[1:] {
		if len(row) != 5 || !want[[3]string{row[0], row[1], row[2]}] {
			t.Fatalf("unknown or duplicate native row at line %d: %v", i+2, row)
		}
		delete(want, [3]string{row[0], row[1], row[2]})
	}
}

func ReadCaptureTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid capture %s: %v", path, err)
	}
	return rows
}

// NeighborProbeProject builds the API 50–61 G6-23 projects from the saved
// API 62 fixture. Those captures vary only the API and class name.
func NeighborProbeProject(t *testing.T, table, id, api string) string {
	t.Helper()
	version := "v" + strings.TrimSuffix(api, ".0")
	dir := filepath.Dir(table)
	if id != "G6-23" || api < "50.0" || api >= "62.0" {
		return filepath.Join(dir, version)
	}
	root := t.TempDir()
	replace := strings.NewReplacer("G6Map23V62", "G6Map23V"+version[1:], "g6-23/v62", "g6-23/"+version, "62.0", api)
	const class = "force-app/main/default/classes/G6Map23V62.cls"
	for _, file := range []string{"sfdx-project.json", class, class + "-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(dir, "v62", file))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, replace.Replace(file))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(replace.Replace(string(body))), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func RequireAssignmentCaptureRows(t *testing.T, fixture string, rows [][]string) {
	t.Helper()
	table := ReadCaptureTSV(t, filepath.Join(fixture, "cases.tsv"))
	if len(table) != 7 || strings.Join(table[0], ",") != "case,accepted" {
		t.Fatal("incomplete assignment case table")
	}
	var cases []string
	for _, row := range table[1:] {
		cases = append(cases, row[0])
	}
	RequireBodyCaptureRows(t, rows, ApexCaptureAPIs(), cases)
}

var visibilityClass = regexp.MustCompile(`(Vis(?:Caller|Owner)[0-9]{2})62\b`)

// VisibilitySources uses the stored source at the two original versions.
// Other captures changed only the version suffix of these Apex class names.
func VisibilitySources(t *testing.T, fixture, name, api string) (map[string]string, string) {
	t.Helper()
	sourceAPI := api
	if api != "62.0" && api != "67.0" {
		sourceAPI = "62.0"
	}
	dir := filepath.Join(fixture, "cases", name, sourceAPI)
	paths, err := filepath.Glob(filepath.Join(dir, "*.cls"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("missing visibility sources: %v", err)
	}
	version := func(s string) string {
		if api == sourceAPI {
			return s
		}
		return visibilityClass.ReplaceAllString(s, "${1}"+strings.TrimSuffix(api, ".0"))
	}
	read := func(path string) string {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return version(string(body))
	}
	classes := make(map[string]string)
	for _, path := range paths {
		classes[version(filepath.Base(path))] = read(path)
	}
	return classes, read(filepath.Join(dir, "anonymous.apex"))
}

// Each accepted metadata deployment is invoked with anonymous Apex.
// A rejected deployment has exactly its compile observation.
func RequireVisibilityCaptureRows(t *testing.T, fixture string, rows [][]string, apis []string) {
	t.Helper()
	if strings.Join(rows[0], ",") != "case,api,route,outcome" {
		t.Fatal("invalid visibility header")
	}
	sources := ReadCaptureTSV(t, filepath.Join(fixture, "cases.tsv"))
	cases := map[string]bool{}
	for _, r := range sources[1:] {
		cases[r[0]] = true
	}
	if len(cases) != 12 {
		t.Fatal("incomplete visibility source cases")
	}
	deploys := map[[2]string]string{}
	anonymous := map[[2]string]string{}
	for _, row := range rows[1:] {
		key := [2]string{row[0], row[1]}
		if len(row) != 4 || !cases[row[0]] || row[3] == "" || strings.Contains(row[3], "CAPTURE_ERROR") {
			t.Fatalf("invalid native row: %v", row)
		}
		target := deploys
		switch row[2] {
		case "anonymous":
			target = anonymous
		case "metadata-deploy":
		default:
			t.Fatalf("unknown native route: %v", row)
		}
		if _, ok := target[key]; ok {
			t.Fatalf("duplicate native row: %v", row)
		}
		target[key] = row[3]
	}
	for _, api := range apis {
		runs := 0
		for c := range cases {
			key := [2]string{c, api}
			status, ok := deploys[key]
			_, ran := anonymous[key]
			if !ok || ran != (status == "accepted") {
				t.Fatalf("incomplete native observations at %v", key)
			}
			if ran {
				runs++
			}
			delete(deploys, key)
			delete(anonymous, key)
		}
		if (api == "62.0" || api == "67.0") && runs != 3 {
			t.Fatalf("original visibility API %s has %d executions, want 3", api, runs)
		}
	}
	if len(deploys) != 0 || len(anonymous) != 0 {
		t.Fatal("unexpected native API versions")
	}
}
