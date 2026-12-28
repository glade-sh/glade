package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// NATIVE child_relationship_names/org.tsv. An absent edge, an empty string
// and a null relationship name are distinct answers.
func TestChildRelationshipNamesNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/child_relationship_names/"
	type edge struct{ parent, child, field string }
	gaps := map[edge]string{}
	for _, row := range testutil.ReadCaptureTSV(t, dir+"gaps.tsv")[1:] {
		gaps[edge{row[0], row[1], row[2]}] = row[3]
	}
	var api, route string
	var names map[edge]string
	for _, row := range testutil.ReadCaptureTSV(t, dir+"org.tsv")[1:] {
		if row[0] != api || row[1] != route {
			api, route = row[0], row[1]
			org := shapedLazyOrg(nil)
			org.Objects["RouteChild__c"] = candidatePlanObject("RouteChild__c")
			org.ClearRuntimeSchemaStamp()
			machine := describePruningClone(NewRestoredRuntimeTemplate(org, New(nil)))
			if route == "istest" {
				machine.EnableTestContext()
			}
			machine.currentMethod = Method{APIVersion: api}
			names = map[edge]string{}
			for _, parent := range []string{"Account", "Contact", "User"} {
				for _, rel := range machine.describeChildRelationships(parent) {
					token := rel.Fields["field"].Fields
					key := edge{parent, token["object"].Text, token["field"].Text}
					name := rel.Fields["relationshipName"]
					label := "null"
					if name.Kind != ValueNull {
						label = "[" + name.Text + "]"
					}
					names[key] += label
				}
			}
		}
		key := edge{row[2], row[3], row[4]}
		answer := names[key]
		if answer == "" {
			answer = "-"
		}
		if answer == row[5] {
			answer = ""
		}
		if answer != gaps[key] {
			t.Errorf("%s %s %v difference %q, listed %q, native %q", api, route, key, answer, gaps[key], row[5])
		}
	}
}
