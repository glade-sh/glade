package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// TestUserRecordAccessTargetIdentityNative replays two saved-class captures at
// every API from 50.0 through 68.0 against the permission-muting project.
//
// record_access_row_identity/org.tsv: an inline SYSTEM_MODE lookup by UserId
// and RecordId IN returns rows whose Id and REST URL carry the target record.
// The query has no ORDER BY, so rows are compared by target role.
//
// user_record_access_identity/identity.tsv: the dynamic form of the same
// lookup reports the target as Id when only RecordId is selected, and selecting
// Id with RecordId throws a QueryException.
func TestUserRecordAccessTargetIdentityNative(t *testing.T) {
	const muting = "testdata/conformance/permset_muting_multiple"
	const capture = "testdata/conformance/user_record_access_identity"
	accessRows := map[string][]map[string]string{}
	for _, row := range readNativeTSV(t, "testdata/conformance/record_access_row_identity/org.tsv") {
		accessRows[row["api"]] = append(accessRows[row["api"]], row)
	}
	identityRows := readNativeTSV(t, filepath.Join(capture, "identity.tsv"))
	if len(identityRows) != 19 || len(accessRows) != 19 {
		t.Fatalf("native APIs: identity=%d access=%d, want 19 each", len(identityRows), len(accessRows))
	}
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// Keep only the record-access methods and expose both target records as the
	// native capture did. Every other line of the class is unchanged.
	var lines []string
	for _, line := range strings.Split(read(filepath.Join(muting, "PermMuteOther.cls")), "\n") {
		if !strings.Contains(line, "@isTest static void") || strings.Contains(line, "_recordAccess()") {
			lines = append(lines, line)
		}
	}
	accessClass := strings.Replace(strings.Join(lines, "\n"), "if(probeId=='actor'){",
		"v.put('ownedControl',ownRecord);v.put('otherControl',otherRecord);\n            if(probeId=='actor'){", 1)
	if accessClass == strings.Join(lines, "\n") {
		t.Fatal("PermMuteOther.cls no longer has the actor probe branch")
	}
	identityClass := read(filepath.Join(capture, "G3RecordIds.cls"))
	classMeta := read(filepath.Join(muting, "PermMuteOther.cls-meta.xml"))

	for _, identity := range identityRows {
		api := identity["api"]
		t.Run(api, func(t *testing.T) {
			root := copyPermsetMutingProject(t, "testdata/conformance/permset_muting/project", api)
			put := func(target, body string) {
				writeFile(t, filepath.Join(root, "force-app/main/default", target), body)
			}
			put("objects/SynthMute__c/fields/Other__c.field-meta.xml", read(filepath.Join(muting, "Other.field-meta.xml")))
			put("permissionsets/MuteGrant.permissionset-meta.xml", read(filepath.Join(muting, "MuteGrant.permissionset-meta.xml")))
			put("mutingpermissionsets/M01_FieldEditMute.mutingpermissionset-meta.xml", read(filepath.Join(muting, "mixed.xml")))
			meta := strings.ReplaceAll(classMeta, "67.0", api)
			put("classes/PermMuteOther.cls", accessClass)
			put("classes/PermMuteOther.cls-meta.xml", meta)
			put("classes/G3RecordIds.cls", identityClass)
			put("classes/G3RecordIds.cls-meta.xml", meta)
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("project diagnostics: %v", index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"PermMuteOther", "G3RecordIds"}, NoDiskCache: true, Parallelism: 1})
			messages := map[string]string{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil {
						t.Fatalf("%s passed without an observation", c.MethodName)
					}
					messages[c.MethodName] = c.Problem.Message
				}
			}

			_, payload, ok := strings.Cut(messages["probe"], "IDOBS|")
			if !ok {
				t.Fatalf("missing identity observation: %q", messages["probe"])
			}
			var got []any
			if err := json.Unmarshal([]byte(payload), &got); err != nil {
				t.Fatal(err)
			}
			var want []any
			for _, column := range []string{"actor_implicit", "actor_explicit", "admin_implicit", "admin_explicit", "named_actor_implicit", "named_actor_explicit"} {
				var cell any
				if err := json.Unmarshal([]byte(identity[column]), &cell); err != nil {
					t.Fatalf("%s: %v", column, err)
				}
				want = append(want, cell)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("identity controls\nnative=%v\nGlade =%v", want, got)
			}

			for _, row := range accessRows[api] {
				method := row["method"]
				want := recordAccessPayload(t, row["native_message"])
				got := recordAccessPayload(t, bindRecordAccessRoles(t, messages[method]))
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s repetition %s\nnative=%v\nGlade =%v", method, row["repetition"], want, got)
				}
			}
		})
	}
}

// bindRecordAccessRoles replaces the generated record and user IDs with the
// placeholders used in the native rows.
func bindRecordAccessRoles(t *testing.T, message string) string {
	t.Helper()
	_, payload, ok := strings.Cut(message, "OBS|")
	if !ok {
		t.Fatalf("missing record-access observation: %q", message)
	}
	var ids struct {
		Owned string `json:"ownedControl"`
		Other string `json:"otherControl"`
		User  string `json:"userId"`
	}
	if err := json.Unmarshal([]byte(payload), &ids); err != nil {
		t.Fatal(err)
	}
	if ids.Owned == "" || ids.Other == "" || ids.User == "" {
		t.Fatalf("observation lacks generated IDs: %s", payload)
	}
	return strings.NewReplacer(ids.Owned, "<own>", ids.Other, "<other>", ids.User, "<actor>").Replace(message)
}

// recordAccessPayload decodes an observation and orders its unordered rows by
// target role.
func recordAccessPayload(t *testing.T, message string) map[string]any {
	t.Helper()
	_, payload, ok := strings.Cut(message, "OBS|")
	if !ok {
		t.Fatalf("missing record-access observation: %q", message)
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(payload), &value); err != nil {
		t.Fatal(err)
	}
	if records, ok := value["records"].([]any); ok {
		sort.SliceStable(records, func(i, j int) bool {
			return fmt.Sprint(records[i].(map[string]any)["RecordId"]) < fmt.Sprint(records[j].(map[string]any)["RecordId"])
		})
	}
	return value
}
