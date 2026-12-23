package visualforce

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// writeStandardControllerProject writes one custom object and pages that use
// it as their standard controller. With missing set, one more page names an
// object that does not exist.
func writeStandardControllerProject(t *testing.T, pages int, missing bool) project.Project {
	t.Helper()
	root := t.TempDir()
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sfdx-project.json", `{"sourceApiVersion": "62.0", "packageDirectories": [{"path": "force-app", "default": true}]}`)
	const dir = "force-app/main/default/"
	write(dir+"objects/Work__c/Work__c.object-meta.xml", `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Work</label><pluralLabel>Work</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	page := func(name, controller string) {
		write(dir+"pages/"+name+".page", fmt.Sprintf(`<apex:page standardController="%s">text</apex:page>`, controller))
		write(dir+"pages/"+name+".page-meta.xml", fmt.Sprintf(`<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><label>%s</label></ApexPage>`, name))
	}
	for i := range pages {
		page(fmt.Sprintf("WorkPage%d", i), "Work__c")
	}
	if missing {
		page("MissingPage", "Missing__c")
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A page with a custom standard controller needs to know that the object
// exists. Learning that must read the project's object metadata once, not once
// for every such page, on the registration path and on a direct load.
func TestStandardControllerPagesReadSchemaOnce(t *testing.T) {
	for _, pages := range []int{4, 8} {
		for _, missing := range []bool{false, true} {
			p := writeStandardControllerProject(t, pages, missing)
			before := standardControllerSchemaLoads.Load()
			names, rejected := PageNamesWithDiagnostics(p, nil)
			if wantRejected := map[bool]int{true: 1}[missing]; len(names) != pages || len(rejected) != wantRejected {
				t.Fatalf("pages=%d missing=%v: got %d names and %d rejections: %v", pages, missing, len(names), len(rejected), rejected)
			}
			if missing && rejected[0].Message != "Missing__c does not exist" {
				t.Errorf("rejection = %q", rejected[0].Message)
			}
			if loads := standardControllerSchemaLoads.Load() - before; loads != 1 {
				t.Errorf("pages=%d missing=%v: registration read the schema %d times", pages, missing, loads)
			}
		}
		p := writeStandardControllerProject(t, pages, false)
		before := standardControllerSchemaLoads.Load()
		if _, err := LoadProject(p); err != nil {
			t.Fatal(err)
		}
		if loads := standardControllerSchemaLoads.Load() - before; loads != 1 {
			t.Errorf("pages=%d: a direct load read the schema %d times", pages, loads)
		}
	}
}
