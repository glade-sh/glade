package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE muted_and_expired_grants/org.tsv, grants-org.tsv istest 50.0, 62.0;
// versions-org.tsv istest 49.0, 50.0, 62.0.
// What a group mutes and what an ended assignment gave does not count: for the
// object, a field, the records of others, a user permission and a custom
// permission. A mute takes away from its own group only.
func TestMutedAndExpiredGrantsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "muted_and_expired_grants")
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	rows = append(rows, readNativeTSV(t, filepath.Join(dir, "grants-org.tsv"))...)
	rows = append(rows, readNativeTSV(t, filepath.Join(dir, "versions-org.tsv"))...)
	if len(rows) != 12+58+36 {
		t.Fatalf("%d captured rows, want 106", len(rows))
	}
	id := regexp.MustCompile(`\b[a-zA-Z0-9]{15}(?:[a-zA-Z0-9]{3})?\b`)
	for _, api := range []string{"49.0", "50.0", "62.0"} {
		root := profileAccessProject(t, dir, "", api)
		classes := filepath.Join(root, "force-app/main/default/classes")
		writeFile(t, filepath.Join(classes, "SgGive.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, "62.0"))
		if api == "49.0" {
			// No AccessLevel before 57.0 in the org; these classes ran from 50.0.
			for _, name := range []string{"SeSee", "SeFourTest", "SgSee", "SgTest"} {
				for _, suffix := range []string{".cls", ".cls-meta.xml"} {
					if err := os.Remove(filepath.Join(classes, name+suffix)); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := map[string]string{}
				for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 2}).Suites {
					for _, result := range suite.Cases {
						if result.Problem != nil {
							got[result.ClassName+"."+result.MethodName] = strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
						}
					}
				}
				for _, row := range rows {
					if row["api"] != api {
						continue
					}
					method := row["id"]
					message := id.ReplaceAllStringFunc(got[method], func(text string) string {
						if strings.ContainsAny(text, "0123456789") {
							return "ID"
						}
						return text
					})
					want := strings.TrimPrefix(row["outcome"], "System.SObjectException: ")
					if message != want {
						t.Errorf("%s:\n%s\nwant\n%s", method, message, want)
					}
				}
			})
		}
	}
}

// A deleted ObjectPermissions row is gone: it cannot be queried or restored, and none of
// its rights counts any more, also where another row for the object follows it.
// NATIVE object_permissions_deleted/org.tsv istest 62.0 67.0.
func TestDeletedObjectPermissionsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "object_permissions_deleted")
}

// Each setup row that a test can delete is gone at once: ALL ROWS does not find it, undelete
// is refused, and only a rollback brings it back, with its rights. A permission set takes its
// rows with it, unless it is assigned: then it stays.
// NATIVE deleted_setup_rows/org.tsv istest 49.0, 50.0, 67.0.
func TestDeletedSetupRowsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "deleted_setup_rows", "67.0")
}

// What goes with a deleted group, queue, role or permission set group, and what keeps it:
// a Case of the queue, a user or a child of the role, an assignment of the set or its group.
// NATIVE deleted_setup_children/org.tsv istest 49.0, 50.0, 67.0.
func TestDeletedSetupChildrenNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "deleted_setup_children", "67.0")
}

// A deleted FieldPermissions row, or the ObjectPermissions row under it, gives nothing to
// describe, user mode, stripInaccessible and the record access of the user.
// NATIVE field_permissions_deleted/org.tsv istest 62.0, 67.0.
func TestDeletedFieldPermissionsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "field_permissions_deleted")
}

// A group that mutes an app, a tab, a class or a page does not give it: the group's own
// set does not list it, and neither the app menu nor the tabs of the user show it.
// NATIVE muted_setup_access/org.tsv istest 49.0, 50.0, 67.0.
func TestMutedSetupAccessNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "muted_setup_access", "67.0")
}

// A partial user-mode save fails the rows of an object that the user may not write, each
// with its own result, and saves the others. With allOrNone the call throws.
// NATIVE partial_user_mode/org.tsv istest 50.0, 62.0, 67.0.
func TestPartialUserModeNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "partial_user_mode", "67.0")
}

// A muting set also takes away the access to a custom setting and to a metadata type.
// NATIVE muted_custom_access/org.tsv istest 50.0, 67.0.
func TestMutedCustomAccessNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "muted_custom_access", "67.0")
}

// The capture covers the standard runAs user of a saved test at 49, 50 and 67.
// Keep the previous unfiltered Classic inventory at adjacent source versions.
func TestClassicAppMenuUncapturedVersions(t *testing.T) {
	for _, api := range []string{"48.0", "51.0", "66.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := profileAccessProject(t, "testdata/conformance/muted_setup_access", "", "67.0")
			class := filepath.Join(root, "force-app/main/default/classes/MsTest.cls")
			writeFile(t, class+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MsTest"}, SelectedMethod: "user_nobody", NoDiskCache: true})
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.MethodName == "user_nobody" && c.Problem != nil {
						message := c.Problem.ResultMessage()
						if !strings.Contains(message, "AppMenuItem accessible false, visible false ; UserAppMenuItem 0 ; describeTabs: app true, tab true") {
							t.Fatalf("unexpected Classic inventory: %s", message)
						}
						return
					}
				}
			}
			t.Fatal("no inventory observation")
		})
	}
}
