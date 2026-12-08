package visualforce

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// TestVisualforceAPIFloorNativeConformance checks deploy acceptance against
// native rows. Render markers come from supplemental anonymous Apex because
// Salesforce rejected getContent inside the test context.
func TestVisualforceAPIFloorNativeConformance(t *testing.T) {
	var table struct {
		Controller string `json:"controller"`
		Component  string `json:"component"`
		Page       string `json:"page"`
		Rows       []struct {
			API                string `json:"api"`
			ControllerAccepted bool   `json:"controllerAccepted"`
			ComponentAccepted  bool   `json:"componentAccepted"`
			PageAccepted       bool   `json:"pageAccepted"`
			RenderMarker       string `json:"anonymousRenderMarker"`
		} `json:"rows"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 20 {
		t.Fatalf("expected 20 native version rows, got %d", len(table.Rows))
	}
	for _, row := range table.Rows {
		t.Run(row.API, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			for _, item := range []struct{ folder, name, kind, body string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller},
				{"components", "VfFloorComponent.component", "ApexComponent", table.Component},
				{"pages", "VfFloorPage.page", "ApexPage", table.Page},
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
			var index Index
			if err == nil {
				index, err = LoadProject(p)
			}
			want := row.ControllerAccepted && row.ComponentAccepted && row.PageAccepted
			if (err == nil) != want {
				t.Fatalf("native bundle acceptance %t; Glade error: %v", want, err)
			}
			if !want || row.RenderMarker == "" {
				return
			}
			marker := floorNativeRenderMarker(t, p, index, row.API)
			if marker != row.RenderMarker {
				t.Fatalf("native render marker %q, Glade %q", row.RenderMarker, marker)
			}
		})
	}
}

func floorNativeRenderHTML(t *testing.T, p project.Project, index Index, api string, extension bool) string {
	t.Helper()
	machine := testRunner(t)
	class := vm.Class{Name: "VfFloorController", APIVersion: api, Access: "public", Fields: map[string]vm.Field{}, Methods: map[string]vm.Method{}}
	for _, getter := range []struct{ name, typ, body string }{
		{"getText", "String", `return '<b>A&B</b>';`},
		{"getNumber", "Integer", `return 2;`},
		{"act", "PageReference", `return null;`},
	} {
		program, err := vm.CompileAnonymousWithOptions(getter.body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		method := vm.Method{Name: class.Name + "." + getter.name, ClassName: class.Name, ReturnType: getter.typ, Access: "public", APIVersion: api, Program: program}
		class.Methods[strings.ToLower(getter.name)] = method
		if strings.HasPrefix(getter.name, "get") {
			property := strings.TrimPrefix(getter.name, "get")
			class.Fields[strings.ToLower(property)] = vm.Field{Name: property, Type: getter.typ, Access: "public", Getter: &method}
		}
	}
	if err := machine.RegisterClass(class); err != nil {
		t.Fatal(err)
	}
	if extension {
		program, err := vm.CompileAnonymous(`return 'extension-ok';`)
		if err != nil {
			t.Fatal(err)
		}
		constructor, err := vm.CompileAnonymous(`return;`)
		if err != nil {
			t.Fatal(err)
		}
		getter := vm.Method{Name: "VfFloorExtension.getExtensionText", ClassName: "VfFloorExtension", ReturnType: "String", Access: "public", APIVersion: api, Program: program}
		ext := vm.Class{Name: "VfFloorExtension", Access: "public", APIVersion: api, Fields: map[string]vm.Field{"extensiontext": {Name: "ExtensionText", Type: "String", Access: "public", Getter: &getter}}, Methods: map[string]vm.Method{"getextensiontext": getter}, Constructors: []vm.Method{{Name: "VfFloorExtension.<init>", ClassName: "VfFloorExtension", Access: "public", IsConstructor: true, Params: []vm.Param{{Name: "controller", Type: "VfFloorController"}}, APIVersion: api, Program: constructor}}}
		if err := machine.RegisterClass(ext); err != nil {
			t.Fatal(err)
		}
	}
	result, err := RenderPage(PageRenderRequest{Project: p, VFIndex: index, Machine: machine, PageName: "VfFloorPage"})
	if err != nil {
		t.Fatal(err)
	}
	return result.HTML
}

func floorNativeRenderMarker(t *testing.T, p project.Project, index Index, api string) string {
	t.Helper()
	html := floorNativeRenderHTML(t, p, index, api, false)
	return fmt.Sprintf("VFPROBE:%t:%t:%t", strings.Contains(html, ">3</div>"), strings.Contains(html, "&lt;b&gt;A&amp;B&lt;/b&gt;"), strings.Contains(html, "<b>A&B</b>"))
}

func TestVisualforceSLDSVersionNativeConformance(t *testing.T) {
	var table struct {
		Controller string `json:"controller"`
		Component  string `json:"component"`
		Page       string `json:"page"`
		SLDS       []struct {
			API         string `json:"api"`
			Value       string `json:"value"`
			Accepted    bool   `json:"accepted"`
			Diagnostics []struct {
				Problem string `json:"problem"`
			} `json:"diagnostics"`
		} `json:"slds"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.SLDS) != 9 {
		t.Fatalf("expected 9 native SLDS rows, got %d", len(table.SLDS))
	}
	for _, row := range table.SLDS {
		t.Run(row.API+"/"+row.Value, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			markup := strings.Replace(table.Page, `</apex:page>`, `<apex:slds lightningStyleMode="`+row.Value+`"/></apex:page>`, 1)
			for _, item := range []struct{ folder, name, kind, body, api string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller, "68.0"},
				{"components", "VfFloorComponent.component", "ApexComponent", table.Component, "50.0"},
				{"pages", "VfFloorPage.page", "ApexPage", markup, row.API},
			} {
				path := filepath.Join(base, item.folder, item.name)
				writeFile(t, path, item.body)
				extra := `<label>VF floor probe</label>`
				if item.kind == "ApexClass" {
					extra = `<status>Active</status>`
				}
				writeFile(t, path+"-meta.xml", `<`+item.kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+item.api+`</apiVersion>`+extra+`</`+item.kind+`>`)
			}
			p, err := project.Load(root)
			if err == nil {
				_, err = LoadProject(p)
			}
			if (err == nil) != row.Accepted {
				t.Fatalf("native acceptance %t; Glade error: %v", row.Accepted, err)
			}
			if !row.Accepted && len(row.Diagnostics) == 1 && err.Error() != row.Diagnostics[0].Problem {
				t.Fatalf("native diagnostic %q; Glade %q", row.Diagnostics[0].Problem, err.Error())
			}
		})
	}
}

func TestVisualforceAttributesNativeConformance(t *testing.T) {
	var table struct {
		Controller string `json:"controller"`
		Component  string `json:"component"`
		Page       string `json:"page"`
		Attributes []struct {
			Family       string `json:"family"`
			API          string `json:"api"`
			Value        string `json:"value"`
			Accepted     bool   `json:"accepted"`
			RenderMarker string `json:"renderMarker"`
		} `json:"attributes"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Attributes) != 18 {
		t.Fatalf("expected 18 native attribute rows, got %d", len(table.Attributes))
	}
	for _, row := range table.Attributes {
		t.Run(row.Family+"/"+row.API+"/"+row.Value, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			page, component := table.Page, table.Component
			pageAPI, componentAPI := row.API, "50.0"
			if row.Family == "component-escape" {
				pageAPI, componentAPI = "57.0", row.API
			}
			if row.Value != "omitted" {
				switch row.Family {
				case "csp":
					page = strings.Replace(page, `<apex:page `, `<apex:page cspHeader="`+row.Value+`" `, 1)
				case "page-escape":
					page = strings.Replace(page, `<apex:page `, `<apex:page shouldAlwaysEscapeExpressionLanguage="`+row.Value+`" `, 1)
				case "component-escape":
					component = strings.Replace(component, `<apex:component>`, `<apex:component shouldAlwaysEscapeExpressionLanguage="`+row.Value+`">`, 1)
				default:
					t.Fatalf("unknown family %q", row.Family)
				}
			}
			for _, item := range []struct{ folder, name, kind, body, api string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller, "68.0"},
				{"components", "VfFloorComponent.component", "ApexComponent", component, componentAPI},
				{"pages", "VfFloorPage.page", "ApexPage", page, pageAPI},
			} {
				path := filepath.Join(base, item.folder, item.name)
				writeFile(t, path, item.body)
				extra := `<label>VF floor probe</label>`
				if item.kind == "ApexClass" {
					extra = `<status>Active</status>`
				}
				writeFile(t, path+"-meta.xml", `<`+item.kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+item.api+`</apiVersion>`+extra+`</`+item.kind+`>`)
			}
			p, err := project.Load(root)
			var index Index
			if err == nil {
				index, err = LoadProject(p)
			}
			if (err == nil) != row.Accepted {
				t.Fatalf("native acceptance %t; Glade error: %v", row.Accepted, err)
			}
			if row.Accepted && row.RenderMarker != "" {
				marker := floorNativeRenderMarker(t, p, index, "68.0")
				if marker != row.RenderMarker {
					t.Fatalf("native render marker %q; Glade %q", row.RenderMarker, marker)
				}
			}
		})
	}
}

func TestVisualforceExtensionNativeConformance(t *testing.T) {
	var table struct {
		Controller      string `json:"controller"`
		Component       string `json:"component"`
		Page            string `json:"page"`
		ExtensionSource string `json:"extensionSource"`
		Extensions      []struct {
			API               string `json:"api"`
			ExtensionAccepted bool   `json:"extensionAccepted"`
			PageAccepted      bool   `json:"pageAccepted"`
			RenderMarker      string `json:"renderMarker"`
		} `json:"extensions"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Extensions) != 9 {
		t.Fatalf("expected 9 extension rows, got %d", len(table.Extensions))
	}
	for _, row := range table.Extensions {
		t.Run(row.API, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			page := strings.Replace(table.Page, `<apex:page controller="VfFloorController"`, `<apex:page controller="VfFloorController" extensions="VfFloorExtension"`, 1)
			page = strings.Replace(page, `</apex:page>`, `<div id="extension">{!extensionText}</div></apex:page>`, 1)
			for _, item := range []struct{ folder, name, kind, body, api string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller, "68.0"},
				{"classes", "VfFloorExtension.cls", "ApexClass", table.ExtensionSource, row.API},
				{"components", "VfFloorComponent.component", "ApexComponent", table.Component, "50.0"},
				{"pages", "VfFloorPage.page", "ApexPage", page, row.API},
			} {
				path := filepath.Join(base, item.folder, item.name)
				writeFile(t, path, item.body)
				extra := `<label>VF floor probe</label>`
				if item.kind == "ApexClass" {
					extra = `<status>Active</status>`
				}
				writeFile(t, path+"-meta.xml", `<`+item.kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+item.api+`</apiVersion>`+extra+`</`+item.kind+`>`)
			}
			p, err := project.Load(root)
			var index Index
			if err == nil {
				index, err = LoadProject(p)
			}
			accepted := row.ExtensionAccepted && row.PageAccepted
			if (err == nil) != accepted {
				t.Fatalf("native acceptance %t; Glade error: %v", accepted, err)
			}
			if accepted && row.RenderMarker != "" {
				html := floorNativeRenderHTML(t, p, index, row.API, true)
				marker := fmt.Sprintf("VFEXT:%t", strings.Contains(html, ">extension-ok</div>"))
				if marker != row.RenderMarker {
					t.Fatalf("native render marker %q; Glade %q", row.RenderMarker, marker)
				}
			}
		})
	}
}

func TestVisualforceExpressionEscapingNativeConformance(t *testing.T) {
	var table struct {
		Controller   string `json:"controller"`
		Component    string `json:"component"`
		Page         string `json:"page"`
		EscapeDetail []struct {
			Family       string `json:"family"`
			API          string `json:"api"`
			Value        string `json:"value"`
			Accepted     bool   `json:"accepted"`
			RenderMarker string `json:"renderMarker"`
		} `json:"escapeDetail"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.EscapeDetail) != 12 {
		t.Fatalf("expected 12 expression escape rows, got %d", len(table.EscapeDetail))
	}
	for _, row := range table.EscapeDetail {
		t.Run(row.Family+"/"+row.API+"/"+row.Value, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app", "main", "default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			page := strings.Replace(table.Page, `id="literal"`, `id="page-literal"`, 1)
			component := strings.Replace(table.Component, `id="literal"`, `id="component-literal"`, 1)
			pageAPI, componentAPI := row.API, "50.0"
			if row.Family == "component" {
				pageAPI, componentAPI = "50.0", row.API
			}
			if row.Value != "omitted" {
				if row.Family == "page" {
					page = strings.Replace(page, `<apex:page `, `<apex:page shouldAlwaysEscapeExpressionLanguage="`+row.Value+`" `, 1)
				}
				if row.Family == "component" {
					component = strings.Replace(component, `<apex:component>`, `<apex:component shouldAlwaysEscapeExpressionLanguage="`+row.Value+`">`, 1)
				}
			}
			for _, item := range []struct{ folder, name, kind, body, api string }{
				{"classes", "VfFloorController.cls", "ApexClass", table.Controller, "68.0"},
				{"components", "VfFloorComponent.component", "ApexComponent", component, componentAPI},
				{"pages", "VfFloorPage.page", "ApexPage", page, pageAPI},
			} {
				path := filepath.Join(base, item.folder, item.name)
				writeFile(t, path, item.body)
				extra := `<label>VF floor probe</label>`
				if item.kind == "ApexClass" {
					extra = `<status>Active</status>`
				}
				writeFile(t, path+"-meta.xml", `<`+item.kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+item.api+`</apiVersion>`+extra+`</`+item.kind+`>`)
			}
			p, err := project.Load(root)
			var index Index
			if err == nil {
				index, err = LoadProject(p)
			}
			if (err == nil) != row.Accepted {
				t.Fatalf("native acceptance %t; Glade error: %v", row.Accepted, err)
			}
			if row.Accepted && row.RenderMarker != "" {
				html := floorNativeRenderHTML(t, p, index, "68.0", false)
				marker := fmt.Sprintf("VFESC:%t:%t:%t:%t", strings.Contains(html, `id="page-literal">&lt;b&gt;A&amp;B&lt;/b&gt;`), strings.Contains(html, `id="page-literal"><b>A&B</b>`), strings.Contains(html, `id="component-literal">&lt;b&gt;A&amp;B&lt;/b&gt;`), strings.Contains(html, `id="component-literal"><b>A&B</b>`))
				if marker != row.RenderMarker {
					t.Fatalf("native render marker %q; Glade %q", row.RenderMarker, marker)
				}
			}
		})
	}
}

func TestVisualforceInputFieldPermissionNativeConformance(t *testing.T) {
	var table struct {
		InputField []struct {
			API         string `json:"api"`
			Value       string `json:"value"`
			Source      string `json:"source"`
			Accepted    bool   `json:"accepted"`
			Diagnostics []struct {
				Problem string `json:"problem"`
			} `json:"diagnostics"`
			RenderMarker string `json:"renderMarker"`
		} `json:"inputField49"`
	}
	data, err := os.ReadFile("testdata/api_floor_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.InputField) != 9 {
		t.Fatalf("expected 9 inputField rows, got %d", len(table.InputField))
	}
	for _, row := range table.InputField {
		t.Run(row.API+"/"+row.Value, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "force-app/main/default/pages/VfFloorPage.page")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			writeFile(t, path, row.Source)
			writeFile(t, path+"-meta.xml", `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+row.API+`</apiVersion><label>VF floor probe</label></ApexPage>`)
			p, err := project.Load(root)
			var index Index
			if err == nil {
				index, err = LoadProject(p)
			}
			if (err == nil) != row.Accepted {
				t.Fatalf("native acceptance %t; Glade error: %v", row.Accepted, err)
			}
			if !row.Accepted && len(row.Diagnostics) == 1 && err.Error() != row.Diagnostics[0].Problem {
				t.Fatalf("native diagnostic %q; Glade %q", row.Diagnostics[0].Problem, err.Error())
			}
			if row.Accepted && row.RenderMarker != "" {
				org := storage.NewOrgState()
				org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{"Name": {APIName: "Name", Label: "Account Name", Type: storage.FieldString}}}, Records: map[storage.ID]storage.Record{}}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				authorizeFieldRenderingFixture(t, &org, machine)
				authorizeFieldRenderingWriteFixture(t, &org)
				result, err := RenderPage(PageRenderRequest{Project: p, VFIndex: index, Org: &org, Machine: machine, PageName: "VfFloorPage"})
				if err != nil {
					t.Fatal(err)
				}
				marker := fmt.Sprintf("VFEDIT:%t:%t", strings.Contains(result.HTML, `type="text"`), strings.Contains(result.HTML, "<form"))
				if marker != row.RenderMarker {
					t.Fatalf("native render marker %q; Glade %q", row.RenderMarker, marker)
				}
			}
		})
	}
}
