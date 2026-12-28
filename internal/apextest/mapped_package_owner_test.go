package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE installed enum owner testdata/conformance/g2p_receiver/org.tsv:40-58 tooling 50.0-68.0
// The package name maps to a bare source tree. A separate missing dependency
// must not hide the installed owner or turn its nested enum into an error.
func TestMappedPackageOwnerBesideAbsentDependency(t *testing.T) {
	const family = "testdata/conformance/g2p_receiver"
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(family, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	statement := read("anonymous/1640-owner62-accept.apex")
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		root := t.TempDir()
		host := filepath.Join(root, "consumer")
		base := filepath.Join(host, "force-app/main/default")
		writeFile(t, filepath.Join(host, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"Palette Library"},{"package":"AbsentPkg"}]}]}`)
		writeFile(t, filepath.Join(host, "glade.yml"), "project:\n  dependencies:\n    - name: Palette Library\n      path: ../provider\n")
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			path := "main/default/classes/G2PackedPalette62" + suffix
			writeFile(t, filepath.Join(root, "provider", path), read("local/installed/"+path))
		}
		for name, body := range map[string]string{
			"PaletteRelay": `public class PaletteRelay { public static String shade() {
				G2PackedPalette62.Hue tone = G2PackedPalette62.Hue.Amber;
				return String.valueOf(tone);
			} }`,
			"PaletteTest": `@IsTest private class PaletteTest {
				@IsTest static void direct() { ` + statement + ` System.assertEquals(null,prior); }
				@IsTest static void relay() { System.assertEquals('Amber', PaletteRelay.shade()); }
				@IsTest static void stamped() {
					Account row = new Account(Name='Sample'); insert row;
					System.assertEquals('Amber',[SELECT Description FROM Account WHERE Id=:row.Id].Description);
				}
			}`,
			"SeparateTest": `@IsTest private class SeparateTest { @IsTest static void unrelated() { System.assertEquals(4, 2+2); } }`,
		} {
			path := filepath.Join(base, "classes", name+".cls")
			writeFile(t, path, body)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		}
		trigger := filepath.Join(base, "triggers/PaletteStamp.trigger")
		writeFile(t, trigger, `trigger PaletteStamp on Account (before insert) {
			for (Account row : Trigger.new) row.Description = PaletteRelay.shade();
		}`)
		writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
		for _, bound := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bound=%t", api, bound), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				index := loadTestIndex(t, host)
				if got := sema.AnalyzeAnonymous(index, statement, api); got.HasErrors() {
					t.Errorf("anonymous: %v", got.Diagnostics)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				program, err := vm.CompileAnonymousWithOptions(statement, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := runner.execute(program); err != nil {
					t.Error(err)
				}
				run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 4 || s.Passed != 4 {
					t.Fatalf("mapped owner: %+v, %s", s, firstRunProblem(run))
				}
			})
		}
	}
}
