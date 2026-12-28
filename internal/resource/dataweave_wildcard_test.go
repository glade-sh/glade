package resource

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/dataweave/dwgo"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE wildcard_imports/org.tsv. Check the generated symbols, deployment,
// and compilation by the helper before either branch can execute.
func TestDataWeaveWildcardReferences(t *testing.T) {
	const base = "../dataweave/dwgo/testdata/wildcard_imports/"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(base + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	gaps := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(read("gaps.tsv")), "\n")[1:] {
		f := strings.Split(line, "\t")
		gaps[f[0]+"/"+f[1]] = f[3]
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:]
	if len(rows) != 80 || len(gaps) != 4 {
		t.Fatalf("observations = %d, gaps = %d", len(rows), len(gaps))
	}
	for i, line := range rows {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[2] != "deploy" {
			t.Fatal(line)
		}
		id, api, want := f[0]+"/"+f[1], f[1], f[3]
		t.Run(id, func(t *testing.T) {
			src := read(f[0] + ".dwl")
			p := dataWeaveProject(t, "", "68.0", api, src)
			file := p.DataWeaveFiles[0]
			modules := map[string]dataweave.Module{}
			for _, name := range []string{"Helpers", "Exports"} {
				source := read(name + ".dwl")
				modules[name] = dataweave.Module{Name: name, Source: source, APIVersion: api}
				path := filepath.Join(filepath.Dir(file), name+".dwl")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<DataWeaveResource><apiVersion>`+api+`</apiVersion></DataWeaveResource>`)
			}
			p, err := project.Load(p.Root)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			err = ApplyProject(&org, p)
			idx := typesys.Build(p, schema.Schema{})
			if gap, ok := gaps[id]; ok {
				delete(gaps, id)
				if gap != "ok" || want == gap {
					t.Fatal(line)
				}
				want = gap
			}
			if want == "ok" {
				if err != nil || idx.HasErrors() || len(org.Metadata.DataWeaveResources) != 3 {
					t.Fatalf("NATIVE wildcard_imports/org.tsv:%d: %v %v", i+2, err, idx.Diagnostics)
				}
				return
			}
			if err == nil || !strings.HasSuffix(err.Error(), ": "+want) || len(org.Metadata.DataWeaveResources) != 0 {
				t.Errorf("deployment: got %v, want %s", err, want)
			}
			found := false
			for _, d := range idx.Diagnostics {
				if d.Severity == diagnostic.Error && d.File == file && d.NativeMessage == want {
					found = true
				}
			}
			if !found {
				t.Errorf("symbols: got %v, want %s", idx.Diagnostics, want)
			}
			for _, inputs := range []map[string]dataweave.Input{nil, {"payload": {Data: []byte("1")}}} {
				got, err := dwgo.Execute(t.Context(), dataweave.Request{Source: src, APIVersion: api, Modules: modules, Inputs: inputs})
				var diag *dataweave.EngineError
				if !errors.As(err, &diag) || diag.Phase != "compile" || diag.Unsupported || diag.Message != want || len(got.Data) != 0 {
					t.Errorf("NATIVE wildcard_imports/org.tsv:%d: input count %d, got %q %v, want %s", i+2, len(inputs), got.Data, err, want)
				}
			}
		})
	}
	if len(gaps) != 0 {
		t.Fatalf("unmatched gaps: %v", gaps)
	}
}
