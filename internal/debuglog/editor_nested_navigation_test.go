package debuglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorLinksNestedMethodAndVariableWithTopLevelDecoy(t *testing.T) {
	root := writeReplayProject(t, `public class Processor {
    public class Nested {
        public void label() {
            String local = 'nested';
        }
    }
}
`)
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if err := os.WriteFile(filepath.Join(classes, "Nested.cls"), []byte("public class Nested { public void label() {} }"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := mustLoadDebugIndex(t, root)
	file := filepath.Join(classes, "Processor.cls")
	for _, symbol := range []string{"Processor.Nested.label", "pkg.Processor.Nested.label"} {
		t.Run(symbol, func(t *testing.T) {
			log := mustParseEditorLog(t, strings.Join([]string{
				"00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|" + symbol,
				"00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|" + symbol + "()",
				"00:00:00.003 (3)|VARIABLE_SCOPE_BEGIN|[4]|local|String|false|false",
			}, "\n"))
			analysis := BuildEditorAnalysis(log, index, testEditorOptions())
			for _, want := range []struct {
				kind string
				line int
			}{{"source", 3}, {"method", 3}, {"variableSource", 4}} {
				if got := findEditorLink(analysis, want.kind).Target; got.File != file || got.Line != want.line {
					t.Errorf("%s target = %+v, want Processor.cls:%d", want.kind, got, want.line)
				}
			}
		})
	}
}
