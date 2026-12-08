package debuglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedSourceSymbolKeepsEnclosingType(t *testing.T) {
	root := writeReplayProject(t, "public class Processor { public class Nested { public void label() {} } }")
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if err := os.WriteFile(filepath.Join(classes, "Nested.cls"), []byte("public class Nested { public void label() {} }"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := mustLoadDebugIndex(t, root)
	for _, ns := range []string{"", "pkg"} {
		symbol := "Processor.Nested.label"
		if ns != "" {
			symbol = ns + "." + symbol
		}
		t.Run(symbol, func(t *testing.T) {
			for i := range index.Types {
				index.Types[i].Namespace = ns
			}
			log := mustParseEditorLog(t, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|"+symbol+"\n"+
				"00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|"+symbol+"()\n"+
				"00:00:00.003 (3)|FATAL_ERROR|System.NullPointerException: error\n\nClass."+symbol+": line 1, column 1\n")
			annotated, err := Annotate(log, index, 5)
			if err != nil {
				t.Fatal(err)
			}
			check := func(route, file, got string) {
				t.Helper()
				if file != filepath.Join(classes, "Processor.cls") || !strings.EqualFold(got, symbol) {
					t.Errorf("%s resolved %s in %s, want %s in Processor.cls", route, got, file, symbol)
				}
			}
			for _, entry := range annotated.Entries {
				check("debug explain", entry.Best.File, entry.Best.Symbol)
			}
			analysis := BuildEditorAnalysis(log, index, testEditorOptions())
			for _, kind := range []string{"source", "method"} {
				link := findEditorLink(analysis, kind)
				check("editor "+kind, link.Target.File, link.Target.Symbol)
			}
		})
	}
}
