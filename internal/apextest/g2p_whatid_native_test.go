package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestWhatIDNativeDescribeRoutes(t *testing.T) {
	const fixture = "testdata/conformance/g2p_whatid"
	body := readFixtureFile(t, filepath.Join(fixture, "body.apex"))
	testBody := readFixtureFile(t, filepath.Join(fixture, "test-body.apex"))
	rows := strings.Split(strings.TrimSuffix(readFixtureFile(t, filepath.Join(fixture, "org.tsv")), "\n"), "\n")
	shapes := []struct{ name, definition string }{
		{"plain", `{"edition":"Developer"}`},
		{"lightning", `{"edition":"Developer","settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`},
		{"language", `{"edition":"Developer","language":"fr"}`},
		{"password", `{"edition":"Developer","features":["EnableSetPasswordInApi"]}`},
		{"password-lightning", `{"edition":"Developer","features":["EnableSetPasswordInApi"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`},
		{"country", `{"edition":"Developer","country":"CA"}`},
	}
	routes := []string{"anonymous", "named", "named-test", "trigger"}
	const versions = 19
	if len(rows) != 1+len(shapes)*len(routes)*versions || rows[0] != "org_shape\tsource_api\troute\tevent_direct_sha256\tevent_map_sha256\tcontact_direct\tcontact_map\tvalid_field\tmissing_field" {
		t.Fatal("incomplete native WhatId matrix")
	}
	const report = "System.assert(false,'G2PWHAT=' + observation);"
	for shapeIndex, shape := range shapes {
		t.Run(shape.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), shape.definition)
			var setup string
			switch shape.name {
			case "country":
				setup = `Organization org = [SELECT Country, SignupCountryIsoCode FROM Organization LIMIT 1];
System.assertEquals('CA', org.Country); System.assertEquals('CA', org.SignupCountryIsoCode);
System.assertEquals('en_CA', UserInfo.getLocale());`
			case "language":
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  user:\n    language: fr\n")
				setup = `System.assertEquals('fr', [SELECT LanguageLocaleKey FROM Organization LIMIT 1].LanguageLocaleKey);
System.assertEquals('fr', UserInfo.getLanguage());`
			}
			body, testBody := setup+body, setup+testBody
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				put := func(directory, file, kind, source string) {
					path := filepath.Join(root, "force-app/main/default", directory, file)
					writeFile(t, path, source)
					writeFile(t, path+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", kind, api, kind))
				}
				saved, test, trigger := fmt.Sprintf("G2PWhatSaved%d", major), fmt.Sprintf("G2PWhatTest%d", major), fmt.Sprintf("G2PWhatTrigger%d", major)
				put("classes", saved+".cls", "ApexClass", "public class "+saved+" { public static String inspect() {"+body+"return observation; } }")
				put("classes", test+".cls", "ApexClass", "@IsTest private class "+test+" { @IsTest static void inspect() {"+testBody+report+"} }")
				put("triggers", trigger+".trigger", "ApexTrigger", "trigger "+trigger+" on Account (before insert) { for (Account acct : Trigger.new) { if (acct.Name == '"+trigger+"') {"+body+"acct.Description = observation; } } }")
			}
			index := loadTestIndex(t, root)
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			// Metadata was deployed on a current org; the source API varies independently.
			org := capturedFixtureOrg(t, index, "68.0")
			applyConformanceScratchCountry(t, &org, root)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, RequestRuntime: &runtime})
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				test := fmt.Sprintf("G2PWhatTest%d", major)
				for slot, route := range routes {
					line := 2 + (shapeIndex*versions+major-50)*len(routes) + slot
					row := strings.Split(rows[line-1], "\t")
					if len(row) != 9 || row[0] != shape.name || row[1] != api || row[2] != route {
						t.Fatalf("invalid WhatId row at line %d: %v", line, row)
					}
					t.Run(api+"/"+route, func(t *testing.T) {
						citation := fmt.Sprintf("NATIVE ordered WhatId reference targets internal/apextest/%s/org.tsv:%d %s %s", fixture, line, route, api)
						var message string
						if route == "named-test" {
							problem := runReportedExceptionMethod(t, index, test+".inspect").Problem
							if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
								t.Fatalf("%s: missing project runner observation: %+v", citation, problem)
							}
							message = problem.Message
						} else {
							source := body + report
							switch route {
							case "named":
								source = fmt.Sprintf("String observation=G2PWhatSaved%d.inspect();", major) + report
							case "trigger":
								source = fmt.Sprintf("Account a=new Account(Name='G2PWhatTrigger%d'); insert a; String observation=[SELECT Description FROM Account WHERE Id = :a.Id].Description;", major) + report
							}
							program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
							if err != nil {
								t.Fatal(err)
							}
							_, err = runner.execute(program)
							var observation *vm.RuntimeError
							if !errors.As(err, &observation) || !strings.HasSuffix(observation.Type, "AssertException") {
								t.Fatalf("%s: missing observation: %v", citation, err)
							}
							message = observation.ExceptionMessage()
						}
						_, got, found := strings.Cut(message, "G2PWHAT=")
						want := strings.Join(row[3:], "|")
						if !found || got != want {
							t.Errorf("%s: native %s, Glade %s", citation, want, message)
						}
					})
				}
			}
		})
	}
}
