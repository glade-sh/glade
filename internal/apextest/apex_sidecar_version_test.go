package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A decimal sidecar version lets independent tests run beside a missing
// package. No native capture shows a deploy of the whole-number spelling "67"
// (docs/corpus/pkg-deps-capture-requests.tsv), so it keeps the merge-base
// "Invalid api version" diagnostic, as does the unknown release 67.5.
func TestApexSidecarVersionWithMissingPackage(t *testing.T) {
	for _, version := range []string{"67", "67.0", "67.5"} {
		t.Run(version, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"Cedar Provider"}]}]}`)
			base := filepath.Join(root, "force-app/main/default")
			for name, source := range map[string]string{
				"IndependentTest": `@IsTest private class IndependentTest { @IsTest static void observes() {
					Account local = new Account(Name='Local'); insert local;
					System.assertEquals('Local', [SELECT Description FROM Account WHERE Id = :local.Id].Description);
				} }`,
				"DependentTest": `@IsTest private class DependentTest { @IsTest static void observes() { new CedarUtility(); } }`,
			} {
				file := filepath.Join(base, "classes", name+".cls")
				writeFile(t, file, source)
				writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion><status>Active</status></ApexClass>")
			}
			trigger := filepath.Join(base, "triggers", "CopyLocalName.trigger")
			writeFile(t, trigger, "trigger CopyLocalName on Account (before insert) { for (Account row : Trigger.new) row.Description = row.Name; }")
			writeFile(t, trigger+"-meta.xml", fmt.Sprintf("<ApexTrigger><apiVersion>%s</apiVersion><status>Active</status></ApexTrigger>", version))

			index := loadTestIndex(t, root)
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if version != "67.0" {
				if s := run.Summary(); s.Total != 2 || s.CompileErrors != 2 ||
					!strings.Contains(firstRunProblem(run), "Invalid api version:"+version+"\n") {
					t.Fatalf("invalid version summary=%+v, problem=%s", s, firstRunProblem(run))
				}
				return
			}
			if s := run.Summary(); s.Total != 2 || s.Passed != 1 || s.CompileErrors != 1 ||
				len(run.ExcludedClasses) != 1 || run.ExcludedClasses[0].ClassName != "DependentTest" {
				t.Fatalf("summary=%+v, exclusions=%+v, problem=%s", s, run.ExcludedClasses, firstRunProblem(run))
			}
			for _, trigger := range index.Triggers {
				if trigger.EffectiveAPIVersion != "67.0" {
					t.Errorf("trigger API version=%q, want 67.0", trigger.EffectiveAPIVersion)
				}
			}
		})
	}
}
