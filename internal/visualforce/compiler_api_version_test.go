package visualforce

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestPageAPIFeatureIgnoresLiteralCDATA(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Literal.page")
	writeFile(t, path+"-meta.xml", `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>64.0</apiVersion><label>Literal</label></ApexPage>`)
	writeFile(t, path, `<apex:page><![CDATA[> <apex:slds lightningStyleMode="SLDS1"/>]]></apex:page>`)

	if _, err := ParsePageFile(path); err != nil {
		t.Fatalf("ParsePageFile with a literal SLDS tag in CDATA: %v", err)
	}
}

func TestPageAPIFeatureIgnoresLiteralProcessingInstruction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Literal.page")
	writeFile(t, path+"-meta.xml", `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>64.0</apiVersion><label>Literal</label></ApexPage>`)
	writeFile(t, path, `<apex:page><script><?probe > <apex:slds lightningStyleMode="SLDS1"/> ?></script></apex:page>`)

	if _, err := ParsePageFile(path); err != nil {
		t.Fatalf("ParsePageFile with a raw script instruction: %v", err)
	}
}

func TestPageAPIFeatureDiagnosticSourcePosition(t *testing.T) {
	for _, tc := range []struct {
		name, api, source, diagnostic string
		line, column                  int
	}{
		{
			name: "SLDS after comment",
			api:  "64.0",
			source: `<apex:page>
<!-- <apex:slds/> -->
<apex:slds lightningStyleMode="SLDS1"/>
</apex:page>`,
			diagnostic: "Attribute 'lightningStyleMode' on component <apex:slds> requires API version 65 or higher",
			line:       3,
			column:     40,
		},
		{
			name: "SLDS after literal SLDS",
			api:  "64.0",
			source: `<apex:page>
<![CDATA[> <apex:slds lightningStyleMode="SLDS1"/>]]>
<apex:slds lightningStyleMode="SLDS1"/>
</apex:page>`,
			diagnostic: "Attribute 'lightningStyleMode' on component <apex:slds> requires API version 65 or higher",
			line:       3,
			column:     40,
		},
		{
			name: "SLDS after processing instruction",
			api:  "64.0",
			source: `<apex:page>
<?probe > literal ?>
<apex:slds lightningStyleMode="SLDS1"/>
</apex:page>`,
			diagnostic: "Attribute 'lightningStyleMode' on component <apex:slds> requires API version 65 or higher",
			line:       3,
			column:     40,
		},
		{
			name:       "SLDS after quoted expression",
			api:        "64.0",
			source:     `<apex:page><apex:outputText value="{!"a>b"}"/><apex:slds lightningStyleMode="SLDS1"/></apex:page>`,
			diagnostic: "Attribute 'lightningStyleMode' on component <apex:slds> requires API version 65 or higher",
			line:       1,
			column:     86,
		},
		{
			name: "inputField after comment",
			api:  "48.0",
			source: `<apex:page standardController="Account">
  <apex:form>
    <!-- <apex:inputField/> -->
    <apex:inputField ignoreEditPermissionForRendering="true" value="{!Account.Name}"/>
  </apex:form>
</apex:page>`,
			diagnostic: "Attribute 'ignoreEditPermissionForRendering' on component <apex:inputField> requires API version 49 or higher",
			line:       4,
			column:     87,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "VersionGate.page")
			writeFile(t, path, tc.source)
			writeFile(t, path+"-meta.xml", `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+tc.api+`</apiVersion><label>Version gate</label></ApexPage>`)

			_, err := ParsePageFile(path)
			want := fmt.Sprintf("%s in VersionGate at line %d column %d", tc.diagnostic, tc.line, tc.column)
			if err == nil || err.Error() != want {
				t.Fatalf("ParsePageFile error = %v, want %q", err, want)
			}
		})
	}
}

func TestPageNamesRejectsExplicitIncludeOfAPIFeatureRejectedPage(t *testing.T) {
	for _, tc := range []struct {
		name, childAPI, parentAPI, child, featureError string
	}{
		{
			name: "SLDS", childAPI: "64.0", parentAPI: "65.0",
			child:        `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`,
			featureError: "requires API version 65 or higher",
		},
		{
			name: "inputField", childAPI: "48.0", parentAPI: "49.0",
			child:        `<apex:page standardController="Account"><apex:form><apex:inputField value="{!Account.Name}" ignoreEditPermissionForRendering="true"/></apex:form></apex:page>`,
			featureError: "requires API version 49 or higher",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			child := filepath.Join(root, "Child.page")
			parent := filepath.Join(root, "Parent.page")
			rooted := filepath.Join(root, "Rooted.page")
			sibling := filepath.Join(root, "Sibling.page")
			writeFile(t, child, tc.child)
			writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>`+tc.childAPI+`</apiVersion></ApexPage>`)
			writeFile(t, parent, `<apex:page><apex:include pageName="Child"/></apex:page>`)
			writeFile(t, parent+"-meta.xml", `<ApexPage><apiVersion>`+tc.parentAPI+`</apiVersion></ApexPage>`)
			writeFile(t, rooted, `<apex:page><apex:include pageName="/apex/Child"/></apex:page>`)
			writeFile(t, rooted+"-meta.xml", `<ApexPage><apiVersion>`+tc.parentAPI+`</apiVersion></ApexPage>`)
			writeFile(t, sibling, `<apex:page>Sibling</apex:page>`)
			p := project.Project{Root: root, VisualforcePageFiles: []string{child, parent, rooted, sibling}}

			// The cold deployment rows in visualforce-api-floor/org.tsv
			// reject the child and report the parent include as missing.
			names, rejected := PageNamesWithDiagnostics(p, nil)
			if !slices.Equal(names, []string{"Sibling"}) || len(rejected) != 3 {
				t.Fatalf("registered %v, rejected %v, want only Sibling and three rejections", names, rejected)
			}
			if rejected[0].File != child || !strings.Contains(rejected[0].Message, tc.featureError) ||
				rejected[1].File != parent || rejected[1].Message != "Unknown page Child referenced by attribute pageName in <apex:include> in Parent at line 1 column 44" ||
				rejected[2].File != rooted || rejected[2].Message != "Page Child does not exist in Rooted at line 1 column 50" {
				t.Fatalf("rejections = %v, want child API gate and two parent include errors", rejected)
			}

			writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>`+tc.parentAPI+`</apiVersion></ApexPage>`)
			names, rejected = PageNamesWithDiagnostics(p, nil)
			if !slices.Equal(names, []string{"Child", "Parent", "Rooted", "Sibling"}) || len(rejected) != 0 {
				t.Fatalf("registered %v, rejected %v after raising child API version", names, rejected)
			}
		})
	}
}

func TestPageNamesRejectsTransitiveIncludeOfAPIFeatureRejectedPage(t *testing.T) {
	root := t.TempDir()
	pages := map[string]string{
		"Top":     `<apex:page><apex:include pageName="Parent"/></apex:page>`,
		"Parent":  `<apex:page><apex:include pageName="Child"/></apex:page>`,
		"Child":   `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`,
		"Sibling": `<apex:page>Sibling</apex:page>`,
	}
	p := project.Project{Root: root, SourceAPIVersion: "65.0"}
	for _, name := range []string{"Top", "Parent", "Child", "Sibling"} {
		path := filepath.Join(root, name+".page")
		writeFile(t, path, pages[name])
		p.VisualforcePageFiles = append(p.VisualforcePageFiles, path)
	}
	childMeta := filepath.Join(root, "Child.page-meta.xml")
	writeFile(t, childMeta, `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)

	names, rejected := PageNamesWithDiagnostics(p, nil)
	if !slices.Equal(names, []string{"Sibling"}) || len(rejected) != 3 {
		t.Fatalf("registered %v, rejected %v, want only Sibling and three rejections", names, rejected)
	}
	want := map[string]string{
		"Child.page":  "requires API version 65 or higher",
		"Parent.page": "Unknown page Child referenced by attribute pageName in <apex:include> in Parent at line 1 column 44",
		"Top.page":    "Unknown page Parent referenced by attribute pageName in <apex:include> in Top at line 1 column 45",
	}
	for _, rejection := range rejected {
		name := filepath.Base(rejection.File)
		if message, ok := want[name]; !ok || !strings.Contains(rejection.Message, message) {
			t.Errorf("unexpected rejection: %v", rejection)
		}
		delete(want, name)
	}

	writeFile(t, childMeta, `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	names, rejected = PageNamesWithDiagnostics(p, nil)
	if !slices.Equal(names, []string{"Child", "Parent", "Sibling", "Top"}) || len(rejected) != 0 {
		t.Fatalf("registered %v, rejected %v after raising child API version", names, rejected)
	}
}
