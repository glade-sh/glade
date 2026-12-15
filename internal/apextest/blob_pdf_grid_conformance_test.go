package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The captured assertion includes two PDF information dictionaries. Keep the
// full assertion text and field order, with only the two dates and trailer ID
// from each render replaced. Check trailer ID uniqueness before normalization.
func TestBlobPDFProbeBNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/blob_pdf_rendering"
	data, err := os.ReadFile(filepath.Join(fixture, "probe_b.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 20 {
		t.Fatalf("expected 19 source APIs, got %d", len(rows)-1)
	}
	volatile := regexp.MustCompile(`("(?:creationDate|modDate|id)":")(?:D:[0-9]{14}Z|<[0-9a-f]{32}><[0-9a-f]{32}>)(")`)
	trailerID := regexp.MustCompile(`"id":"(<[0-9a-f]{32}><[0-9a-f]{32}>)"`)
	seenIDs := make(map[string]string)
	for i, row := range rows[1:] {
		api, want, ok := strings.Cut(row, "\t")
		if !ok || api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("invalid native observation row %d", i+2)
		}
		t.Run(api, func(t *testing.T) {
			index := pdfProbeIndex(t, api)
			result := Run(index, Options{SelectedClasses: []string{"PdfProbeTest"}, SelectedMethod: "probeB", NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test result, got %+v", result.Summary())
			}
			c := result.Suites[0].Cases[0]
			if c.MethodName != "probeB" || c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" {
				t.Fatalf("unexpected test result: %s %s %+v", c.MethodName, c.Status, c.Problem)
			}
			msg := c.Problem.Message
			if n := len(volatile.FindAllStringIndex(msg, -1)); n != 6 {
				t.Fatalf("found %d variable PDF values, expected 6", n)
			}
			ids := trailerID.FindAllStringSubmatch(msg, -1)
			if len(ids) != 2 {
				t.Fatalf("found %d trailer pairs, expected 2", len(ids))
			}
			for _, id := range ids {
				if previousAPI, seen := seenIDs[id[1]]; seen {
					t.Errorf("PDF trailer pair already appeared at API %s: %s", previousAPI, id[1])
				}
				seenIDs[id[1]] = api
			}
			normalized := volatile.ReplaceAllString(msg, "${1}<varies>${2}")
			if digest := fmt.Sprintf("%x", sha256.Sum256([]byte(normalized))); digest != want {
				t.Fatalf("normalized assertion SHA-256 = %s, native %s\n%s", digest, want, normalized)
			}
		})
	}
}

func pdfProbeIndex(t *testing.T, api string) typesys.Index {
	t.Helper()
	const fixture = "testdata/conformance/blob_pdf_rendering"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	for _, class := range []string{"PdfProbe", "PdfProbeTest"} {
		file := class + ".cls"
		source, err := os.ReadFile(filepath.Join(fixture, "project/main/default/classes", file))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "force-app/main/default/classes", file)
		writeFile(t, path, string(source))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	for _, name := range []string{"PdfProbePage", "PdfProbeHtmlPage"} {
		file := name + ".page"
		source, err := os.ReadFile(filepath.Join(fixture, "project/main/default/pages", file))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "force-app/main/default/pages", file)
		writeFile(t, path, string(source))
		writeFile(t, path+"-meta.xml", "<ApexPage><apiVersion>"+api+"</apiVersion><label>"+name+"</label></ApexPage>")
	}
	return loadTestIndex(t, root)
}

func TestBlobPDFSavedHelperFromAnonymousNativeConformance(t *testing.T) {
	for version := 50; version <= 67; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := pdfProbeIndex(t, api)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			program, err := vm.CompileAnonymousWithOptions("String observation = PdfProbe.run();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var observation struct {
				Determinism struct {
					EqualHex     *bool `json:"equal_hex"`
					Size1, Size2 int
				}
				UnicodeFont struct {
					Info struct {
						HasFontFile, HasToUnicode bool
					}
				} `json:"unicode_font"`
			}
			if err := json.Unmarshal([]byte(result.Vars["observation"].Text), &observation); err != nil {
				t.Fatal(err)
			}
			if info := observation.UnicodeFont.Info; !info.HasFontFile || !info.HasToUnicode {
				t.Error("PdfProbe.run Unicode PDF lost its embedded font or ToUnicode map")
			}
			d := observation.Determinism
			if d.EqualHex == nil || *d.EqualHex || d.Size1 != 956 || d.Size2 != 956 {
				t.Errorf("PdfProbe.run equal_hex=%v sizes=(%d,%d), want false and two 956-byte documents", d.EqualHex != nil && *d.EqualHex, d.Size1, d.Size2)
			}
		})
	}
}
