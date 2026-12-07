package project

import (
	"path/filepath"
	"reflect"
	"testing"
)

func mutingSetXML(flags string) []byte {
	return []byte(`<MutingPermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><objectPermissions>` + flags + `<object>X__c</object></objectPermissions><label>L</label></MutingPermissionSet>`)
}

// Native deployment reports one error per muting set, the first violated rule
// in Read, Edit, Delete, View All order (permset_muting_partial C01, C03, X12,
// X13), with the captured sentence whether the dependencies are partly or
// wholly unmuted.
func TestMutingObjectProblemsUsesCapturedSentences(t *testing.T) {
	const (
		read    = "To mute Read, first mute Create, Edit, Delete, View All Records, and Modify All Records."
		edit    = "To mute Edit, first mute Delete and Modify All Records."
		del     = "To mute Delete, first mute Modify All Records."
		viewAll = "__MISSING LABEL__ PropertyFile - val View All Records not found in section Page_ObjectPermissions_Edit_Muting"
	)
	cases := map[string]struct {
		flags string
		want  []string
	}{
		"edit only":           {"<allowEdit>true</allowEdit>", []string{edit}},
		"delete only":         {"<allowDelete>true</allowDelete>", []string{del}},
		"read only":           {"<allowRead>true</allowRead>", []string{read}},
		"edit and delete":     {"<allowEdit>true</allowEdit><allowDelete>true</allowDelete>", []string{edit}},
		"edit and modify":     {"<allowEdit>true</allowEdit><modifyAllRecords>true</modifyAllRecords>", []string{edit}},
		"read create edit":    {"<allowRead>true</allowRead><allowCreate>true</allowCreate><allowEdit>true</allowEdit>", []string{read}},
		"read but view all":   {"<allowRead>true</allowRead><allowCreate>true</allowCreate><allowEdit>true</allowEdit><allowDelete>true</allowDelete><modifyAllRecords>true</modifyAllRecords>", []string{read}},
		"view all only":       {"<viewAllRecords>true</viewAllRecords>", []string{viewAll}},
		"delete and view all": {"<allowDelete>true</allowDelete><viewAllRecords>true</viewAllRecords>", []string{del}},
		"edit and view all":   {"<allowEdit>true</allowEdit><viewAllRecords>true</viewAllRecords>", []string{edit}},
		"modify all only":     {"<modifyAllRecords>true</modifyAllRecords>", nil},
		"create only":         {"<allowCreate>true</allowCreate>", nil},
		"edit delete modify":  {"<allowEdit>true</allowEdit><allowDelete>true</allowDelete><modifyAllRecords>true</modifyAllRecords>", nil},
		"delete modify":       {"<allowDelete>true</allowDelete><modifyAllRecords>true</modifyAllRecords>", nil},
		"view all modify":     {"<viewAllRecords>true</viewAllRecords><modifyAllRecords>true</modifyAllRecords>", nil},
		"nothing muted":       {"<allowRead>false</allowRead>", nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := mutingObjectProblems(mutingSetXML(tc.flags)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

// Two violating objects in one set still give one error (C10, X10b, X10c).
func TestMutingObjectProblemsOneErrorPerSet(t *testing.T) {
	data := []byte(`<MutingPermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">` +
		`<objectPermissions><allowEdit>true</allowEdit><object>A__c</object></objectPermissions>` +
		`<objectPermissions><allowDelete>true</allowDelete><object>B__c</object></objectPermissions>` +
		`<label>L</label></MutingPermissionSet>`)
	if got := mutingObjectProblems(data); len(got) != 1 {
		t.Fatalf("got %q, want one error", got)
	}
}

func TestPermissionMutingRejectionsGroupMessages(t *testing.T) {
	const editOnly = `<MutingPermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><objectPermissions><allowEdit>true</allowEdit><object>X__c</object></objectPermissions><label>L</label></MutingPermissionSet>`
	const modifyOnly = `<MutingPermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><objectPermissions><modifyAllRecords>true</modifyAllRecords><object>X__c</object></objectPermissions><label>L</label></MutingPermissionSet>`
	group := func(mutes ...string) string {
		out := `<PermissionSetGroup xmlns="http://soap.sforce.com/2006/04/metadata"><label>G</label>`
		for _, m := range mutes {
			out += `<mutingPermissionSets>` + m + `</mutingPermissionSets>`
		}
		return out + `<permissionSets>Grant</permissionSets></PermissionSetGroup>`
	}
	cases := map[string]struct {
		files map[string]string
		want  []string
	}{
		"two invalid sets": {map[string]string{"a/MuteA.mutingpermissionset": editOnly, "a/MuteB.mutingpermissionset": editOnly, "g/G.permissionsetgroup": group("MuteA", "MuteB")},
			[]string{"To mute Edit, first mute Delete and Modify All Records.", "To mute Edit, first mute Delete and Modify All Records.", mutingPermissionSetGroupLimitMessage}},
		"two valid sets": {map[string]string{"a/MuteA.mutingpermissionset": modifyOnly, "a/MuteB.mutingpermissionset": modifyOnly, "g/G.permissionsetgroup": group("MuteA", "MuteB")},
			[]string{mutingPermissionSetGroupLimitMessage}},
		"one invalid set": {map[string]string{"a/MuteA.mutingpermissionset": editOnly, "g/G.permissionsetgroup": group("MuteA")},
			[]string{"To mute Edit, first mute Delete and Modify All Records.", "Cannot create Permission Set Group Components since the following permission set names are invalid: MuteA"}},
		"absent local set": {map[string]string{"g/G.permissionsetgroup": group("Missing")},
			[]string{"Cannot create Permission Set Group Components since the following permission set names are invalid: Missing"}},
		"external set":  {map[string]string{"g/G.permissionsetgroup": group("package__Mute")}, nil},
		"one valid set": {map[string]string{"a/MuteA.mutingpermissionset": modifyOnly, "g/G.permissionsetgroup": group("MuteA")}, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var p Project
			for _, path := range []string{"a/MuteA.mutingpermissionset", "a/MuteB.mutingpermissionset"} {
				if _, ok := tc.files[path]; ok {
					p.MutingPermissionSetFiles = append(p.MutingPermissionSetFiles, path)
				}
			}
			p.PermissionSetGroupFiles = []string{"g/G.permissionsetgroup"}
			var got []string
			for _, r := range PermissionMutingRejections(p, func(path string) ([]byte, error) { return []byte(tc.files[path]), nil }) {
				got = append(got, r.Message)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestPermissionMutingRejectionsMixedCaseSuffix(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app/main/default")
	set := filepath.Join(dir, "mutingpermissionsets/MuteA.MUTINGPERMISSIONSET-meta.xml")
	writeFile(t, set, string(mutingSetXML("<modifyAllRecords>true</modifyAllRecords>")))
	writeFile(t, filepath.Join(dir, "permissionsetgroups/G.permissionsetgroup-meta.xml"), `<PermissionSetGroup xmlns="http://soap.sforce.com/2006/04/metadata"><label>G</label><mutingPermissionSets>MuteA</mutingPermissionSets><permissionSets>Grant</permissionSets></PermissionSetGroup>`)

	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.MutingPermissionSetFiles, []string{set}) {
		t.Fatalf("discovered muting sets %v, want %s", p.MutingPermissionSetFiles, set)
	}
	if got := PermissionMutingRejections(p, nil); len(got) != 0 {
		t.Fatalf("valid muting set rejected: %+v", got)
	}
}

func TestPermissionMutingRejectionsDuplicateSet(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"a","default":true},{"path":"b"}]}`)
	invalid := filepath.Join(root, "a/main/default/mutingpermissionsets/MuteA.mutingpermissionset-meta.xml")
	valid := filepath.Join(root, "b/main/default/mutingpermissionsets/MuteA.mutingpermissionset-meta.xml")
	group := filepath.Join(root, "a/main/default/permissionsetgroups/G.permissionsetgroup-meta.xml")
	writeFile(t, invalid, string(mutingSetXML("<allowEdit>true</allowEdit>")))
	writeFile(t, valid, string(mutingSetXML("<modifyAllRecords>true</modifyAllRecords>")))
	writeFile(t, group, `<PermissionSetGroup xmlns="http://soap.sforce.com/2006/04/metadata"><label>G</label><mutingPermissionSets>MuteA</mutingPermissionSets><permissionSets>Grant</permissionSets></PermissionSetGroup>`)

	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []PermissionMutingRejection{
		{File: invalid, Message: "To mute Edit, first mute Delete and Modify All Records."},
		{File: group, Message: "Cannot create Permission Set Group Components since the following permission set names are invalid: MuteA"},
	}
	if got := PermissionMutingRejections(p, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
