package typesys

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// The native rows establish flow invocation behavior. This test covers only
// the index shape: versions of one flow contribute a single generated type.
func TestNativeFlowVersionIndexShape(t *testing.T) {
	root := filepath.Join("testdata", "case255_flow")
	f, err := os.Open(filepath.Join(root, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			v := strings.TrimSuffix(row[1], ".0")
			name := "RoadFlow" + v
			var flows []string
			for _, phase := range strings.Split(row[3], ",") {
				if phase == "missing" {
					continue
				}
				flowPath := filepath.Join(root, v, phase, name+".flow-meta.xml")
				if v != "62" && v != "67" {
					template, err := os.ReadFile(filepath.Join(root, "67", phase, "RoadFlow67.flow-meta.xml"))
					if err != nil {
						t.Fatal(err)
					}
					flowPath = filepath.Join(t.TempDir(), name+".flow-meta.xml")
					source := bytes.ReplaceAll(template, []byte("67"), []byte(v))
					if err := os.WriteFile(flowPath, source, 0600); err != nil {
						t.Fatal(err)
					}
				}
				flows = append(flows, flowPath)
			}
			idx := Build(project.Project{Root: t.TempDir(), SourceAPIVersion: row[1], FlowFiles: flows}, schema.Schema{})
			count := 0
			for _, typ := range idx.Types {
				if typ.Name == "Flow.Interview."+name {
					count++
					if typ.SuperClass != "Flow.Interview" || typ.HasSourceSnapshot() {
						t.Fatalf("unexpected generated type: %#v", typ)
					}
				}
			}
			want := 1
			if row[3] == "missing" {
				want = 0
			}
			if count != want || idx.HasErrors() {
				t.Fatalf("generated type count = %d, want %d; diagnostics = %v", count, want, idx.Diagnostics)
			}
		})
	}
}

func TestFlowInterviewMixedCaseMetadataExtension(t *testing.T) {
	for _, suffix := range []string{".FlOw-MeTa.XmL", ".FLOW"} {
		t.Run(suffix, func(t *testing.T) {
			root := t.TempDir()
			name := "RoadFlow62"
			source, err := os.ReadFile(filepath.Join("testdata", "case255_flow", "62", "first", name+".flow-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(root, name+suffix)
			if err := os.WriteFile(file, source, 0600); err != nil {
				t.Fatal(err)
			}
			p := project.Project{Root: root, FlowFiles: []string{file}}
			flows, err := automation.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			if len(flows.Flows) != 1 || len(flows.Flows[0].Rules) != 1 || flows.Flows[0].Rules[0].Name != name {
				t.Errorf("runtime rule name does not match %q", name)
			}
			idx := Build(p, schema.Schema{})
			for _, typ := range idx.Types {
				if typ.Name == "Flow.Interview."+name && typ.File == file {
					return
				}
			}
			t.Fatalf("missing generated interview for %s", filepath.Base(file))
		})
	}
}
