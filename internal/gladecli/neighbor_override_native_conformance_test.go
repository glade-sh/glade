package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

const overrideVisibilityEvidence = "../apextest/testdata/conformance/override_visibility_window"

var capturedOverrideClass = regexp.MustCompile(`void (G2Probe\w+)\.`)

func TestNeighborOverrideSavedPositionsNativeConformance(t *testing.T) {
	testNeighborOverrides(t, filepath.Join(overrideVisibilityEvidence, "neighbor-g2-31"), 31, map[string]string{
		"31_nested": "31-nested.cls", "31_test": "31-test.cls", "30_override": "30-override.cls",
	})
}

func testNeighborOverrides(t *testing.T, evidence string, probe int, sources map[string]string) {
	t.Helper()
	f, err := os.Open(filepath.Join(evidence, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read native rows: %v", err)
	}
	for i, row := range rows[1:] {
		id, version, route := row[0], row[1], row[2]
		t.Run(id, func(t *testing.T) {
			t.Logf("NATIVE %s %s/org.tsv:%d %s %s", id, filepath.Clean(filepath.Join("internal/gladecli", evidence)), i+2, route, version)
			want := strings.TrimPrefix(row[5], "compile error: ")
			sourceKey := strings.TrimPrefix(id, fmt.Sprintf("neighbor_g2_%d_", probe))
			sourceKey = strings.TrimSuffix(sourceKey, "_"+strings.ReplaceAll(route, "-", "_")+"_"+strings.ReplaceAll(version, ".", "_"))
			file := sources[sourceKey]
			if file == "" {
				t.Fatalf("no source file for %q", sourceKey)
			}
			source := readNeighborOverrideSource(t, evidence, file)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, version))
			if route == "anonymous" {
				if probe == 37 {
					source = "class G2SiblingTypes {\n" + indentNeighborTypes(source) + "}\nSystem.debug('after declarations');\n"
				}
				var stdout, stderr bytes.Buffer
				code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr)
				_, message, ok := strings.Cut(strings.TrimPrefix(stderr.String(), "glade: "), ": ")
				if code == 0 || !ok || message != want+"\n" {
					t.Fatalf("anonymous exit %d, diagnostics %q, want %q", code, stderr.String(), want)
				}
				return
			}

			nameMatch := capturedOverrideClass.FindStringSubmatch(want)
			if len(nameMatch) != 2 {
				t.Fatalf("native outcome lacks captured component name: %q", want)
			}
			name := nameMatch[1]
			switch file {
			case "30-override.cls", "31-test.cls":
				parentVersion := version
				if probe == 31 && file == "30-override.cls" {
					parentVersion = "50.0"
				}
				parentName := "G2Crown" + strings.ReplaceAll(parentVersion, ".", "V")
				parent := readNeighborOverrideSource(t, evidence, "shared-override-parent.cls")
				writeNeighborOverrideClass(t, root, parentName, parentVersion, strings.ReplaceAll(parent, "G2Crown", parentName))
				source = strings.ReplaceAll(source, "G2Crown", parentName)
				if file == "30-override.cls" {
					source = strings.Replace(source, "G2Tiara", name, 1)
				} else {
					source = strings.Replace(source, "G2TestOverride", name, 1)
				}
			case "31-nested.cls":
				source = strings.Replace(source, "G2NestedOverride", name, 1)
			default:
				source = "public class " + name + " {\n" + indentNeighborTypes(source) + "}\n"
			}
			writeNeighborOverrideClass(t, root, name, version, source)
			result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-cache"}, io.Discard, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, diag := range result.Diagnostics {
				if diag.Severity != diagnostic.Error {
					continue
				}
				message := diag.NativeMessage
				if message == "" {
					message = diag.Message
				}
				if diag.Range != nil {
					message = fmt.Sprintf("%d:%d %s", diag.Range.Start.Line, diag.Range.Start.Column, message)
				}
				got = append(got, message)
			}
			wantDiagnostics := strings.Split(want, " | ")
			if !slices.Equal(got, wantDiagnostics) {
				t.Fatalf("Glade diagnostics %q, native diagnostics %q", got, wantDiagnostics)
			}
		})
	}
}

func readNeighborOverrideSource(t *testing.T, evidence, file string) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(evidence, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func writeNeighborOverrideClass(t *testing.T, root, name, version, source string) {
	t.Helper()
	file := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
	writeTestFile(t, file, source)
	writeTestFile(t, file+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%s</apiVersion></ApexClass>", version))
}

func indentNeighborTypes(source string) string {
	return "    public " + strings.ReplaceAll(strings.TrimSuffix(source, "\n"), "\n", "\n    public ") + "\n"
}
