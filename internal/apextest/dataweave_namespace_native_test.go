package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	dataWeaveNamespaceOwner = `global class GladeWeaveVisibilityOwner {
		global static String inside() {
			return DataWeave.Script.createScript('gladeProbePrivate').execute(new Map<String,Object>()).getValueAsString()
				+ ':' + new DataWeaveScriptResource.gladeProbePrivate().execute(new Map<String,Object>()).getValueAsString();
		}
	}`
	dataWeaveNamespaceConsumer = `@IsTest private class DataWeaveSubscriberTest {
		@IsTest static void loadsOnlyVisiblePackageResources() {
			System.assertEquals('private:private', provider.GladeWeaveVisibilityOwner.inside());
			DataWeave.Script dynamicScript = DataWeave.Script.createScript('provider', 'gladeProbeVisible');
			DataWeave.Script generatedScript = new provider.DataWeaveScriptResource.gladeProbeVisible();
			System.assertEquals('exported', dynamicScript.execute(new Map<String,Object>()).getValueAsString());
			System.assertEquals('exported', generatedScript.execute(new Map<String,Object>()).getValueAsString());
			assertMissing('provider', 'gladeProbePrivate');
			assertMissing(null, 'gladeProbeVisible');
		}

		private static void assertMissing(String scriptNamespace, String scriptName) {
			try {
				DataWeave.Script.createScript(scriptNamespace, scriptName);
				System.assert(false, 'The script should be invisible from the subscriber.');
			} catch (NoDataFoundException ex) {
				System.assertEquals('Could not find DataWeave script ' + scriptName, ex.getMessage());
			}
		}
	}`
)

func TestDataWeaveResourceNamespaceCompile(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := dataWeaveNamespaceProject(t, api, "PrivateResourceConsumer", `public class PrivateResourceConsumer {
				public static DataWeave.Script loadScript() {
					return new provider.DataWeaveScriptResource.gladeProbePrivate();
				}
			}`)
			errs := subscriberErrors(sema.Analyze(index).Diagnostics)
			want := "Type is not visible: provider.DataWeaveScriptResource.gladeProbePrivate"
			if !slices.Equal(errs, []string{want}) {
				t.Fatalf("compile errors = %q, want %q", errs, want)
			}
		})
	}
}

func TestRunDataWeaveResourceNamespaceVisibility(t *testing.T) {
	home := os.Getenv("GLADE_DATAWEAVE_APEX_TEST_HOME")
	if home == "" {
		t.Skip("requires explicitly installed DataWeave toolchain")
	}
	t.Setenv("GLADE_HOME", home)
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := dataWeaveNamespaceProject(t, api, "DataWeaveSubscriberTest", dataWeaveNamespaceConsumer)
			run := Run(index, Options{})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				payload, _ := json.Marshal(run)
				t.Fatalf("packaged DataWeave visibility: %s", payload)
			}
		})
	}
}

func dataWeaveNamespaceProject(t *testing.T, api, consumer, source string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	provider, subscriber := filepath.Join(root, "provider"), filepath.Join(root, "subscriber")
	const layout = "force-app/main/default"
	const projectConfig = `{"namespace":%q,"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`
	writeFile(t, filepath.Join(provider, "sfdx-project.json"), fmt.Sprintf(projectConfig, "provider", "68.0"))
	writeFile(t, filepath.Join(subscriber, "sfdx-project.json"), fmt.Sprintf(projectConfig, "", api))
	writeFile(t, filepath.Join(subscriber, "glade.yml"), "project:\n  managedPackageDependencies: [\"provider:../provider\"]\n")

	writeClass := func(root, name, body, version string) {
		path := filepath.Join(root, layout, "classes", name+".cls")
		const metadata = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", fmt.Sprintf(metadata, version))
	}
	writeClass(provider, "GladeWeaveVisibilityOwner", dataWeaveNamespaceOwner, "68.0")
	writeClass(subscriber, consumer, source, api)
	for _, script := range []struct {
		name, value string
		isGlobal    bool
	}{
		{name: "gladeProbeVisible", value: "exported", isGlobal: true},
		{name: "gladeProbePrivate", value: "private"},
	} {
		path := filepath.Join(provider, layout, "dw", script.name+".dwl")
		const metadata = `<DataWeaveResource xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><isGlobal>%t</isGlobal></DataWeaveResource>`
		writeFile(t, path, fmt.Sprintf("%%dw 2.0\noutput text/plain\n---\n%q\n", script.value))
		writeFile(t, path+"-meta.xml", fmt.Sprintf(metadata, script.isGlobal))
	}
	return loadTestIndex(t, subscriber)
}
