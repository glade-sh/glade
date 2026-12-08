package apextest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PMetadataLookupAndVersionlessSets(t *testing.T) {
	const topic = "g2p_vm_lookup"
	sourceDir := filepath.Join("testdata/conformance", topic, "project")
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(sourceDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	root := g2pProject(t, topic, "68.0")
	classes := filepath.Join(root, "force-app/main/default/classes")
	template := read("lookup.cls.in")
	for major := 50; major <= 68; major++ {
		version := strconv.Itoa(major)
		path := filepath.Join(classes, "G2p013Lookup"+version+".cls")
		writeFile(t, path, strings.ReplaceAll(template, "__MAJOR__", version))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+".0</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("native-deployed lookup and set classes failed the Glade semantic check: %v", analysis.Diagnostics)
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	rows := g2pTopicRows(t, topic)
	if len(rows) != 40 {
		t.Fatalf("want 40 native rows, got %d", len(rows))
	}
	for line, row := range rows {
		api, id := row["api"], row["id"]
		t.Run(id+"@"+api, func(t *testing.T) {
			name := id + ".apex"
			switch id {
			case "cmdtDirect":
				name = "direct.apex"
			case "cmdtMixed":
				name = "mixed.apex.in"
			}
			source := strings.ReplaceAll(read(name), "__MAJOR__", strings.TrimSuffix(api, ".0"))
			sourceAPI := api
			if api == "default" {
				sourceAPI = ""
			}
			var got string
			analysis := sema.AnalyzeAnonymous(index, source, sourceAPI)
			if analysis.HasErrors() {
				d := analysis.Diagnostics[0]
				got = d.NativeMessage
				if got == "" {
					got = d.Message
				}
			} else {
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: sourceAPI})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				for _, l := range result.Debug {
					if strings.HasPrefix(l, "OBS|") {
						got = l
					}
				}
			}
			if got != row["outcome"] || strconv.FormatBool(!analysis.HasErrors()) != row["compiled"] {
				t.Errorf("NATIVE %s testdata/conformance/%s/org.tsv:%d %s %s\nglade %q\nnative %q", id, topic, line+2, row["route"], api, got, row["outcome"])
			}
		})
	}
}
