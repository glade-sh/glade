package apextest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestSavedEventWhatIDTargetsResolveInDescribeProfile(t *testing.T) {
	shapes := []struct {
		name       string
		definition string
	}{
		{"default Developer", `{"edition":"Developer"}`},
		{"EnableSetPasswordInApi", `{"edition":"Developer","features":["EnableSetPasswordInApi"]}`},
		{"LightningExperience", `{"edition":"Developer","settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`},
	}
	for _, shape := range shapes {
		for _, api := range []string{"62.0", "67.0", "68.0"} {
			t.Run(shape.name+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				classes := filepath.Join(root, "force-app", "main", "default", "classes")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
				writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), shape.definition)
				const className = "EventWhatIDDescribeTest"
				writeFile(t, filepath.Join(classes, className+".cls"), `@IsTest private class EventWhatIDDescribeTest {
					@IsTest static void describesEveryTarget() {
						Schema.SObjectField whatId = Event.SObjectType.getDescribe().fields.getMap().get('WhatId');
						List<Schema.SObjectType> targets = whatId.getDescribe().getReferenceTo();
						System.assert(!targets.isEmpty(), 'expected Event.WhatId reference targets');
						for (Schema.SObjectType target : targets) {
							System.assertEquals(String.valueOf(target), target.getDescribe().getName());
						}
					}
				}`)
				writeFile(t, filepath.Join(classes, className+".cls-meta.xml"), fmt.Sprintf(
					`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{className}, NoDiskCache: true, Parallelism: 1,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved Apex test: %+v", run.Summary())
				}
				if failure := run.Suites[0].Cases[0].Problem; failure != nil {
					t.Fatalf("Event.WhatId reference target describe failed: %s", failure.Message)
				}
			})
		}
	}
}
