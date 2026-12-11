package visualforce_test

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestGateNamedPrincipalUserRecordAccess(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_ura_principal_controls"
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*4 {
		t.Fatalf("expected 19 versions for 4 routes, got %d rows", len(rows)-1)
	}
	observe := read("observe.apex")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			name := fmt.Sprintf("OrioleGate%d", version)
			class := strings.ReplaceAll(strings.ReplaceAll(read("controller.cls.template"), "OrioleGateAPI", name), "OBSERVE_BODY", observe)
			page := strings.ReplaceAll(read("marker.page.template"), "OrioleGateAPI", name)
			write := func(path, source string) { writeDescribeHostFile(t, filepath.Join(root, path), source) }
			write("sfdx-project.json", fmt.Sprintf(`{"packageDirectories":[{"path":"force","default":true}],"sourceApiVersion":%q}`, api))
			write("force/main/default/classes/"+name+".cls", class)
			write("force/main/default/classes/"+name+".cls-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			write("force/main/default/pages/"+name+".page", page)
			write("force/main/default/pages/"+name+".page-meta.xml", "<ApexPage><apiVersion>"+api+"</apiVersion><label>"+name+"</label></ApexPage>")
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			sch, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			runtime, err := apextest.CompileProjectRuntimeForRequestWithSourceDigests(typesys.Build(p, sch), nil)
			if err != nil {
				t.Fatal(err)
			}
			routes := []struct{ name, source string }{
				{"anonymous", observe + "System.assert(false,'ORIOLE|'+String.join(parts,'|'));"},
				{"named", "System.assert(false,'ORIOLE|'+new " + name + "().getObservation());"},
				{"visualforce", "String rendered=new PageReference('/apex/" + name + "').getContent().toString(); String answer=rendered.substringBetween('ORIOLE_START','ORIOLE_END'); System.assert(false,'ORIOLE|'+answer);"},
				{"delete-control", read("delete-user.apex")},
			}
			for j, r := range routes {
				t.Run(r.name, func(t *testing.T) {
					i := 1 + (version-50)*4 + j
					row := rows[i]
					t.Logf("NATIVE named-principal internal/apextest/testdata/conformance/g2p_ura_principal_controls/org.tsv:%d %s %s", i+1, r.name, api)
					if len(row) != 5 || row[0] != api || row[1] != r.name || row[3] != "observed" {
						t.Fatalf("unexpected native row %d: %v", i+1, row)
					}
					org := storage.NewOrgState()
					org.APIVersion = api
					seed := storage.NewFixture()
					seed.Objects = []storage.FixtureObject{
						{Name: "Profile", Records: []storage.FixtureRecord{
							{ID: "00e000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("System Administrator")}},
							{ID: "00e000000000002", Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")}},
						}},
						{Name: "User", Records: []storage.FixtureRecord{
							{ID: "005000000000001", Fields: map[string]storage.Value{"LastName": storage.StringValue("GateOwner"), "IsActive": storage.BooleanValue(true), "UserType": storage.StringValue("Standard"), "ProfileId": storage.IDValue("00e000000000001")}},
							{ID: "005000000000002", Fields: map[string]storage.Value{"LastName": storage.StringValue("OrioleDormantPrincipal"), "IsActive": storage.BooleanValue(false), "UserType": storage.StringValue("Standard"), "ProfileId": storage.IDValue("00e000000000002")}},
						}},
						{Name: "Account", Records: []storage.FixtureRecord{{ID: "001000000000001", Fields: map[string]storage.Value{"Name": storage.StringValue("Oriole named access marker"), "OwnerId": storage.IDValue("005000000000001")}}}},
					}
					for _, object := range seed.Objects {
						storage.EnsureStandardObject(&org, object.Name)
					}
					if err := storage.ApplyFixture(&org, seed); err != nil {
						t.Fatal(err)
					}
					machine := vm.New(nil)
					machine.SetOrg(&org)
					_, owner, ok := storage.LookupRecordByID(org.Objects["User"].Records, "005000000000001")
					if !ok {
						t.Fatal("missing owner fixture")
					}
					machine.SetCurrentUser(owner)
					if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
						t.Fatal(err)
					}
					visualforce.SetVMRenderEnvironment(machine, p)
					defer visualforce.ClearVMRenderEnvironment(machine)
					program, err := vm.CompileAnonymousWithOptions(r.source, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					if err == nil {
						t.Fatal("missing native observation")
					}
					_, got, found := strings.Cut(err.Error(), "Assertion Failed: ORIOLE|")
					if !found || got != row[4] {
						t.Fatalf("native %q, Glade %s", row[4], err)
					}
				})
			}
		})
	}
}
