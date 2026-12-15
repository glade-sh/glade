package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSchemaShorthandNative(t *testing.T) {
	cases := []struct {
		name     string
		accepted bool
	}{
		{"account_field", true}, {"account_id", true}, {"account_missing", false},
		{"custom_field", true}, {"fieldset_full", true}, {"fieldset_short", true},
		{"fieldset_missing", false}, {"object_missing", false}, {"account_fieldset", false},
	}
	for _, api := range testutil.ApexCaptureAPIs() {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				copyFixture := func(src, dst string) {
					t.Helper()
					data, err := os.ReadFile(filepath.Join("testdata/schema_shorthand", src))
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(root, dst)
					if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
						t.Fatal(err)
					}
					if err = os.WriteFile(path, data, 0644); err != nil {
						t.Fatal(err)
					}
				}
				copyFixture("Probe__c.object-meta.xml", "force-app/objects/Probe__c/Probe__c.object-meta.xml")
				copyFixture("Main.fieldSet-meta.xml", "force-app/objects/Probe__c/fieldSets/Main.fieldSet-meta.xml")
				source, err := os.ReadFile(filepath.Join("testdata/schema_shorthand", tc.name+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				if err := os.MkdirAll(filepath.Join(root, "force-app/classes"), 0755); err != nil {
					t.Fatal(err)
				}
				writeSemaFile(t, filepath.Join(root, "force-app/classes/ProbeCase.cls"), "public class ProbeCase { public static void run() {\n"+string(source)+"\n} }")
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				sch, err := schema.LoadProject(p)
				if err != nil {
					t.Fatal(err)
				}
				// The captured field-set map is a complete snapshot for Probe__c.
				for i := range sch.Objects {
					if sch.Objects[i].Name == "Probe__c" {
						if err := json.Unmarshal([]byte(`{"fieldSetsComplete":true,"fieldSetNames":["main","mainlist"]}`), &sch.Objects[i]); err != nil {
							t.Fatal(err)
						}
					}
				}
				index := typesys.Build(p, sch)
				anonymous := AnalyzeAnonymous(index, string(source), api)
				if accepted := !anonymous.HasErrors(); accepted != tc.accepted {
					t.Fatalf("anonymous accepted=%v, native=%v; diagnostics: %+v", accepted, tc.accepted, anonymous.Diagnostics)
				}
				result := Analyze(index)
				if (len(result.Diagnostics) == 0) != tc.accepted {
					t.Fatalf("accepted=%v, want %v; diagnostics: %+v", len(result.Diagnostics) == 0, tc.accepted, result.Diagnostics)
				}
			})
		}
	}
}
