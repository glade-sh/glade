package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Each factory executes the construction at its own saved API. Both replay
// routes compare the field and the block separately against the native rows.
func TestHierarchyOrgDefaultsInitializerNativeConformance(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "objects/Prefs__c/Prefs__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><customSettingsType>Hierarchy</customSettingsType><label>Prefs</label><visibility>Public</visibility></CustomObject>`)
	writeClass := func(name, api, source string) {
		path := filepath.Join(base, "classes", name+".cls")
		writeFile(t, path, source)
		if api == "20.0" {
			api = "v20.0"
		}
		writeFile(t, path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	const fields = `public Boolean fieldNull = Prefs__c.getOrgDefaults() == null;
		public Boolean blockNull;
		{ blockNull = Prefs__c.getOrgDefaults() == null; }`
	const parentFields = `public Boolean parentFieldNull = Prefs__c.getOrgDefaults() == null;
		public Boolean parentBlockNull;
		{ parentBlockNull = Prefs__c.getOrgDefaults() == null; }`
	f, err := os.Open(filepath.Join("testdata", "conformance", "custom_setting_org_defaults", "saved_bodies", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	// Group observations from the same construction into a single factory.
	type probe struct {
		caller, parent, child, mode string
	}
	var probes []probe
	checks := map[probe]map[string]string{}
	for _, row := range rows[1:] {
		saved, caller, route, shape, expected := row[0], row[1], row[2], row[3], row[4]
		p := probe{caller: caller, child: saved, mode: "new"}
		var field string
		switch shape {
		case "instance_field":
			field = "fieldNull"
		case "instance_block":
			field = "blockNull"
		default:
			// Inherited rows encode the construction route and both class APIs.
			parts := strings.Split(shape, "_")
			if len(parts) != 4 || !strings.HasPrefix(parts[1], "base") || !strings.HasPrefix(parts[2], "child") {
				continue
			}
			p.mode = parts[0]
			p.parent = strings.TrimPrefix(parts[1], "base") + ".0"
			p.child = strings.TrimPrefix(parts[2], "child") + ".0"
			field = parts[3]
		}
		if checks[p] == nil {
			probes = append(probes, p)
			checks[p] = make(map[string]string)
		}
		checks[p][route] += fmt.Sprintf("System.assertEquals(%s, obj.%s, '%s caller %s saved %s');\n", expected, field, shape, caller, saved)
	}
	if len(probes) == 0 {
		t.Fatal("missing native initializer observations")
	}
	var anonymous, test strings.Builder
	for i, p := range probes {
		class := fmt.Sprintf("InitProbe%d", i)
		extends := ""
		chained := p.mode == "this" || p.mode == "superArgs"
		if p.parent != "" {
			parent := fmt.Sprintf("InitParent%d", i)
			members := parentFields
			if chained {
				members += " public " + parent + "(Integer n) {}"
			}
			writeClass(parent, p.parent, "public virtual class "+parent+" {"+members+"}")
			extends = " extends " + parent
		}
		childFields := fields
		if strings.HasSuffix(p.mode, "Empty") {
			childFields = ""
		}
		if chained {
			childFields += " public " + class + "() { this(1); } public " + class + "(Integer n) { super(n); }"
		}
		writeClass(class, p.child, "public class "+class+extends+" {"+childFields+"}")
		expr := "new " + class + "()"
		if p.mode == "superArgs" {
			expr = "new " + class + "(1)"
		}
		if strings.HasPrefix(p.mode, "reflect") {
			expr = "(" + class + ") Type.forName('" + class + "').newInstance()"
		}
		factory := fmt.Sprintf("InitFactory%d", i)
		construct := fmt.Sprintf("%s obj = %s;\n", class, expr)
		if checks[p]["anonymous"] == "" || checks[p]["isTest"] == "" {
			t.Fatalf("missing native route for %+v", p)
		}
		writeClass(factory, p.caller, "public class "+factory+" { public static void anonProbe() {"+construct+checks[p]["anonymous"]+"} public static void testProbe() {"+construct+checks[p]["isTest"]+"} }")
		fmt.Fprintf(&anonymous, "%s.anonProbe();\n", factory)
		fmt.Fprintf(&test, "%s.testProbe();\n", factory)
	}
	writeClass("InitProbeTest", "67.0", "@IsTest private class InitProbeTest { @IsTest static void cases() {"+test.String()+"} }")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema)
	t.Run("anonymous", func(t *testing.T) {
		org := orgFromIndex(index)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		program, err := vm.CompileAnonymousWithOptions(anonymous.String(), vm.CompileOptions{APIVersion: "67.0"})
		if err != nil {
			t.Fatal(err)
		}
		_, err = runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
		if err != nil {
			t.Fatal(err)
		}
	})
	t.Run("isTest", func(t *testing.T) {
		run := Run(index, Options{SelectedClasses: []string{"InitProbeTest"}, BuildArtifacts: &artifacts, SourceDigests: artifacts.SourceDigests, NoDiskCache: true})
		if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						t.Log(c.Problem.Message)
					}
				}
			}
			t.Fatalf("initializer replay: %+v", got)
		}
	})
}
