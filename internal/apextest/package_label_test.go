package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/vm"
)

// A built package must deliver the same label text as its source, even
// when only the artifact is available to the subscriber.
func TestPackageLabelText(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	source := filepath.Join(root, "provider")
	writeFile(t, filepath.Join(source, "sfdx-project.json"), `{"namespace":"garden","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(source, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), `<CustomLabels>
		<labels><fullName>Greeting</fullName><language>en_US</language><protected>false</protected><shortDescription>Greeting</shortDescription><value>  Tea &amp; coffee&#160; </value></labels>
		<labels><fullName>Closing</fullName><language>en_US</language><protected>false</protected><shortDescription>Closing</shortDescription><value>Goodbye</value></labels>
	</CustomLabels>`)
	p, err := project.Load(source)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := packageartifact.Build("garden", "1.0", p, schema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := packageartifact.WriteJSON(filepath.Join(root, "garden.json"), artifact); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"source", "artifact"} {
		dep := "garden:../provider:1.0"
		if mode == "artifact" {
			dep = "garden:artifact:../garden.json:1.0"
			if err := os.Rename(source, source+"-offline"); err != nil {
				t.Fatal(err)
			}
		}
		host := filepath.Join(root, mode)
		writeFile(t, filepath.Join(host, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
		writeFile(t, filepath.Join(host, "glade.yml"), "project:\n  managedPackageDependencies: [\""+dep+"\"]\n")
		writeFile(t, filepath.Join(host, "force-app/main/default/classes/NoticeTest.cls"), `@IsTest private class NoticeTest {
			static String read() { return System.Label.garden.Greeting; }
			@IsTest static void checkText() {
				System.assertEquals('Tea & coffee ', read());
				System.assertEquals('Goodbye', System.Label.garden.Closing);
			}
		}`)
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%t", mode, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				InvalidateRuntimeCaches()
				run := Run(loadTestIndex(t, host), Options{NoDiskCache: true, Parallelism: 1})
				if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
					t.Fatalf("package label: %+v, %s", got, firstRunProblem(run))
				}
			})
		}
	}
}
