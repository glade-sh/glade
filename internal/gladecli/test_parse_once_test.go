package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
)

// A run parses each class once, for the index, the line sizes and the
// Visualforce declarations.
func TestTestRunParsesEachClassOnce(t *testing.T) {
	defer apexast.SetVerifyShared(apexast.SetVerifyShared(false))
	root := t.TempDir()
	write := func(path, content string) { writeTestFile(t, filepath.Join(root, path), content) }
	const classes = "force-app/main/default/classes/"
	const meta = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`
	sources := map[string]string{
		"PanelController":     "public class PanelController {\n    public String getTitle() { return 'panel'; }\n}",
		"PanelControllerTest": "@IsTest\nprivate class PanelControllerTest {\n    @IsTest static void titled() {\n        System.assertEquals('panel', new PanelController().getTitle());\n    }\n}",
	}
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	for name, source := range sources {
		write(classes+name+".cls", source)
		write(classes+name+".cls-meta.xml", meta)
	}
	write("force-app/main/default/pages/Panel.page", `<apex:page controller="PanelController"><apex:outputText value="{!title}"/></apex:page>`)
	write("force-app/main/default/pages/Panel.page-meta.xml", `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><label>Panel</label></ApexPage>`)

	var mu sync.Mutex
	parses := map[string]int{}
	var previous func(string)
	previous = apexast.SetSourceObserver(func(source string) {
		mu.Lock()
		parses[source]++
		mu.Unlock()
		if previous != nil {
			previous(source)
		}
	})
	t.Cleanup(func() { apexast.SetSourceObserver(previous) })

	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"test", "--project", root, "--no-serve", "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout.String(), stderr.String())
	}
	mu.Lock()
	defer mu.Unlock()
	for name, source := range sources {
		if parses[source] != 1 {
			t.Errorf("%s was parsed %d times", name, parses[source])
		}
	}
}
