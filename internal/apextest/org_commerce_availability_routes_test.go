package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Native rows: org_commerce_family/versioned-org.tsv, small/org.tsv, org_commerce_version/org.tsv.
func TestOrgCommerceAvailabilityProjectRoutes(t *testing.T) {
	t.Run("versioned", runCommerceVersioned)
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range []struct {
			name, shape      string
			feature, setting bool
		}{
			{"plain", `{"edition":"Developer"}`, false, false},
			{"feature-only", `{"edition":"Developer","features":["OrderManagement"]}`, true, false},
			{"setting-only", `{"edition":"Developer","settings":{"orderManagementSettings":{"enableOrderManagement":true}}}`, false, true},
			{"enabled", `{"edition":"Developer","features":["OrderManagement"],"settings":{"orderManagementSettings":{"enableOrderManagement":true}}}`, true, true},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.shape)
				body := fmt.Sprintf(`Map<String,Boolean> expected=new Map<String,Boolean>{'BuyerGroup'=>%t,'CartItem'=>%t,'CartTax'=>%t,'PickTicket'=>%t,'PickTicketProduct'=>%t,'UserLocationAssignment'=>%t,'PaymentCredit'=>%t,'WebCartCredit'=>%t};for(String n:expected.keySet()){Boolean want=expected.get(n);System.assertEquals(want,Schema.getGlobalDescribe().containsKey(n),n);System.assertEquals(want,Type.forName('Schema.'+n)!=null,n);Boolean ok=true;try{Database.countQuery('SELECT COUNT() FROM '+n);}catch(System.QueryException e){ok=false;}System.assertEquals(want,ok,n);}System.assert(Schema.getGlobalDescribe().containsKey('Account'));`, tc.feature, tc.feature, tc.feature, tc.feature && tc.setting, tc.feature && tc.setting, tc.feature && tc.setting, tc.feature && api == "67.0", tc.feature && api == "67.0")
				runStandardFieldEvidenceRoutes(t, root, api, body)
			})
		}
	}
}

// Additional project routes for the captured alternate B2B and network shapes.
func TestOrgB2BAndCommunityAvailabilityProjectRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range []struct{ name, shape, body string }{
			{"b2b", `{"edition":"Developer","features":["B2BCommerce","Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"commerceSettings":{"commerceEnabled":true}}}`, fmt.Sprintf(`Map<String,Boolean> expected=new Map<String,Boolean>{'BuyerGroup'=>true,'CartItem'=>true,'CartTax'=>true,'PickTicket'=>false,'PaymentCredit'=>false,'WebCartCredit'=>%t};for(String n:expected.keySet()){Boolean want=expected.get(n);System.assertEquals(want,Schema.getGlobalDescribe().containsKey(n),n);System.assertEquals(want,Type.forName('Schema.'+n)!=null,n);}`, api == "67.0")},
			{"community", `{"edition":"Developer","settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`, `for(String n:new List<String>{'AccountBrand','DelegatedAccount','NetworkActivityAudit','NetworkUserHistoryRecent'}){System.assert(Schema.getGlobalDescribe().containsKey(n),n);System.assert(Type.forName('Schema.'+n)!=null,n);}`},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.shape)
				runStandardFieldEvidenceRoutes(t, root, api, tc.body)
			})
		}
	}
}

// Replay one native availability triple per object at each caller API, scratch
// shape, and execution route. Keep each transaction below the native query limit.
func runCommerceVersioned(t *testing.T) {
	t.Helper()
	const fixture = "testdata/conformance/org_commerce_family"
	legacy, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var objects []string
	for _, line := range strings.Split(strings.TrimSpace(string(legacy)), "\n")[1:] {
		object, _, ok := strings.Cut(line, "\t")
		if !ok || object == "" {
			t.Fatalf("invalid legacy Commerce row %q", line)
		}
		objects = append(objects, object)
	}
	raw, err := os.ReadFile(filepath.Join(fixture, "versioned.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if lines[0] != "api\tshape\troute\tobject\tobservation" || len(lines)-1 != 19*2*2*len(objects) {
		t.Fatal("incomplete versioned Commerce observations")
	}
	type key struct{ api, shape, route, object string }
	observed := map[key]string{}
	for _, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 5 {
			t.Fatal("invalid versioned Commerce row")
		}
		k := key{fields[0], fields[1], fields[2], fields[3]}
		bits := fields[4]
		if observed[k] != "" || len(bits) != 3 || !strings.ContainsRune("01", rune(bits[0])) ||
			!strings.ContainsRune("01", rune(bits[1])) || !strings.ContainsRune("1QE", rune(bits[2])) {
			t.Fatalf("invalid or duplicate Commerce observation for %+v", k)
		}
		observed[k] = bits
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, shape := range []string{"plain", "feature"} {
			t.Run(api+"/"+shape, func(t *testing.T) {
				root := t.TempDir()
				definition := "plain.json"
				if shape == "feature" {
					definition = "feature-only.json"
				}
				scratch, err := os.ReadFile(filepath.Join(fixture, "shapes", definition))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratch))
				writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"sourceApiVersion\":\""+api+"\",\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}]}")
				var classes, anonymous []string
				for offset := 0; offset < len(objects); offset += 40 {
					batch := objects[offset:min(offset+40, len(objects))]
					for _, route := range []string{"anonymous", "istest"} {
						var expected []string
						for _, object := range batch {
							k := key{api, shape, route, object}
							bits, ok := observed[k]
							if !ok {
								t.Fatalf("missing native Commerce observation for %+v", k)
							}
							expected = append(expected, conformanceApexString(object)+"=>"+conformanceApexString(bits))
						}
						body := "Map<String,String> expected=new Map<String,String>{" + strings.Join(expected, ",") + "};" +
							"Map<String,Schema.SObjectType> gd=Schema.getGlobalDescribe();" +
							"for(String n:expected.keySet()){String bits=gd.containsKey(n)?'1':'0';bits+=Type.forName('Schema.'+n)!=null?'1':'0';" +
							"String context=n;try{Database.countQuery('SELECT COUNT() FROM '+n);bits+='1';}catch(Exception e){context+=' '+e.getTypeName()+' '+e.getMessage();bits+=e.getTypeName()=='System.QueryException'?'Q':'E';}System.assertEquals(expected.get(n),bits,context);}"
						if route == "anonymous" {
							anonymous = append(anonymous, body)
						} else {
							name := fmt.Sprintf("CommerceVersioned%dTest", offset)
							path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
							writeFile(t, path, "@IsTest private class "+name+" { @IsTest static void observe(){"+body+"} }")
							writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
							classes = append(classes, name)
						}
					}
				}
				index := loadTestIndex(t, root)
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				for _, body := range anonymous {
					if diagnostics := sema.AnalyzeAnonymous(index, body, api); diagnostics.HasErrors() {
						t.Fatal(diagnostics.Diagnostics)
					}
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err = runner.execute(program); err != nil {
						t.Fatal(err)
					}
				}
				report := Run(index, Options{SelectedClasses: classes, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				summary := report.Summary()
				if summary.Total != len(classes) || summary.Passed != len(classes) {
					t.Fatalf("named availability rows at %s/%s: %+v", api, shape, report.Suites)
				}
			})
		}
	}
}
