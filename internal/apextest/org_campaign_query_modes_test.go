package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

// Native default/user/system dynamic query rows: org_influence_query_modes/org.tsv.
func TestOrgCampaignInfluenceQueryModesProject(t *testing.T) {
	type versionCase struct {
		manifestAPI  string
		componentAPI string
		effectiveAPI string
	}
	versions := []versionCase{
		{manifestAPI: "62.0", componentAPI: "62.0", effectiveAPI: "62.0"},
		{manifestAPI: "67.0", componentAPI: "67.0", effectiveAPI: "67.0"},
		{manifestAPI: "v67.0", effectiveAPI: "67.0"},
		{manifestAPI: "067.0", effectiveAPI: "67.0"},
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if api != "62.0" && api != "67.0" {
			versions = append(versions, versionCase{manifestAPI: api, componentAPI: api, effectiveAPI: api})
		}
	}
	for _, tc := range versions {
		t.Run(tc.manifestAPI, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+tc.manifestAPI+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Enterprise","settings":{"campaignSettings":{"enableCampaignInfluence2":true}}}`)
			defaultCount, defaultQuery := "ok", "ok"
			if tc.effectiveAPI == "67.0" || tc.effectiveAPI == "68.0" {
				defaultCount, defaultQuery = "System.SecurityException", "System.QueryException"
			}
			body := fmt.Sprintf(`Map<String,String> got=new Map<String,String>(); for(String route : new List<String>{'queryDefault','queryUser','querySystem','countDefault','countUser','countSystem'}) { try { if(route=='queryDefault') Database.query('SELECT Id FROM CampaignInfluence'); if(route=='queryUser') Database.query('SELECT Id FROM CampaignInfluence',AccessLevel.USER_MODE); if(route=='querySystem') Database.query('SELECT Id FROM CampaignInfluence',AccessLevel.SYSTEM_MODE); if(route=='countDefault') Database.countQuery('SELECT COUNT() FROM CampaignInfluence'); if(route=='countUser') Database.countQuery('SELECT COUNT() FROM CampaignInfluence',AccessLevel.USER_MODE); if(route=='countSystem') Database.countQuery('SELECT COUNT() FROM CampaignInfluence',AccessLevel.SYSTEM_MODE); got.put(route,'ok'); } catch(Exception e) {got.put(route,e.getTypeName());} } System.assertEquals('%s',got.get('countDefault'));System.assertEquals('%s',got.get('queryDefault'));System.assertEquals('System.QueryException',got.get('countUser'));System.assertEquals('System.QueryException',got.get('queryUser'));System.assertEquals('ok',got.get('countSystem'));System.assertEquals('ok',got.get('querySystem'));`, defaultCount, defaultQuery)
			path := filepath.Join(root, "force-app/main/default/classes/InfluenceModesTest.cls")
			writeFile(t, path, "@IsTest private class InfluenceModesTest { @IsTest static void sample(){"+body+"} }")
			if tc.componentAPI != "" {
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.componentAPI+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			if len(index.Types) != 1 {
				t.Fatalf("indexed %d classes, want one", len(index.Types))
			}
			if got := index.Types[0].EffectiveAPIVersion; got != tc.effectiveAPI {
				t.Errorf("effective API = %q, want %q", got, tc.effectiveAPI)
			}
			for _, state := range []string{"cold", "warm"} {
				t.Run(state, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{"InfluenceModesTest"}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("project runner: %+v", run.Summary())
					}
					if problem := run.Suites[0].Cases[0].Problem; problem != nil {
						t.Fatal(problem.Message)
					}
				})
			}
		})
	}
}

func TestPlainDeveloperInfluenceQueryLimitMessages(t *testing.T) {
	const fixture = "testdata/conformance/org_influence_query_limits"
	const classDir = "force-app/main/default/classes"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "plain-developer.tsv"), "transport_api,source_api,org_shape,class,message")
	type key struct{ api, class string }
	expected := map[key]string{}
	for _, row := range rows {
		k := key{row[0], row[3]}
		if row[0] != row[1] || row[2] != "plain" || expected[k] != "" || row[4] == "" {
			t.Fatalf("unexpected native capture for %+v", k)
		}
		expected[k] = row[4]
	}
	classes := []string{"InfluenceQueryLimits62Test", "InfluenceQueryLimits67Test"}
	if len(expected) != 19*len(classes) {
		t.Fatalf("got %d native rows, want 38", len(expected))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, filepath.Join(fixture, "project/sfdx-project.json"), filepath.Join(root, "sfdx-project.json"), api)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			for _, class := range classes {
				path := filepath.Join(classDir, class+".cls")
				copyTreePlain(t, filepath.Join(fixture, "project", path), filepath.Join(root, path))
				writeFile(t, filepath.Join(root, path+"-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			report := Run(index, Options{SelectedClasses: classes, SelectedMethod: "observe", ToolingAPIVersion: api, Parallelism: 1, NoDiskCache: true})
			if report.ToolingAPIVersion != api || len(report.Suites) != len(classes) {
				t.Fatalf("unexpected named test selection for Tooling %s: %+v", report.ToolingAPIVersion, report.Summary())
			}
			got := map[string]string{}
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.MethodName != "observe" || c.Problem == nil || c.Problem.Type != "System.AssertException" || got[c.ClassName] != "" {
						t.Fatalf("unexpected named test result: %+v", c)
					}
					got[c.ClassName] = c.Problem.Message
				}
			}
			for _, class := range classes {
				want := expected[key{api, class}]
				if want == "" || got[class] != want {
					t.Errorf("%s.observe: got %q, want %q", class, got[class], want)
				}
			}
		})
	}
}
