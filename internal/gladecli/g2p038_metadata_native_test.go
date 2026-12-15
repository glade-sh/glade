package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

type gate38Failure struct {
	Component string
	Message   string
	Line      int
	Column    int
}

func TestGate38MetadataNative(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	for _, family := range []string{"g2p_rollup_setup", "g2p_flow_namespace", "g2p_auth_flow_fields"} {
		dir := filepath.Join("..", "apextest", "testdata", "conformance", family)
		file, err := os.Open(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		wantRows := map[string]int{"g2p_rollup_setup": 60, "g2p_flow_namespace": 65, "g2p_auth_flow_fields": 38}
		if len(rows) != wantRows[family]+1 {
			t.Fatalf("%s has %d native rows, want %d", family, len(rows)-1, wantRows[family])
		}
		for i, row := range rows[1:] {
			api, route, which, outcome := row[0], row[1], row[2], row[3]
			t.Run(fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", which, dir, i+2, route, api), func(t *testing.T) {
				// Repeated validations of identical roll-up source can return the
				// summary list in either order. Accept only complete failure sets
				// actually observed at this API, route, and exact source case.
				var observed [][]gate38Failure
				for _, capture := range rows[1:] {
					if capture[0] != api || capture[1] != route || capture[2] != which || capture[3] != outcome {
						continue
					}
					var want []gate38Failure
					if err := json.Unmarshal([]byte(capture[4]), &want); err != nil {
						t.Fatal(err)
					}
					observed = append(observed, want)
				}
				formats := []string{"source"}
				if family == "g2p_rollup_setup" {
					formats = append(formats, "mdapi")
				}
				for _, format := range formats {
					t.Run(format, func(t *testing.T) {
						got := gate38Check(t, dir, which, api, outcome, format)
						if !slices.ContainsFunc(observed, func(want []gate38Failure) bool {
							return slices.Equal(want, got)
						}) {
							t.Errorf("native failures %+v, Glade %+v", observed, got)
						}
					})
				}
			})
		}
	}
}

// The API 62 preinstalled-setting control in g2p_rollup_setup/RUN-FACTS.txt
// produces only the summary error. A source-backed dependency gives the
// installed setting source positions in Glade's merged schema.
func TestRollupWithSourceBackedSettingDependency(t *testing.T) {
	const source = "force-app/main/default"
	const api = "62.0"
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_rollup_setup")
	root := t.TempDir()
	dependency := filepath.Join(root, "dependency")
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"fixturepkg:dependency\"]\n")
	writeTestFile(t, filepath.Join(dependency, "sfdx-project.json"), `{"namespace":"fixturepkg","packageDirectories":[{"path":"force-app","default":true}]}`)
	gate38Project(t, root, dir, "rollup-one", api, "source")
	if err := os.MkdirAll(filepath.Join(dependency, source, "objects"), 0755); err != nil {
		t.Fatal(err)
	}
	const setting = "objects/GfPrefs__c"
	if err := os.Rename(filepath.Join(root, source, setting), filepath.Join(dependency, source, setting)); err != nil {
		t.Fatal(err)
	}
	formula := filepath.Join(root, source, "objects/GfChild__c/fields/Amount__c.field-meta.xml")
	body, err := os.ReadFile(formula)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, formula, strings.ReplaceAll(string(body), "$Setup.GfPrefs__c.Flag__c", "$Setup.fixturepkg__GfPrefs__c.fixturepkg__Flag__c"))

	var out, stderr bytes.Buffer
	exit := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v\n%s\n%s", err, &out, &stderr)
	}
	var failures []gate38Failure
	for _, d := range report.Diagnostics {
		if d.Severity == diagnostic.Error {
			failures = append(failures, gate38RollupFailure(t, root, dir, "rollup-one", d))
		}
	}
	want := []gate38Failure{{Component: "GfParent__c.Total__c", Message: "The summarized field in not deterministic.", Line: 11, Column: 13}}
	if exit != 1 || !slices.Equal(failures, want) {
		t.Errorf("check exit %d, got %+v, want %+v", exit, failures, want)
	}
}

// At and below the project floor, the Flow uses the API 50 deployment schema (g2p_flow_namespace/org.tsv:3).
func TestFlowActionManifestVersionSpellings(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_flow_namespace")
	want := []gate38Failure{{Component: "GfActionFlow", Message: "Property 'flowTransactionModel' not valid in version 50.0", Line: 3, Column: 18}}
	for _, api := range []string{"43.0", "50.0", "v50.0", "050.0"} {
		t.Run(api, func(t *testing.T) {
			if got := gate38Check(t, dir, "flow-control", api, "rejected", "source"); !slices.Equal(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func gate38Check(t *testing.T, dir, which, api, outcome, format string) []gate38Failure {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	gate38Project(t, root, dir, which, api, format)
	var out, stdErr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stdErr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check: %v: %s", err, &stdErr)
	}
	if (code == 0) != (outcome == "accepted") {
		t.Errorf("check exit %d, native %s: %+v", code, outcome, report.Diagnostics)
	}
	var got []gate38Failure
	for _, d := range report.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if strings.HasPrefix(which, "rollup-") {
			got = append(got, gate38RollupFailure(t, root, dir, which, d))
			continue
		}
		path := filepath.ToSlash(d.File)
		name := filepath.Base(path)
		switch {
		case strings.HasSuffix(name, ".flow-meta.xml"):
			name = strings.TrimSuffix(name, ".flow-meta.xml")
		case strings.HasSuffix(name, ".cls"):
			name = strings.TrimSuffix(name, ".cls")
		}
		f := gate38Failure{Component: name, Message: d.Message}
		if d.Range != nil {
			f.Line, f.Column = d.Range.Start.Line, d.Range.Start.Column
		}
		got = append(got, f)
	}
	slices.SortFunc(got, func(a, b gate38Failure) int { return strings.Compare(a.Component, b.Component) })
	return got
}

// gate38RollupFailure translates a split field's verified local source position
// to its position in the corresponding SDR-assembled deployment document.
func gate38RollupFailure(t *testing.T, root, dir, which string, d diagnostic.Diagnostic) gate38Failure {
	t.Helper()
	if d.Range == nil {
		t.Fatalf("missing field position for %s", d.File)
	}
	path := d.File
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	at := d.Range.Start
	if at != d.Range.End || at.Offset < 0 || at.Offset > len(body) || at != gate38Position(body, at.Offset) {
		t.Fatalf("invalid field position %+v in %s", d.Range, path)
	}
	result := gate38Failure{Message: d.Message, Line: at.Line, Column: at.Column}
	switch {
	case strings.HasSuffix(path, ".object"):
		// Every SDR-generated <fields> starts with its <fullName>. Read the
		// field at the reported offset so siblings remain distinguishable.
		var field struct {
			XMLName xml.Name `xml:"fullName"`
			Name    string   `xml:",chardata"`
		}
		if err := xml.NewDecoder(bytes.NewReader(body[at.Offset:])).Decode(&field); err != nil {
			t.Fatalf("field at %+v in %s: %v", at, path, err)
		}
		result.Component = strings.TrimSuffix(filepath.Base(path), ".object") + "." + field.Name
	case strings.HasSuffix(path, ".field-meta.xml"):
		object := filepath.Base(filepath.Dir(filepath.Dir(path)))
		field := strings.TrimSuffix(filepath.Base(path), ".field-meta.xml")
		result.Component = object + "." + field
		start := bytes.Index(body, []byte("<CustomField"))
		if start < 0 {
			t.Fatalf("missing CustomField in %s", path)
		}
		end := bytes.IndexByte(body[start:], '>')
		if end < 0 || at.Offset != start+end+1 {
			t.Fatalf("field position %+v does not identify opening CustomField in %s", at, path)
		}
		assembled := gate38RollupObject(t, dir, which, object+".object")
		anchor := []byte("    <fields>\n        <fullName>" + field + "</fullName>")
		start = bytes.Index(assembled, anchor)
		if start < 0 {
			t.Fatalf("missing assembled field %s", result.Component)
		}
		pos := gate38Position(assembled, start+len("    <fields>"))
		result.Line, result.Column = pos.Line, pos.Column
	default:
		t.Fatalf("unexpected roll-up diagnostic in %s", path)
	}
	return result
}

func gate38Position(body []byte, offset int) diagnostic.Position {
	prefix := body[:offset]
	return diagnostic.Position{
		Line:   bytes.Count(prefix, []byte("\n")) + 1,
		Column: offset - bytes.LastIndexByte(prefix, '\n'),
		Offset: offset,
	}
}

func gate38RollupObject(t *testing.T, dir, which, name string) []byte {
	t.Helper()
	subdir := "objects"
	if which == "rollup-one" && name == "GfParent__c.object" {
		subdir = "single-summary"
	}
	body, err := os.ReadFile(filepath.Join(dir, "mdapi", subdir, name))
	if err != nil {
		t.Fatal(err)
	}
	if which == "rollup-control" && name == "GfChild__c.object" {
		body = bytes.ReplaceAll(body, []byte("IF($Setup.GfPrefs__c.Flag__c, 1, 2)"), []byte("1"))
	}
	return body
}

func gate38Project(t *testing.T, root, dir, which, api, format string) {
	t.Helper()
	base := filepath.Join(root, "force-app", "main", "default")
	copyFixture := func(src, dst string) {
		t.Helper()
		err := filepath.WalkDir(src, func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			rel, err := filepath.Rel(src, path)
			if err != nil {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := string(body)
			switch {
			case which == "rollup-one" && e.Name() == "SecondTotal__c.field-meta.xml":
				return nil
			case which == "rollup-control" && e.Name() == "Amount__c.field-meta.xml":
				text = strings.ReplaceAll(text, "IF($Setup.GfPrefs__c.Flag__c, 1, 2)", "1")
			case which == "flow-draft":
				text = strings.ReplaceAll(text, "<status>Active</status>", "<status>Draft</status>")
			case which == "flow-control" || which == "flow-portable-control":
				text = strings.ReplaceAll(text, "gfmissing__GfAction", "GfAction")
			}
			if strings.HasPrefix(which, "flow-portable-") {
				text = strings.ReplaceAll(text, "        <flowTransactionModel>CurrentTransaction</flowTransactionModel>\n", "")
				text = strings.ReplaceAll(text, "    <environments>Default</environments>\n", "")
			}
			writeTestFile(t, filepath.Join(dst, rel), text)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	switch {
	case format == "mdapi":
		for _, name := range []string{"GfChild__c.object", "GfParent__c.object", "GfPrefs__c.object"} {
			body := gate38RollupObject(t, dir, which, name)
			writeTestFile(t, filepath.Join(base, "objects", name), string(body))
		}
	case strings.HasPrefix(which, "flow-"), strings.HasPrefix(which, "rollup-"):
		copyFixture(filepath.Join(dir, "force-app"), filepath.Join(root, "force-app"))
		if which == "flow-control" || which == "flow-portable-control" {
			copyFixture(filepath.Join(dir, "control-classes"), filepath.Join(base, "classes"))
		}
	case which == "access", which == "access-control":
		fields := []string{"FlowDefaultAccountId", "FlowDefaultProfileId"}
		if which == "access-control" {
			fields = []string{"Id"}
		}
		for _, field := range fields {
			for _, mode := range []string{"Read", "Write"} {
				name := "Gf" + mode + field
				expr := "Id actual = source." + field + ";"
				if mode == "Write" {
					expr = "source." + field + " = null;"
				}
				path := filepath.Join(base, "classes", name+".cls")
				writeTestFile(t, path, "@IsTest private class "+name+" {\n    @IsTest static void checkField() {\n        AuthProvider source = new AuthProvider();\n        "+expr+"\n    }\n}\n")
				writeTestFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
		}
	default:
		t.Fatalf("unknown native fixture %q", which)
	}
}
