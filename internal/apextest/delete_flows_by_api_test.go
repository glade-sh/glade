package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What flows before a delete do for Apex saved before and after API 50. The answers
// at 49.0 are those of v0.5.4, except for the row that a merge counts. Those at 62.0
// follow the captured rows.
func TestDeleteFlowsByAPI(t *testing.T) {
	want := map[string]map[string]string{
		// The controls: a plain delete of the record runs the flow at both versions.
		"accountRefused": {
			"49.0": "OBS FIELD_CUSTOM_VALIDATION_EXCEPTION refused by flow left 1",
			"62.0": "OBS FIELD_CUSTOM_VALIDATION_EXCEPTION refused by flow left 1",
		},
		"detailRefused": {
			"49.0": "OBS FIELD_CUSTOM_VALIDATION_EXCEPTION refused by flow left 11",
			"62.0": "OBS FIELD_CUSTOM_VALIDATION_EXCEPTION refused by flow left 11",
		},
		// NATIVE delete_flow_order/org.tsv FoCascadeTest.none_act_kidFlow_* istest
		// 50.0 62.0 67.0 68.0: the flow of a detail cannot refuse its parent's delete.
		"cascadeRefused": {
			"49.0": "OBS FIELD_CUSTOM_VALIDATION_EXCEPTION refused by flow left 11",
			"62.0": "OBS ok left 00",
		},
		// NATIVE merge_delete_flows/org.tsv FoAccountTest.none_one_flow_partial istest
		// 50.0 62.0 67.0 68.0. The row that a merge counts is the same everywhere.
		"mergeRefused": {
			"49.0": "OBS ok rows 1 left 1",
			"62.0": "OBS DELETE_FAILED Something went wrong. Tell your Salesforce admin that they can't use a Custom Error element in a flow that's triggered when a Account record is deleted. rows 1 left 2",
		},
		// NATIVE delete_flow_order/org.tsv FoSelfTest.selfRef_none_partial istest 50.0
		// 62.0 67.0 68.0.
		"updateDeleted": {
			"49.0": "OBS ok updates 0 statements 1 note null",
			"62.0": "OBS ok updates 1 statements 2 note by flow",
		},
		// Before a delete no row has such an update with a filter. It holds as after a
		// save: NATIVE flow_record_update_filter/org.tsv istest 62.0.
		"updateDeletedFiltered": {
			"49.0": "OBS ok updates 0 statements 1 note old",
			"62.0": "OBS ok updates 1 statements 2 note by flow",
		},
		"updateDeletedMissed": {
			"49.0": "OBS ok updates 0 statements 1 note old",
			"62.0": "OBS ok updates 0 statements 1 note old",
		},
		// A condition that Glade cannot read holds, as 0.5.4 had it and 0.5.5 keeps it for
		// every update of $Record: no save is lost that worked.
		"updateDeletedUnread": {
			"49.0": "OBS ok updates 0 statements 1 note old",
			"62.0": "OBS ok updates 1 statements 2 note wrong",
		},
	}
	for _, api := range []string{"49.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS("testdata/delete_flows_by_api")); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			meta := func(file, kind, api string) {
				writeFile(t, filepath.Join(root, "force-app/main/default", file+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
			}
			meta("classes/DeleteFlowTest.cls", "ApexClass", api)
			meta("classes/TopLog.cls", "ApexClass", "62.0")
			meta("triggers/TopRun.trigger", "ApexTrigger", "62.0")
			seen := 0
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
				for _, c := range suite.Cases {
					seen++
					got := "no answer"
					if c.Problem != nil {
						got = strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: ")
					}
					if got != want[c.MethodName][api] {
						t.Errorf("%s\n now %s\nwant %s", c.MethodName, got, want[c.MethodName][api])
					}
				}
			}
			if seen != len(want) {
				t.Errorf("%d of %d cases answered", seen, len(want))
			}
		})
	}
}
