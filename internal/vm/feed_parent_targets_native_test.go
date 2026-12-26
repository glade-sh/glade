package vm

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSavedFeedParentTargetsNative(t *testing.T) {
	body, err := os.ReadFile("../apextest/testdata/conformance/feed_parent_targets/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(rows) != 20 {
		t.Fatalf("got %d source versions, want 19", len(rows)-1)
	}
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	machine := New(nil)
	machine.SetOrg(&org)
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.executionUser = user
	machine.EnableTestContext()
	machine.currentClass = "ParentTargets"
	for _, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: fields[0], SourceContextBound: true}
		desc, err := machine.describeFieldValue("FeedItem", "ParentId")
		if err != nil {
			t.Fatal(err)
		}
		var observed []string
		for _, target := range desc.Fields["referenceTo"].Coll.GetList() {
			name := target.Fields["object"].Text
			create, query := "0", "0"
			if machine.describeObjectWritePermission(name, "isCreateable") {
				create = "1"
			}
			if machine.currentUserObjectPermission(name, "isQueryable") {
				query = "1"
			}
			observed = append(observed, name+"="+create+query)
		}
		expected := strings.Split(fields[1], ",")
		if !slices.Equal(observed, expected) {
			t.Errorf("API %s extra %v missing %v", fields[0], whatIDReferenceDifference(observed, expected), whatIDReferenceDifference(expected, observed))
		}
		if fields[2] == "false" && machine.describeObjectWritePermission("PrivacyPolicyDefinition", "isCreateable") {
			t.Errorf("API %s returned createable for PrivacyPolicyDefinition", fields[0])
		}
	}
}
