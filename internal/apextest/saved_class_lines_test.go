package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/semanticcache"
)

// The line lists of classes that need a parse are read ahead on all workers.
// Each class has to get the size a parse of its own file gives.
func TestSavedClassLinesReadAheadMatchParse(t *testing.T) {
	index := flowRefsIndex(t, "67.0", map[string]string{
		"LinesPlain": "public class LinesPlain {\n    public void one() { }\n    public void two() { }\n}",
		"LinesOpen":  "public class LinesOpen {\n    public void one(\n        String text\n    ) { }\n    public class Inner {\n        public Inner() { }\n        public void two() { }\n    }\n}",
		"LinesTest":  "@IsTest\nprivate class LinesTest {\n    @IsTest\n    static void one() {\n        Integer n = 1;\n        System.assertEquals(1, n);\n    }\n    static void help() { }\n}",
	}, nil)
	sources := newSourceCache()
	parsed := parseSavedClassLines(index.Types, nil, sources)
	if len(parsed) != 2 {
		t.Fatalf("%d files parsed ahead, want LinesOpen and LinesTest", len(parsed))
	}
	classes := 0
	for _, typ := range index.Types {
		if typ.Kind != apexast.DeclarationClass || !typ.HasSourceSnapshot() {
			continue
		}
		source, err := sources.read(typ.File)
		if err != nil {
			t.Fatal(err)
		}
		classes++
		got := savedClassHeapLineBytes(typ, source, map[string]map[string]int{}, parsed)
		want := savedClassHeapLineBytes(typ, source, map[string]map[string]int{}, nil)
		if got != want || got == 0 {
			t.Errorf("%s: %d bytes, a parse gives %d", typ.Name, got, want)
		}
	}
	if classes != 4 {
		t.Errorf("%d classes, want 4", classes)
	}
}

// A start takes the line sizes of unchanged files from the last start. An
// edited file, a run without caches and another project parse for themselves.
func TestSavedClassLinesAreKeptForTheNextStart(t *testing.T) {
	defer semanticcache.SetPersistedGateDirForTesting(filepath.Join(t.TempDir(), "gates"))()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	class := func(name, body string) {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, "@IsTest\nprivate class "+name+" {\n    @IsTest static void run() {\n"+body+"    }\n}")
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	}
	for i := range 5 {
		class(fmt.Sprintf("KeptLines%dTest", i), "        Integer n = 1;\n")
	}
	start := func(keeps string) (map[string]map[string]int, int64) {
		sources := newSourceCache()
		sources.savedClassLinesRoot = keeps
		before := savedClassLineParses.Load()
		lines := parseSavedClassLines(loadTestIndex(t, root).Types, nil, sources)
		return lines, savedClassLineParses.Load() - before
	}
	want, parses := start("")
	if len(want) != 5 || parses != 5 {
		t.Fatalf("without caches: %d files, %d parses", len(want), parses)
	}
	for i, wantParses := range []int64{5, 0, 0} {
		if got, parses := start(root); parses != wantParses || !reflect.DeepEqual(got, want) {
			t.Fatalf("start %d: %d parses, want %d; sizes equal: %v", i, parses, wantParses, reflect.DeepEqual(got, want))
		}
	}
	if _, parses := start(filepath.Join(root, "elsewhere")); parses != 5 {
		t.Errorf("another project took %d files from this one", 5-parses)
	}

	class("KeptLines3Test", "        Integer n = 1;\n        n++;\n        System.assertEquals(2, n);\n")
	if err := os.Remove(filepath.Join(root, "force-app/main/default/classes/KeptLines4Test.cls")); err != nil {
		t.Fatal(err)
	}
	want, _ = start("")
	for i, wantParses := range []int64{1, 0} {
		if got, parses := start(root); parses != wantParses || !reflect.DeepEqual(got, want) {
			t.Fatalf("start %d after the edit: %d parses, want %d; sizes equal: %v", i, parses, wantParses, reflect.DeepEqual(got, want))
		}
	}
}
