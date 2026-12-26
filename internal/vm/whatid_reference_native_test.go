package vm

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// F6 Event.WhatId and ContactRequest.WhatId, captured with the same field-map
// getDescribe().getReferenceTo() route in saved tests on a plain Developer
// scratch org. Run each source API on one VM to check describe cache reuse.
func TestSavedWhatIDReferenceTargetsNativeConformance(t *testing.T) {
	body, err := os.ReadFile("testdata/whatid_reference_targets_f6.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(body)), "\n")
	if rows[0] != "source_apis\tobject\treference_to" {
		t.Fatal("invalid native reference targets table")
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{
		project.StandardFieldEditionDeveloper,
		project.PlainDeveloperObjectShape,
		project.PlainDeveloperDescribeShape,
	})
	machine := New(nil)
	machine.SetOrg(&org)
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.executionUser = user
	machine.EnableTestContext()
	machine.currentClass = "SavedWhatIDProbe"
	machine.currentMethod = Method{ClassName: machine.currentClass, SourceContextBound: true}
	for _, row := range rows[1:] {
		cells := strings.SplitN(row, "\t", 3)
		if len(cells) != 3 {
			t.Fatalf("invalid native row: %q", row)
		}
		objectName := cells[1]
		var expected []string
		if err := json.Unmarshal([]byte(cells[2]), &expected); err != nil {
			t.Fatal(err)
		}
		for _, api := range strings.Split(cells[0], ",") {
			t.Run(fmt.Sprintf("%s/%s", objectName, api), func(t *testing.T) {
				machine.currentMethod.APIVersion = api
				desc, err := machine.describeFieldValue(objectName, "WhatId")
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, target := range desc.Fields["referenceTo"].Coll.GetList() {
					got = append(got, target.Fields["object"].Text)
				}
				if !slices.Equal(got, expected) {
					t.Errorf("referenceTo differs: extra=%v missing=%v ordered=%v", whatIDReferenceDifference(got, expected), whatIDReferenceDifference(expected, got), slices.IsSorted(got))
				}
			})
		}
	}
}

func TestSavedWhatIDDescribeCacheScope(t *testing.T) {
	org := storage.NewOrgState()
	features := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
	storage.ApplyProjectOrgShape(&org, features)
	machine := New(nil)
	machine.SetOrg(&org)
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.executionUser = user
	machine.EnableTestContext()
	machine.currentClass = "SavedWhatIDProbe"
	machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: "56.0", SourceContextBound: true}
	fieldKey := func() describeCacheKey { return machine.fieldDescribeCacheKey("Event", "WhatId") }
	contactKey := func() describeCacheKey { return machine.describeSObjectCacheKey("Contact") }
	if key := fieldKey(); key.WhatReferenceAPI != 56 || !contactKey().OmitIdentityPicklistFields {
		t.Fatalf("missing API 56 captured keys: %+v", key)
	}
	machine.currentMethod.APIVersion = "57.0"
	if key := fieldKey(); key.WhatReferenceAPI != 57 || contactKey().OmitIdentityPicklistFields {
		t.Fatalf("API 57 reused API 56 capture: %+v", key)
	}
	machine.currentMethod.APIVersion = "56.0"
	// Project capabilities are additive. Each alternative represents a separate
	// scratch definition; retain the original org to check its keys on restore.
	useShape := func(shape ...string) {
		alternate := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&alternate, shape)
		machine.SetOrg(&alternate)
	}
	restoreShape := func() { machine.SetOrg(&org) }
	checks := []struct {
		name    string
		change  func()
		restore func()
	}{
		{"source route", func() { machine.currentMethod.ClassName = "" }, func() { machine.currentMethod.ClassName = machine.currentClass }},
		{"trigger", func() { machine.currentTrigger = true }, func() { machine.currentTrigger = false }},
		{"async", func() { machine.currentAsyncKind = "Future" }, func() { machine.currentAsyncKind = "" }},
		{"drain", func() { machine.testContext.Draining = true }, func() { machine.testContext.Draining = false }},
		{"profile", func() { profile.Fields["Name"] = String("Standard User") }, func() { profile.Fields["Name"] = String("System Administrator") }},
		{"locale", func() { user.Fields["LocaleSidKey"] = String("fr_FR") }, func() { delete(user.Fields, "LocaleSidKey") }},
		{"language", func() { user.Fields["LanguageLocaleKey"] = String("fr") }, func() { delete(user.Fields, "LanguageLocaleKey") }},
		{"org shape", func() { useShape(project.StandardFieldEditionEnterprise) }, restoreShape},
		{"Enterprise with Chatter", func() { useShape(project.StandardFieldEditionEnterprise, "Chatter") }, restoreShape},
		{"Developer with password API", func() {
			useShape(project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi")
		}, restoreShape},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			check.change()
			wantAPI := 0
			if check.name == "Developer with password API" {
				wantAPI = 56
			}
			if key := fieldKey(); key.WhatReferenceAPI != wantAPI {
				t.Errorf("Event reference API = %d, want %d", key.WhatReferenceAPI, wantAPI)
			}
			// API 56 test-trigger and Enterprise saved-test field maps both omit
			// the identity fields in g2p_identity/org.tsv.
			wantOmitted := check.name == "trigger" || check.name == "org shape"
			if got := contactKey().OmitIdentityPicklistFields; got != wantOmitted {
				t.Errorf("Contact identity omission = %t, want %t", got, wantOmitted)
			}
			check.restore()
			if key := fieldKey(); key.WhatReferenceAPI != 56 || !contactKey().OmitIdentityPicklistFields {
				t.Errorf("restoring input did not restore the capture: %+v", key)
			}
		})
	}
}

func TestSavedActivityWhatIDDescribeCacheAcrossAPI59(t *testing.T) {
	for _, versions := range [][]string{{"58.0", "59.0"}, {"59.0", "58.0"}} {
		t.Run(strings.Join(versions, "-"), func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
			machine := New(nil)
			machine.SetOrg(&org)
			for _, api := range versions {
				machine.currentMethod = Method{ClassName: "SavedWhatIDProbe", APIVersion: api, SourceContextBound: true}
				for _, objectName := range []string{"Task", "Event"} {
					desc, err := machine.describeFieldValue(objectName, "WhatId")
					if err != nil {
						t.Fatal(err)
					}
					present := slices.ContainsFunc(desc.Fields["referenceTo"].Coll.GetList(), func(target Value) bool {
						return target.Fields["object"].Text == "PrivacyRTBFRequest"
					})
					if want := api == "59.0"; present != want {
						t.Errorf("%s.WhatId at API %s contains PrivacyRTBFRequest = %t, want %t", objectName, api, present, want)
					}
				}
			}
		})
	}
}

func whatIDReferenceDifference(left, right []string) []string {
	var out []string
	for _, name := range left {
		if !slices.Contains(right, name) {
			out = append(out, name)
		}
	}
	return out
}
