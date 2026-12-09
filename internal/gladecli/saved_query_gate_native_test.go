package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// These rows replay the diagnostic behavior already present at the branch
// base. The opening-bracket checks cover the original FIELDS and child-depth
// fixes (2dd72873d and 9108ab0b3).
func TestSavedFieldsAndChildDepthNativeConformance(t *testing.T) {
	const nativeCases = 46
	const evidence = "internal/apextest/testdata/conformance/g2p_diagnostics"
	dir := filepath.Join("..", "..", evidence)
	cases := readSemaNativeTSV(t, dir, "cases.tsv")
	rows := readSemaNativeTSV(t, dir, "org.tsv")
	if len(cases) != nativeCases+1 || !slices.Equal(cases[0], strings.Fields("id api route source invoke method")) {
		t.Fatalf("expected %d cases with a cases.tsv header, got %d rows", nativeCases, len(cases))
	}
	if len(rows) != len(cases) || !slices.Equal(rows[0], strings.Fields("id api route outcome observation")) {
		t.Fatal("incorrect org.tsv header or native row count")
	}

	type key struct{ id, api, route string }
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	component := regexp.MustCompile(`(?i)\bclass\s+([A-Za-z][A-Za-z_0-9]*)\b`)
	files := make(map[key]string)
	problems := make(map[string][]nativeSemaProblem)
	for _, row := range cases[1:] {
		k := key{row[0], row[1], row[2]}
		class := component.FindStringSubmatch(row[3])
		if k.route != "saved" || files[k] != "" || class == nil {
			t.Fatalf("invalid saved class or duplicate case %+v", k)
		}
		filename := class[1] + ".cls"
		if _, exists := problems[filename]; exists {
			t.Fatalf("duplicate class %s", filename)
		}
		files[k] = filename
		problems[filename] = nil
		writeNeighborOverrideClass(t, root, class[1], k.api, row[3])
	}

	result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-cache"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range result.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		filename := filepath.Base(d.File)
		if _, exists := problems[filename]; !exists || d.Range == nil {
			t.Fatalf("unexpected project diagnostic %+v", d)
		}
		message := d.NativeMessage
		if message == "" {
			message = d.Message
		}
		position := d.Range.Start
		if d.NativePosition != nil {
			position = *d.NativePosition
		}
		if d.NativeLine != nil {
			position.Line = *d.NativeLine
		}
		problems[filename] = append(problems[filename], nativeSemaProblem{
			Line: position.Line, Column: position.Column, Message: message,
		})
	}

	line := 2
	for _, row := range rows[1:] {
		k := key{row[0], row[1], row[2]}
		filename, exists := files[k]
		if !exists {
			t.Fatalf("native row %+v has no unique matching case", k)
		}
		delete(files, k)
		citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", k.id, evidence, line, k.route, k.api)
		t.Run(k.id+"/"+k.api, func(t *testing.T) {
			t.Log(citation)
			var want []nativeSemaProblem
			switch row[3] {
			case "accepted":
			case "compile-error":
				if err := json.Unmarshal([]byte(row[4]), &want); err != nil || len(want) == 0 {
					t.Fatalf("%s invalid native diagnostics %q", citation, row[4])
				}
			default:
				t.Fatalf("%s unknown outcome %q", citation, row[3])
			}
			if got := problems[filename]; !slices.Equal(got, want) {
				t.Errorf("%s\nGlade %+v\nnative %+v", citation, got, want)
			}
		})
		line++
		for _, field := range row {
			line += strings.Count(field, "\n")
		}
	}
}
