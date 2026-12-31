package repoguard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Which permission sets count for a user is decided in one place,
// storage.UserGrantsAt. Code that reads the assignments, the members of a group
// or its mutes to decide it again will forget one of: expiry, revocation,
// session activation, a removed member, a mute. Such a copy gave users of a
// muted or ended View All the records of others until 0.5.6.
var grantRowObjects = []string{"PermissionSetAssignment", "PermissionSetGroupComponent", "MutingPermissionSet"}

var grantPackages = []string{"internal/storage", "internal/dml", "internal/vm", "internal/soql", "internal/server", "internal/visualforce", "internal/automation"}

// grantRowReaders are the functions that touch those rows and decide no right.
var grantRowReaders = map[string]string{
	"internal/storage/permission_grants.go:UserGrantsAt":                              "the one place",
	"internal/storage/permission_grants.go:assignmentSources":                         "the one place",
	"internal/storage/permission_grants.go:givesCustomPermission":                     "the one place",
	"internal/storage/permission_grants.go:mutesUserPermission":                       "the one place",
	"internal/storage/site_seed.go:SiteGuestNeedsRepair":                              "seeds and repairs the guest of a site",
	"internal/storage/site_seed.go:RepairSiteGuestSetup":                              "seeds and repairs the guest of a site",
	"internal/storage/site_seed.go:seedSiteGuestAssignment":                           "seeds and repairs the guest of a site",
	"internal/storage/fixture.go:EnsureDeterministicPlatformData":                     "seeds the default user",
	"internal/dml/sobject_dml_setup_group.go:projectCapturedGroupUserPermissions":     "writes the fields of the group's own set",
	"internal/dml/sobject_dml_setup_group.go:validatePermissionSetAssignmentUnique":   "refuses a second assignment",
	"internal/dml/deleted_setup_rows.go:validateSetupRowUnused":                       "keeps an assigned set from being deleted",
	"internal/dml/validation.go:validateReferencesWithLoadedView":                     "checks that the parent of a row exists",
	"internal/dml/sobject_dml_setup_user.go:ensureUserProfilePermissionSetAssignment": "gives a new user the set of the profile",
	"internal/vm/sobject_permissions.go:ensureUserProfilePermissionSetAssignment":     "gives a new user the set of the profile",
	"internal/vm/soql_runtime.go:prepareCase174PermissionState":                       "notices that rows changed",
	"internal/vm/permissions_runtime.go:beginRunAsPermissionFrame":                    "notes the assignments a runAs block starts with",
	"internal/vm/permissions_runtime.go:markTestAssignedPermissionSets":               "marks the assignments a test made",
}

// grantIDReaders use the sets without their mutes. A right must be asked of the
// source (sourceObjectPermission, sourceFieldPermission, sourceUserPermission).
var grantIDReaders = map[string]string{
	"internal/vm/permissions_runtime.go:CurrentUserPermissionSetIDs":               "names the sets for the record types of exec",
	"internal/vm/describe_runtime.go:recordTypesForCurrentUser":                    "record types; a mute has none",
	"internal/vm/dml_runtime.go:installedPermissionSetRecordTypeDefault":           "record types; a mute has none",
	"internal/vm/project_report_permissions.go:projectReportPermissionFingerprint": "compares captured sets, and leaves a group that mutes aside",
}

func TestPermissionGrantsAreDecidedInOnePlace(t *testing.T) {
	fset := token.NewFileSet()
	seen := map[string]bool{}
	for _, pkg := range grantPackages {
		entries, err := os.ReadDir(filepath.Join(canonicalRepoRoot, filepath.FromSlash(pkg)))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_generated.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(canonicalRepoRoot, filepath.FromSlash(pkg), name), nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for function, reads := range grantReads(file) {
				key := pkg + "/" + name + ":" + function
				seen[key] = true
				if reads.rows && grantRowReaders[key] == "" {
					t.Errorf("%s reads the rows that decide which permission sets count. Ask storage.UserGrantsAt (vm: assignedPermissionSources, dml: userGrants). If it decides no right, name it in grantRowReaders", key)
				}
				if reads.ids && grantIDReaders[key] == "" {
					t.Errorf("%s takes the permission sets without what their group mutes. Ask the source for the right, or name it in grantIDReaders", key)
				}
			}
		}
	}
	for _, list := range []map[string]string{grantRowReaders, grantIDReaders} {
		for key := range list {
			if !seen[key] {
				t.Errorf("%s no longer reads the grants: take it off the list", key)
			}
		}
	}
}

type grantRead struct{ rows, ids bool }

func grantReads(file *ast.File) map[string]grantRead {
	out := map[string]grantRead{}
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Body == nil {
			continue
		}
		var reads grantRead
		ast.Inspect(function.Body, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.IndexExpr:
				selector, isObjects := node.X.(*ast.SelectorExpr)
				literal, isText := node.Index.(*ast.BasicLit)
				if isObjects && selector.Sel.Name == "Objects" && isText {
					object, _ := strconv.Unquote(literal.Value)
					reads.rows = reads.rows || slices.Contains(grantRowObjects, object)
				}
			case *ast.CallExpr:
				if selector, ok := node.Fun.(*ast.SelectorExpr); ok && (selector.Sel.Name == "assignedPermissionSetIDs" || selector.Sel.Name == "CurrentUserPermissionSetIDs") {
					reads.ids = true
				}
			}
			return true
		})
		if reads != (grantRead{}) {
			out[function.Name.Name] = reads
		}
	}
	return out
}

func TestPermissionGrantsGuardCatchesACopy(t *testing.T) {
	const copied = `package vm
func (vm *VM) seesEverything(user string) bool {
	for _, row := range vm.Org.Objects["PermissionSetAssignment"].Records { _ = row }
	return len(vm.assignedPermissionSetIDs(user)) != 0
}`
	file, err := parser.ParseFile(token.NewFileSet(), "copy.go", copied, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if got := grantReads(file)["seesEverything"]; !got.rows || !got.ids {
		t.Fatalf("the guard misses a copy: %+v", got)
	}
}
