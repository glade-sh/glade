package visualforce

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestVisualforceEscapeContextsNativeConformance(t *testing.T) {
	var table struct {
		Controller string `json:"controller"`
		Component  string `json:"component"`
		Page       string `json:"page"`
		Addition   string `json:"escapeContextPageAddition"`
		Rows       []struct {
			API    string `json:"api"`
			Value  string `json:"value"`
			Marker string `json:"marker"`
		} `json:"escapeContexts"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 6 {
		t.Fatalf("expected six captured rows, got %d", len(table.Rows))
	}
	for _, row := range table.Rows {
		t.Run(row.API+"/"+row.Value, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			attr := ""
			if row.Value != "omitted" {
				attr = ` shouldAlwaysEscapeExpressionLanguage="` + row.Value + `"`
			}
			page := strings.Replace(table.Page, `<apex:page `, `<apex:page`+attr+` `, 1)
			page = strings.Replace(page, `</apex:page>`, table.Addition+`</apex:page>`, 1)
			component := strings.Replace(table.Component, `<apex:component>`, `<apex:component`+attr+`>`, 1)
			for _, item := range []struct{ folder, name, kind, body string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller},
				{"components", "VfFloorComponent.component", "ApexComponent", component},
				{"pages", "VfFloorPage.page", "ApexPage", page},
			} {
				path := filepath.Join(base, item.folder, item.name)
				writeFile(t, path, item.body)
				extra := `<label>VF floor probe</label>`
				if item.kind == "ApexClass" {
					extra = `<status>Active</status>`
				}
				writeFile(t, path+"-meta.xml", `<`+item.kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+row.API+`</apiVersion>`+extra+`</`+item.kind+`>`)
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			index, err := LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			html := floorNativeRenderHTML(t, p, index, row.API, false)
			marker := fmt.Sprintf("VFESC:%t:%t:%t:%t", strings.Contains(html, `id="vfAttr" title="&lt;b&gt;A&amp;B&lt;/b&gt;"`), strings.Contains(html, `id="vfAttr" title="<b>A&B</b>"`), strings.Contains(html, `var vfProbe = '&lt;b&gt;A&amp;B&lt;/b&gt;'`), strings.Contains(html, `var vfProbe = '<b>A&B</b>'`))
			if marker != row.Marker {
				t.Fatalf("native marker %s; Glade %s", row.Marker, marker)
			}
		})
	}
}
