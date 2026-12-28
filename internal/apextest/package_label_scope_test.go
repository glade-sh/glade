package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/vm"
)

func labelSubscriber(t *testing.T, dependency, body string) (host, provider string) {
	t.Helper()
	root := t.TempDir()
	host, provider = filepath.Join(root, "subscriber"), filepath.Join(root, "provider")
	const manifest = `"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`
	writeFile(t, filepath.Join(provider, "sfdx-project.json"), `{"namespace":"garden",`+manifest)
	writeFile(t, filepath.Join(host, "sfdx-project.json"), "{"+manifest)
	writeFile(t, filepath.Join(host, "glade.yml"), "project:\n  managedPackageDependencies: [\"garden:"+dependency+":1.0\"]\n")
	writeFile(t, filepath.Join(host, "force-app/main/default/classes/NoticeTest.cls"), "@IsTest private class NoticeTest {"+body+"}")
	return host, provider
}

func writeNoticeLabel(t *testing.T, root, language, text string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "force-app/main/default/labels/CustomLabels.labels-meta.xml"),
		`<CustomLabels><labels><fullName>MissingLabel</fullName><language>`+language+`</language><protected>false</protected><value>`+text+`</value></labels></CustomLabels>`)
}

func buildNoticePackage(t *testing.T, provider string) {
	t.Helper()
	p, err := project.Load(provider)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := packageartifact.Build("garden", "1.0", p, schema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := packageartifact.WriteJSON(filepath.Join(provider, "../garden.json"), artifact); err != nil {
		t.Fatal(err)
	}
}

// label_translation_empty/org.tsv:4-5. Installing an offline dependency
// must leave the subscriber's missing translation unchanged.
func TestPackageLabelLocalFallback(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	for _, dep := range []string{"artifact:../garden.json", "../provider"} {
		host, provider := labelSubscriber(t, dep, `
			@IsTest static void localValue() {
				System.assertEquals('Master missing', System.Label.get('', 'MissingLabel', 'fr'));
			}
			@IsTest static void localExists() {
				System.assertEquals(false, System.Label.translationExists('', 'MissingLabel', 'fr'));
			}
			@IsTest static void qualified() {
				System.assertEquals('Package', System.Label.get('garden', 'MissingLabel', 'fr'));
				System.assertEquals(true, System.Label.translationExists('garden', 'MissingLabel', 'fr'));
			}`)
		writeNoticeLabel(t, host, "en_US", "Master missing")
		writeNoticeLabel(t, provider, "fr", "Package")
		buildNoticePackage(t, provider)
		for _, bound := range []bool{false, true} {
			for _, method := range []string{"localValue", "localExists", "qualified"} {
				t.Run(fmt.Sprintf("artifact=%t/bound=%t/%s", dep != "../provider", bound, method), func(t *testing.T) {
					defer vm.SetBoundTier(bound)()
					run := Run(loadTestIndex(t, host), Options{SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
						t.Errorf("%+v, %s", got, firstRunProblem(run))
					}
				})
			}
		}
	}
}

// Both runs use the same class, dependency path, version and label count.
func TestPackageLabelRebuild(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	for _, dep := range []string{"artifact:../garden.json", "../provider"} {
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("artifact=%t/bound=%t", dep != "../provider", bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				host, provider := labelSubscriber(t, dep, `
					@IsTest static void beforeEdit() { System.assertEquals('Green', System.Label.garden.MissingLabel); }
					@IsTest static void afterEdit() { System.assertEquals('Amber', System.Label.garden.MissingLabel); }`)
				for i, text := range []string{"Green", "Amber"} {
					writeNoticeLabel(t, provider, "en_US", text)
					if dep != "../provider" {
						buildNoticePackage(t, provider)
					}
					method := []string{"beforeEdit", "afterEdit"}[i]
					run := Run(loadTestIndex(t, host), Options{SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
						t.Fatalf("%s: %+v, %s", method, got, firstRunProblem(run))
					}
				}
			})
		}
	}
}
