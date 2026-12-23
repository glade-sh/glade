package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

// deployProblemRow is one component problem of a check-only deployment.
type deployProblemRow struct {
	file, position, message string
}

// deployCellText undoes the escapes of a deploy.tsv diagnostic cell.
var deployCellText = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t")

// compareDeployProblems compares every problem of every captured component,
// with repeats, against the saved diagnostics of the same project.
func compareDeployProblems(t *testing.T, behavior, api string, configure func(f *routeRowsFixture)) {
	t.Helper()
	missing, extra := deployProblemDifferences(t, behavior, api, configure)
	if len(missing)+len(extra) > 0 {
		t.Errorf("NATIVE %s %s: %d native problems missing, %d extra\nmissing:\n%s\nextra:\n%s",
			behavior, api, len(missing), len(extra), strings.Join(missing, "\n"), strings.Join(extra, "\n"))
	}
}

// deployProblemDifferences lists the native problems Glade does not report and
// the problems only Glade reports. Each starts with its file and line.
func deployProblemDifferences(t *testing.T, behavior, api string, configure func(f *routeRowsFixture)) (missing, extra []string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", behavior)
	f := newRouteRowsFixture(t, dir, api)
	if configure != nil {
		configure(f)
	}
	glade := map[deployProblemRow]int{}
	for _, d := range f.projectErrors() {
		glade[deployProblemRow{filepath.Base(d.File), routeRowsDiagnosticPosition(d), routeRowsDiagnosticText(d)}]++
	}
	for i, row := range readNativeTSV(t, filepath.Join(dir, "deploy.tsv")) {
		if row["source_api"] != api {
			continue
		}
		native := deployProblemRow{row["file"], row["line"] + ":" + row["column"], deployCellText.Replace(row["diagnostic"])}
		if glade[native] > 0 {
			glade[native]--
			continue
		}
		missing = append(missing, row["file"]+" "+native.position+" "+strconv.Quote(native.message)+" (deploy.tsv:"+strconv.Itoa(i+2)+")")
	}
	for row, count := range glade {
		for range count {
			extra = append(extra, row.file+" "+row.position+" "+strconv.Quote(row.message))
		}
	}
	slices.Sort(missing)
	slices.Sort(extra)
	return missing, extra
}

// withholdFields marks fields the target org is known to lack. A project
// without its own definition of the field otherwise stays open to one that
// the org declares.
func withholdFields(f *routeRowsFixture, object string, fields ...string) {
	at := slices.IndexFunc(f.index.Objects, func(o schema.Object) bool { return strings.EqualFold(o.Name, object) })
	if at < 0 {
		f.index.Objects = append(slices.Clip(f.index.Objects), schema.Object{Name: object, WithheldFieldsOnly: true, WithheldFields: fields})
		return
	}
	f.index.Objects = slices.Clone(f.index.Objects)
	f.index.Objects[at].WithheldFields = append(slices.Clip(f.index.Objects[at].WithheldFields), fields...)
}

// A static query reports one problem: the first in SELECT, WHERE
// relationship, GROUP BY, ORDER BY, WHERE subquery, WHERE, HAVING order. Its excerpt numbers the column in the
// printed query, and the source position is the opening bracket. An undeclared
// bind variable is reported in place of the query problem.
//
// NATIVE soql_query_problem internal/apextest/testdata/conformance/soql_query_problem/deploy.tsv deploy 50.0, 62.0, 68.0
func TestSOQLQueryProblemNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "soql_query_problem", api, func(f *routeRowsFixture) {
				for _, object := range []string{"Account", "Contact", "Event", "User"} {
					withholdFields(f, object, "Nope__c", "Nada__c", "Nix__c", "Zork__c", "Account__c", "Missing__c")
				}
			})
		})
	}
}

// An anonymous block reports the same first problem.
//
// NATIVE soql_query_problem internal/apextest/testdata/conformance/soql_query_problem/anonymous.tsv anonymous 50.0, 62.0, 68.0
func TestSOQLQueryProblemAnonymousNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "soql_query_problem")
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api)
			withholdFields(f, "Account", "Nope__c", "Nada__c", "Zip__c", "Missing__c")
			for _, row := range readNativeTSV(t, filepath.Join(dir, "anonymous.tsv")) {
				if row["api"] != api {
					continue
				}
				problems := f.anonymousDiagnostics(row["source"])
				if len(problems) == 0 {
					t.Errorf("%s: no problem, native %q", row["source"], row["problem"])
					continue
				}
				want := deployCellText.Replace(row["problem"])
				if got := routeRowsDiagnosticText(problems[0]); got != want && !strings.HasSuffix(want, got) {
					t.Errorf("%s:\n got %q\nwant %q", row["source"], got, want)
				}
			}
		})
	}
}

// User.IsPortalEnabled, User.PortalRole and UserRole.PortalRole do not exist
// in a plain Developer org. Each statement that names one is reported.
//
// NATIVE user_portal_fields_plain_developer internal/apextest/testdata/conformance/user_portal_fields_plain_developer/deploy.tsv deploy 50.0-68.0
func TestUserPortalFieldsPlainDeveloperNativeConformance(t *testing.T) {
	for _, api := range userRolePortalAPIs() {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "user_portal_fields_plain_developer", api, nil)
		})
	}
}

// A type that is neither in the project nor in the org is an unresolved type.
// It equals only itself, has no members and converts to nothing, and every use
// of it is a problem of its own.
//
// NATIVE deployed_missing_types internal/apextest/testdata/conformance/deployed_missing_types/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedMissingTypesNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "deployed_missing_types", api, nil)
		})
	}
}

// A value of a missing type can sit inside an expression whose own type is
// known, such as a comparison with null. The ordinary rules apply to the
// expression around it.
//
// ordinary_gaps.txt lists the lines where Glade's rules for a value of a known
// type differ from the org without any missing type in the class. The other
// lines match.
//
// NATIVE deployed_missing_type_operands internal/apextest/testdata/conformance/deployed_missing_type_operands/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedMissingTypeOperandsNativeConformance(t *testing.T) {
	compareDeployProblemsWithGaps(t, "deployed_missing_type_operands", "ordinary_gaps.txt", func(f *routeRowsFixture) {
		withholdFields(f, "Account", "Nope__c")
		withholdFields(f, "Contact", "Nope__c")
	})
}

// A saved class has no space before its first token, and a column counts its
// line without block comments.
//
// NATIVE deployed_source_positions internal/apextest/testdata/conformance/deployed_source_positions/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedSourcePositionsNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "deployed_source_positions", api, nil)
		})
	}
}

// The subselect of a semi-join ends before ORDER BY, GROUP BY, LIMIT, OFFSET,
// FOR and ALL ROWS. The clause belongs to the query around it, and the bracket
// that is left over is a second problem that depends on what follows.
//
// NATIVE soql_semi_join_clause internal/apextest/testdata/conformance/soql_semi_join_clause/deploy.tsv deploy 50.0, 62.0, 68.0
func TestSOQLSemiJoinClauseNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "soql_semi_join_clause", api, func(f *routeRowsFixture) {
				withholdFields(f, "Contact", "Nope__c", "ContactId")
			})
		})
	}
}

// Native names only the first unreachable statement of a list, and it still
// checks what the unreachable statements hold.
//
// NATIVE unreachable_statement internal/apextest/testdata/conformance/unreachable_statement/deploy.tsv deploy 50.0, 62.0, 68.0
func TestUnreachableStatementNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			compareDeployProblems(t, "unreachable_statement", api, nil)
		})
	}
}

// A rejected semi-join is reported at the opening bracket of its query, in a
// field, a return, a loop header, an argument, an inner class or a trigger. A
// semi-join inside another one also has the excerpt of the printed query.
//
// gaps.txt lists the lines whose problem is another rule: operand and column
// checks that Glade words or orders differently, and a second problem in a
// trigger, which the org does not report.
//
// NATIVE soql_semi_join_refusal internal/apextest/testdata/conformance/soql_semi_join_refusal/deploy.tsv deploy 50.0, 62.0, 68.0
func TestSOQLSemiJoinRefusalNativeConformance(t *testing.T) {
	compareDeployProblemsWithGaps(t, "soql_semi_join_refusal", "gaps.txt", func(f *routeRowsFixture) {
		withholdFields(f, "Contact", "Nope__c")
	})
}

// compareDeployProblemsWithGaps is deployProblemDifferences at every captured
// API, but for the lines ("File.cls 3") the gaps file lists.
func compareDeployProblemsWithGaps(t *testing.T, behavior, gapsFile string, configure func(f *routeRowsFixture)) {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("testdata", "conformance", behavior, gapsFile))
	if err != nil {
		t.Fatal(err)
	}
	gaps := strings.Split(strings.TrimSpace(string(text)), "\n")
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			missing, extra := deployProblemDifferences(t, behavior, api, configure)
			different := map[string]bool{}
			for _, problem := range slices.Concat(missing, extra) {
				line, _, _ := strings.Cut(problem, ":")
				different[line] = true
				if !slices.Contains(gaps, line) {
					t.Errorf("NATIVE %s %s: %s", behavior, api, problem)
				}
			}
			for _, line := range gaps {
				if !different[line] {
					t.Errorf("%s matches the org at %s; remove it from %s", line, api, gapsFile)
				}
			}
		})
	}
}
