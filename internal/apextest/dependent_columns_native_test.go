package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// TestDependentColumnsNativeConformance replays captured deploys of root
// classes (Ag11R*) with one rejected use of a platform type or member each,
// and of the classes (Ag11D*) that only call them. A dependent has the line
// and the column of the first error of its root.
func TestDependentColumnsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/dependent_columns"
	table := func(name, header string, columns int) [][]string {
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
		if lines[0] != header {
			t.Fatalf("%s: header %q", name, lines[0])
		}
		var out [][]string
		for _, line := range lines[1:] {
			row := strings.Split(line, "\t")
			var last string
			if len(row) != columns || json.Unmarshal([]byte(row[columns-1]), &last) != nil {
				t.Fatalf("%s: invalid row %q", name, line)
			}
			row[columns-1] = last
			out = append(out, row)
		}
		return out
	}
	sources := make(map[string]string)
	for _, row := range table("sources.tsv", "class\tsource", 2) {
		sources[row[0]] = row[1]
	}
	native := make(map[string]map[string][]testreport.CompileProblem)
	for _, row := range table("org.tsv", "class\tapis\tline\tcolumn\tproblem", 5) {
		line, lineErr := strconv.Atoi(row[2])
		column, columnErr := strconv.Atoi(row[3])
		if lineErr != nil || columnErr != nil {
			t.Fatalf("invalid native position %q", row)
		}
		for api := range strings.SplitSeq(row[1], ",") {
			if native[api] == nil {
				native[api] = make(map[string][]testreport.CompileProblem)
			}
			native[api][row[0]] = append(native[api][row[0]], testreport.CompileProblem{Line: line, Column: column, Message: row[4]})
		}
	}
	if len(sources) != 168 || len(native) != 13 {
		t.Fatalf("%d sources, %d APIs", len(sources), len(native))
	}
	openSeen := make(map[string]bool)
	for api, rows := range native {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			classes := filepath.Join(root, "force-app/main/default/classes")
			write := func(name, source string) {
				writeFile(t, filepath.Join(classes, name+".cls"), source)
				writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			var names []string
			for name, source := range sources {
				write(name, source)
				names = append(names, name)
				if id, ok := strings.CutPrefix(name, "Ag11R"); ok {
					names = append(names, "Ag11D"+id)
					write("Ag11D"+id, "public class Ag11D"+id+" {\n    public static void go() { "+name+".go(); }\n}\n")
				}
			}
			write("Ag11ProbeTest", "@IsTest private class Ag11ProbeTest { @IsTest static void ok() {} }")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			local := make(map[string][]testreport.CompileProblem)
			for _, entry := range run.ExcludedClasses {
				local[entry.ClassName] = entry.Problems
				if len(entry.Problems) == 0 {
					local[entry.ClassName] = []testreport.CompileProblem{{Line: entry.Line, Column: entry.Column, Message: entry.Message}}
				}
			}
			slices.Sort(names)
			for _, name := range names {
				got, want := local[name], rows[name]
				shown, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("ROW\t%s\t%s\t%t\t%s", api, name, slices.Equal(got, want), shown)
				if slices.Equal(got, want) {
					continue
				}
				id := name[len("Ag11R"):]
				if dependentColumnsOpen[id] {
					openSeen[id] = true
					continue
				}
				if dependentColumnsWording[id] && len(got) == len(want) && got[0].Line == want[0].Line && got[0].Column == want[0].Column {
					openSeen[id] = true
					continue
				}
				if dependentColumnsRootRows[id] && strings.HasPrefix(name, "Ag11R") && len(got) > 0 && got[0] == want[0] {
					openSeen[id] = true
					continue
				}
				t.Errorf("%s: native %+v, local %+v", name, want, got)
			}
		})
	}
	for _, open := range []map[string]bool{dependentColumnsOpen, dependentColumnsWording, dependentColumnsRootRows} {
		for id := range open {
			if !openSeen[id] {
				t.Errorf("%s: no longer differs, remove it from its list", id)
			}
		}
	}
}

// TestExternalUserAsyncDependentColumns has the captured rows of
// remaining-a323e9da and remaining-63fb97fd: a test class that calls a class
// with createExternalUserAsync before 54.0.
func TestExternalUserAsyncDependentColumns(t *testing.T) {
	const fixture = "testdata/conformance/dependent_columns/external_user_async"
	native := make(map[string][]testreport.CompileProblem)
	body, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimRight(string(body), "\n"), "\n")[1:] {
		row := strings.Split(line, "\t")
		var problem testreport.CompileProblem
		if len(row) != 4 || json.Unmarshal([]byte(row[3]), &problem.Message) != nil {
			t.Fatalf("invalid row %q", line)
		}
		problem.Line, _ = strconv.Atoi(row[1])
		problem.Column, _ = strconv.Atoi(row[2])
		native[row[0]] = append(native[row[0]], problem)
	}
	files, err := filepath.Glob(filepath.Join(fixture, "*.cls"))
	if err != nil || len(files) != 5 || len(native) != 5 {
		t.Fatalf("%d classes, %d with errors, %v", len(files), len(native), err)
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0"} {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		for _, file := range files {
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(root, "force-app/main/default/classes", filepath.Base(file))
			writeFile(t, target, string(source))
			writeFile(t, target+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if len(run.ExcludedClasses) != len(native) {
			t.Errorf("%s: %d classes in error", api, len(run.ExcludedClasses))
		}
		for _, entry := range run.ExcludedClasses {
			got := entry.Problems
			if len(got) == 0 {
				got = []testreport.CompileProblem{{Line: entry.Line, Column: entry.Column, Message: entry.Message}}
			}
			if !slices.Equal(got, native[entry.ClassName]) {
				t.Errorf("%s %s: native %+v, local %+v", api, entry.ClassName, native[entry.ClassName], got)
			}
		}
	}
}

// Rows of dependent_columns/org.tsv that Glade does not match yet.
var (
	// The class compiles in Glade, or its first error is another one or has
	// Glade's own wording and no known column.
	dependentColumnsOpen = map[string]bool{
		"ArcCall": true, "FnMock": true, "HaStateChain": true, "DmInsArg": true, "PeUuid": true, "PeUuidB": true, "VsAuthRev": true,
		"AuGet": true, "AuInvCall": true, "DmIns": true, "DmMerge": true, "DmSavePoint": true,
		// Accepted as before the positions moved: List<functions.Function>.class
		// is the only new error (TestErrorSetsWithoutPositions).
		"TokClass": true,
		// Initializers of fields, and supertypes that are hidden.
		"XmInit": true, "XmInitFn": true, "XmExt": true, "XmMock": true,
		// The error of a later statement or part comes first.
		"XFor": true, "XTwoErr": true,
		"XPlus": true, "XbDot": true, "XbDotUser": true, "XbLead": true, "XmInner": true, "XmTest": true,
	}
	// The position is native, the wording is not.
	dependentColumnsWording = map[string]bool{"VsAuth": true, "VsPost": true, "VsPost2": true}
	// The first error and the dependent are native. The root repeats an error,
	// or lacks the second one of a line.
	dependentColumnsRootRows = map[string]bool{
		"AsAmb": true, "AsBuUndecl": true, "AsCall": true, "MbTwo": true, "PeStat": true, "PeStatNest": true, "PeStatObj": true, "XForObj": true,
	}
)
