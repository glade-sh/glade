package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
)

// Run the owned native static-selection and member-access classes locally.
func TestCase174ReviewStaticProject(t *testing.T) {
	const fixture = "testdata/conformance/case174_review_capture"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			members := map[string]bool{}
			for _, row := range rows {
				if row["source_api"] == version && row["route"] == "istest" {
					if row["outcome"] != "ok" || row["value"] != "-" {
						t.Fatalf("native %s %s: %s %s", row["case"], row["subject"], row["outcome"], row["value"])
					}
					members[row["case"]+"/"+row["subject"]] = true
				}
			}
			if len(members) != 10 {
				t.Fatalf("native class has %d distinct captured members, want 10", len(members))
			}
			root := t.TempDir()
			class := fmt.Sprintf("Case174Review%d", api)
			template := "Case174Review62"
			if api == 67 {
				template = class
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, version))
			src, err := os.ReadFile(filepath.Join(fixture, "project/force-app/main/default/classes", template+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), strings.ReplaceAll(string(src), template, class))
			writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native class accepted: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = version
			for _, name := range []string{"Account", "Lead", "Campaign", "Contract", "Asset", "Product2", "Pricebook2", "Order", "OpportunityLineItem", "Opportunity"} {
				storage.EnsureStandardObject(&org, name)
			}
			base := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			cases := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "check"})
			if len(cases) != 1 {
				t.Fatalf("discovered %d methods", len(cases))
			}
			methods, methodErrors := compileTestMethodsForIndex(&index, cases)
			programs, programErrors := compileTestInvokePrograms(cases)
			key := testCaseKey(cases[0])
			if methodErrors[key] != nil || programErrors[key] != nil {
				t.Fatalf("compile %v %v", methodErrors[key], programErrors[key])
			}
			machine := base.newMachine()
			machine.EnableTestContext()
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.ExecuteInClass(programs[key], cases[0].ClassName); err != nil {
				t.Fatal(err)
			}
		})
	}
}
