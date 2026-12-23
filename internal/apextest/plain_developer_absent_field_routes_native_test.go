package apextest

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
)

// More routes to a standard field the plain Developer shape lacks
// (plain_developer_absent in the storage field policy): UserRole.PortalRole
// and PermissionSet.PermissionsViewProductLimits, captured in the plain
// Developer scratch definition (edition Developer, no features, no settings)
// at APIs 50.0, 66.0, 67.0 and 68.0.
//
// Each route names the field as Salesforce does:
//   - a SOQL field reference (ORDER BY, a semi-join WHERE, WITH USER_MODE, a
//     lower-case name, a parent path through ParentRole or PermissionSet,
//     toLabel(), a SOSL RETURNING list) fails with "No such column";
//   - a grouped aggregate query that selects the field fails with
//     "Invalid field: '<Field>'" at the select-list column;
//   - Apex member access (cast, list element, inline query, relationship
//     chain, assignment target, SObjectField token, describe token) fails
//     with "Variable does not exist: <Field>";
//   - a constructor name-value pair fails with
//     "Field does not exist: <Field> on <Object>".
const plainDeveloperAbsentFieldRoutes = "plain_developer_absent_field_routes"

func plainDeveloperAbsentFieldRouteAPIs() []string {
	return []string{"50.0", "66.0", "67.0", "68.0"}
}

// Every anonymous row of the capture: message and caret at each API.
//
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:2-5 anonymous 50.0-68.0 (cast dot: Variable does not exist, 2:27)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:6-9 anonymous 50.0-68.0 (constructor pair: Field does not exist, 1:14)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:10-13 anonymous 50.0-68.0 (GROUP BY: Invalid field, Column:8)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:14-17 anonymous 50.0-68.0 (list element dot: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:18-21 anonymous 50.0-68.0 (lower-case name: No such column, Column:12)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:22-25 anonymous 50.0-68.0 (ORDER BY: No such column, Column:34)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:26-29 anonymous 50.0-68.0 (semi-join WHERE: No such column, Column:72)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:30-33 anonymous 50.0-68.0 (SOSL RETURNING: No such column, Column:49)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:34-37 anonymous 50.0-68.0 (WITH USER_MODE: No such column, Column:12)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:38-41 anonymous 50.0-68.0 (PermissionSet ORDER BY: No such column, Column:39)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:42-45 anonymous 50.0-68.0 (PermissionSet parent path: No such column, Column:12)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:46-49 anonymous 50.0-68.0 (PermissionSet field token: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:50-53 anonymous 50.0-68.0 (u.UserRole.PortalRole: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:54-57 anonymous 50.0-68.0 (describe token: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:58-61 anonymous 50.0-68.0 (inline query dot: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:62-65 anonymous 50.0-68.0 (ParentRole.PortalRole: No such column, Column:12)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:66-69 anonymous 50.0-68.0 (UserRole.PortalRole token: Variable does not exist)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:70-73 anonymous 50.0-68.0 (toLabel(PortalRole): No such column, Column:20)
// NATIVE plain_developer_absent_field_routes internal/apextest/testdata/conformance/plain_developer_absent_field_routes/org.tsv:74-77 anonymous 50.0-68.0 (assignment target: Variable does not exist, 2:3)
func TestPlainDeveloperAbsentFieldRoutesNativeConformance(t *testing.T) {
	checkDeveloperAbsentFieldRoutes(t, plainDeveloperAbsentFieldRoutes)
}

// developerCommunities licenses Communities and does not enable networks.
const developerCommunities = `{"edition":"Developer","features":["Communities"]}`

func withScratchDefinition(t *testing.T, definition string) func(root string) {
	return func(root string) {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
	}
}

// The Communities license alone adds none of these fields: every route gives
// the answer of the plain Developer shape.
//
// NATIVE developer_communities_absent_field_routes internal/apextest/testdata/conformance/developer_communities_absent_field_routes/org.tsv:2-77 anonymous 50.0, 66.0-68.0
func TestDeveloperCommunitiesAbsentFieldRoutesNativeConformance(t *testing.T) {
	checkDeveloperAbsentFieldRoutes(t, "developer_communities_absent_field_routes", withScratchDefinition(t, developerCommunities))
}

func checkDeveloperAbsentFieldRoutes(t *testing.T, behavior string, configure ...func(root string)) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", plainDeveloperAbsentFieldRoutes)
	rowsDir := filepath.Join("testdata", "conformance", behavior)
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	rows := readRouteRows(t, rowsDir)
	positions := routeRowsPositions(t, dir)
	for _, api := range plainDeveloperAbsentFieldRouteAPIs() {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api, configure...)
			for _, c := range cases {
				row := routeRowFor(t, rows, c["id"], api)
				cite := row.cite(behavior, rowsDir)
				want := strings.TrimPrefix(row.fields["outcome"], "\n")
				compiled, got := userRolePortalAnonymous(f, c["file"], "OBS ")
				got = strings.TrimPrefix(got, "\n")
				if compiled || got != want {
					t.Errorf("%s\nGlade  compiled=%v %q\nnative compiled=false %q", cite, compiled, got, want)
					continue
				}
				if carets := positions[c["id"]+"/"+api]; len(carets) > 0 {
					if got := routeRowsDiagnosticPosition(f.anonymousDiagnostics(f.anonymousSource(c["file"]))[0]); got != carets[0] {
						t.Errorf("%s (positions.tsv)\nGlade caret %s\nnative caret %s", cite, got, carets[0])
					}
				}
			}
		})
	}
}

// The saved routes: one trigger and eleven @IsTest classes deployed together
// in the plain Developer shape. Native rejects every component; deploy.tsv
// holds each component's first problem with its line and column (the org.tsv
// rows only repeat the first failure of the whole deploy).
//
// NATIVE plain_developer_absent_field_saved_routes internal/apextest/testdata/conformance/plain_developer_absent_field_saved_routes/org.tsv:2-45 istest 50.0-68.0 (deploy rejected)
// NATIVE plain_developer_absent_field_saved_routes internal/apextest/testdata/conformance/plain_developer_absent_field_saved_routes/deploy.tsv:2-49 deploy 50.0-68.0 (per-component problem and caret)
func TestPlainDeveloperAbsentFieldSavedRoutesNativeConformance(t *testing.T) {
	checkDeveloperAbsentFieldSavedRoutes(t, "plain_developer_absent_field_saved_routes")
}

// NATIVE developer_communities_absent_field_saved_routes internal/apextest/testdata/conformance/developer_communities_absent_field_saved_routes/org.tsv:2-45 istest 50.0, 66.0-68.0 (deploy rejected)
// NATIVE developer_communities_absent_field_saved_routes internal/apextest/testdata/conformance/developer_communities_absent_field_saved_routes/deploy.tsv:2-49 deploy 50.0, 66.0-68.0 (per-component problem and caret)
func TestDeveloperCommunitiesAbsentFieldSavedRoutesNativeConformance(t *testing.T) {
	checkDeveloperAbsentFieldSavedRoutes(t, "developer_communities_absent_field_saved_routes", withScratchDefinition(t, developerCommunities))
}

func checkDeveloperAbsentFieldSavedRoutes(t *testing.T, behavior string, configure ...func(root string)) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", "plain_developer_absent_field_saved_routes")
	rowsDir := filepath.Join("testdata", "conformance", behavior)
	deploy := readNativeTSV(t, filepath.Join(rowsDir, "deploy.tsv"))
	for _, api := range plainDeveloperAbsentFieldRouteAPIs() {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api, configure...)
			first := map[string]diagnostic.Diagnostic{}
			errs := f.projectErrors()
			sort.SliceStable(errs, func(i, j int) bool {
				return plainDeveloperAbsentFieldDiagnosticLine(errs[i]) < plainDeveloperAbsentFieldDiagnosticLine(errs[j])
			})
			for _, d := range errs {
				component := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(d.File), ".cls"), ".trigger")
				if _, seen := first[component]; !seen {
					first[component] = d
				}
			}
			for i, row := range deploy {
				if row["source_api"] != api {
					continue
				}
				cite := "NATIVE " + behavior + " " + filepath.ToSlash(filepath.Join(rowsDir, "deploy.tsv")) + ":" + strconv.Itoa(i+2) + " deploy " + api
				want := strings.ReplaceAll(row["diagnostic"], `\n`, "\n")
				d, ok := first[row["component"]]
				if !ok {
					t.Errorf("%s\nGlade saved %s; native %q", cite, row["component"], want)
					continue
				}
				if got := strings.TrimPrefix(routeRowsDiagnosticText(d), "\n"); got != want {
					t.Errorf("%s %s\nGlade  %q\nnative %q", cite, row["component"], got, want)
				}
				if got, caret := routeRowsDiagnosticPosition(d), row["line"]+":"+row["column"]; got != caret {
					t.Errorf("%s %s\nGlade caret %s\nnative caret %s", cite, row["component"], got, caret)
				}
			}
		})
	}
}

func plainDeveloperAbsentFieldDiagnosticLine(d diagnostic.Diagnostic) int {
	line, _, _ := strings.Cut(routeRowsDiagnosticPosition(d), ":")
	n, _ := strconv.Atoi(line)
	return n
}

// The UserRole and User portal fields exist in a captured Developer edition org
// exactly when it has networks enabled. An Enterprise org has them without
// networks. Glade refuses them only in these captured shapes.
//
// NATIVE developer_portal_fields_by_shape internal/apextest/testdata/conformance/developer_portal_fields_by_shape/org.tsv:2-180 anonymous 50.0-68.0
func TestDeveloperPortalFieldsByShapeNativeConformance(t *testing.T) {
	checkFieldsByShape(t, "developer_portal_fields_by_shape")
}

// The ViewProductLimits permission belongs to the Enterprise edition: no
// feature gives its fields to a Developer edition org.
//
// NATIVE developer_permission_fields_by_shape internal/apextest/testdata/conformance/developer_permission_fields_by_shape/org.tsv:2-27 anonymous 50.0, 68.0
func TestDeveloperPermissionFieldsByShapeNativeConformance(t *testing.T) {
	checkFieldsByShape(t, "developer_permission_fields_by_shape")
}

func checkFieldsByShape(t *testing.T, behavior string) {
	t.Helper()
	shapes := filepath.Join("testdata", "conformance", "developer_portal_fields_by_shape", "shapes")
	dir := filepath.Join("testdata", "conformance", behavior)
	project := filepath.Join("testdata", "conformance", plainDeveloperAbsentFieldRoutes)
	for _, row := range readRouteRows(t, dir) {
		shape, api := row.fields["shape"], row.fields["api"]
		t.Run(shape+"/"+api, func(t *testing.T) {
			definition, err := os.ReadFile(filepath.Join(shapes, shape+".json"))
			if err != nil {
				t.Fatal(err)
			}
			f := newRouteRowsFixture(t, project, api, withScratchDefinition(t, string(definition)))
			f.dir = dir
			compiled, got := userRolePortalAnonymous(f, "fields.apex", "OBS|")
			if want := row.fields["outcome"]; !compiled || got != want {
				t.Errorf("%s\nGlade  compiled=%v %q\nnative compiled=true %q", row.cite(behavior, dir), compiled, got, want)
			}
		})
	}
}

// A project without a scratch definition has an unknown org shape: every
// captured probe and saved component keeps merge-base behavior and compiles
// except the merge-base rejections pinned below. No edition has
// PermissionsViewProductLimits before API 67
// (developer_permission_fields_by_shape/org.tsv), so those two probes give the
// answer of every org there.
//
// MERGE-BASE PIN: no org shows an unknown shape.
func TestPlainDeveloperAbsentFieldRoutesMergeBaseBoundaries(t *testing.T) {
	routes := filepath.Join("testdata", "conformance", plainDeveloperAbsentFieldRoutes)
	saved := filepath.Join("testdata", "conformance", "plain_developer_absent_field_saved_routes")
	cases := readNativeTSV(t, filepath.Join(routes, "cases.tsv"))
	rows := readRouteRows(t, routes)
	const notWriteable = "Field is not writeable: UserRole.PortalRole"
	mergeBase := map[string]string{
		"s_write":             notWriteable,
		"ZqRoleWriteTest.cls": notWriteable,
		"p_orderby":           "SOQL field PermissionSet.PermissionsViewProductLimits is not sortable according to describe metadata",
	}
	configure := func(root string) {
		if err := os.Remove(filepath.Join(root, "config/project-scratch-def.json")); err != nil {
			t.Fatal(err)
		}
	}
	for _, api := range plainDeveloperAbsentFieldRouteAPIs() {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, routes, api, configure)
			for _, c := range cases {
				got := ""
				if errs := f.anonymousDiagnostics(f.anonymousSource(c["file"])); len(errs) > 0 {
					got = routeRowsDiagnosticText(errs[0])
				}
				expected := mergeBase[c["id"]]
				if (c["id"] == "p_orderby" || c["id"] == "p_parent") && !apexversion.AtLeast(api, 67) {
					expected = strings.TrimPrefix(routeRowFor(t, rows, c["id"], api).fields["outcome"], "\n")
					got = strings.TrimPrefix(got, "\n")
				}
				if got != expected {
					t.Errorf("%s: want %q; Glade %q", c["id"], expected, got)
				}
			}
			g := newRouteRowsFixture(t, saved, api, configure)
			got := map[string]string{}
			for _, d := range g.projectErrors() {
				if component := filepath.Base(d.File); got[component] == "" {
					got[component] = routeRowsDiagnosticText(d)
				}
			}
			for component, message := range got {
				if expected := mergeBase[component]; message != expected {
					t.Errorf("%s: merge base %q; Glade %q", component, expected, message)
				}
			}
			if got["ZqRoleWriteTest.cls"] != notWriteable {
				t.Errorf("ZqRoleWriteTest.cls: merge base %q; Glade %q", notWriteable, got["ZqRoleWriteTest.cls"])
			}
		})
	}
}
