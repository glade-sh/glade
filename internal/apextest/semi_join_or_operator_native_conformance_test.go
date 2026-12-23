package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const (
	semiJoinOrMessage     = "Semi join sub-selects are not allowed with the 'OR' operator"
	semiJoinNestedMessage = "Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions."
)

// A WHERE expression (the main query or a child relationship subquery) that
// holds `field IN (SELECT ...)` or `field NOT IN (SELECT ...)` is rejected:
//
//   - with semiJoinOrMessage when an OR is an ancestor of the join, the join
//     is on either side of it, no ungrouped AND sits between them, and no
//     parenthesized AND or OR group sits below the WHERE root on the path to
//     the join. Parentheses around the join alone do not count: `(join) OR x`
//     and `x OR (join)` keep this message, and a parenthesized OR that is the
//     whole WHERE still counts as top level;
//   - with semiJoinNestedMessage instead when, in addition, some parenthesized
//     AND or OR group below the WHERE root is on the path to the join: an OR
//     group beside the top-level AND (either side), under a top-level OR, two
//     levels down, inside a parenthesized whole WHERE, with three operands, an
//     AND group under a top-level OR (either side), or a parenthesized join
//     inside such a group. The join kind (IN, NOT IN, a reference field) and a
//     second join elsewhere in the WHERE do not change this.
//
// Static SOQL fails to compile (anonymous Apex and saved classes); the same
// string in Database.query, Database.countQuery, Database.getQueryLocator and
// Database.queryWithBinds throws a QueryException with the same text. The
// rows cover APIs 50.0, 62.0, 66.0, 67.0 and 68.0, and q3semijoin covers
// 50.0-68.0.
// The ungrouped `x AND join OR y` form is a syntax rejection with another
// text: it must not take either semi-join message.
//
// NATIVE semi-join-or semi_join_or_operator/child/org.tsv:2 anonymous 50.0
// NATIVE semi-join-or semi_join_or_operator/child/org.tsv:8 istest 67.0
// NATIVE semi-join-or semi_join_or_operator/child/org.tsv:17 istest 68.0
// NATIVE semi-join-or-notin semi_join_or_operator/child/org.tsv:22 istest 50.0
// NATIVE semi-join-or-ungrouped-and semi_join_or_operator/child/org.tsv:30 istest 50.0
// NATIVE semi-join-or-group-nested semi_join_or_operator/root/org.tsv:2 anonymous 50.0
// NATIVE semi-join-and-or-group-nested semi_join_or_operator/root/org.tsv:17 istest 68.0
// NATIVE semi-join-or-group-whole semi_join_or_operator/root/org.tsv:22 istest 50.0
// NATIVE semi-join-or-group-nested semi_join_or_operator/dynamic/org.tsv:13 anonymous 68.0
// NATIVE semi-join-or-group-nested semi_join_or_operator/dynamic/org.tsv:16 istest 67.0
// NATIVE semi-join-or semi_join_or_operator/dynamic/org.tsv:22 istest 50.0
// NATIVE semi-join-or-group-under-or semi_join_or_operator/placement/org.tsv:2 anonymous 50.0
// NATIVE semi-join-or-parenthesized-join semi_join_or_operator/placement/org.tsv:15 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:2 anonymous 50.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:6 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:16 anonymous 68.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:33 anonymous 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:39 istest 67.0
// NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:45 istest 67.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:8 anonymous 50.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:13 anonymous 68.0
// NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:42 istest 67.0
// NATIVE semi-join-or-group-antijoin semi_join_or_operator/group_shapes/org.tsv:17 anonymous 50.0
// NATIVE semi-join-or-group-reference semi_join_or_operator/group_shapes/org.tsv:21 anonymous 67.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:23 anonymous 50.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:27 anonymous 67.0
// NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:31 anonymous 68.0
// NATIVE semi-join-or-dynamic-entry semi_join_or_operator/group_shapes/org.tsv:32 anonymous 50.0
// NATIVE semi-join-or-dynamic-entry semi_join_or_operator/group_shapes/org.tsv:35 anonymous 62.0
func TestSemiJoinOrOperatorNativeConformance(t *testing.T) {
	const base = "testdata/conformance/semi_join_or_operator"
	want := map[string]int{"child": 32, "root": 24, "dynamic": 24, "placement": 18, "group_shapes": 45}
	for _, part := range []string{"child", "root", "dynamic", "placement", "group_shapes"} {
		dir := filepath.Join(base, part)
		cases, err := readTSV(filepath.Join(dir, "cases.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, c := range cases[1:] {
			files[c[0]] = c[2]
		}
		rows, err := readTSV(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(rows[0], ","); got != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
			t.Fatalf("%s/org.tsv header %q", part, got)
		}
		if len(rows)-1 != want[part] {
			t.Fatalf("%s/org.tsv has %d rows, want %d", part, len(rows)-1, want[part])
		}
		for i, row := range rows[1:] {
			id, api, route, native := row[0], row[1], row[2], row[5]
			file := files[id]
			t.Run(fmt.Sprintf("%s/%s:%d_NATIVE_%s_%s", part, id, i+2, route, api), func(t *testing.T) {
				var got string
				switch route {
				case "anonymous":
					got = semiJoinOrAnonymousOutcome(t, api, readFixtureFile(t, filepath.Join(dir, file)))
				case "istest":
					class := strings.TrimSuffix(file, ".apex")
					got = semiJoinOrClassOutcome(t, api, class, readFixtureFile(t, filepath.Join(dir, "force-app/main/default/classes", class+".cls")))
				default:
					t.Fatalf("unexpected route %q", route)
				}
				if strings.HasPrefix(id, "or_ungrouped_and") {
					// Syntax boundary: native rejects with a parser message.
					if strings.EqualFold(row[3], "true") || strings.Contains(got, "Semi join") || got == "R=pass" || got == "run=Pass" {
						t.Fatalf("Glade %q, native syntax rejection %q", got, native)
					}
					return
				}
				if got != native {
					t.Fatalf("Glade %q, native %q", got, native)
				}
			})
		}
	}
}

// The q3semijoin child OR rows cover every API from 50.0 to 68.0 on the
// anonymous and saved-class compile routes.
//
// NATIVE semi-join-or q3semijoin/org.tsv:6 anonymous 62.0
// NATIVE semi-join-or q3semijoin/org.tsv:9 class_compile 67.0
func TestSemiJoinOrQ3NativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/q3semijoin"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		if row[2] != "child_join_or_rejection" {
			continue
		}
		api, route, native := row[0], row[1], row[3]
		key := api + "/" + route
		if seen[key] || native != semiJoinOrMessage {
			t.Fatalf("org.tsv:%d invalid capture: %q", i+2, row)
		}
		seen[key] = true
		t.Run(fmt.Sprintf("%s:%d_NATIVE_%s_%s", row[2], i+2, route, api), func(t *testing.T) {
			var got string
			switch route {
			case "anonymous":
				got = semiJoinOrAnonymousOutcome(t, api, readFixtureFile(t, filepath.Join(fixture, "reject.apex")))
			case "class_compile":
				class := "Q3Reject" + strings.TrimSuffix(api, ".0")
				source, err := readVersionedQ3Source(filepath.Join(fixture, "rejectclasses", class+".cls"), api)
				if err != nil {
					t.Fatal(err)
				}
				got = strings.TrimPrefix(semiJoinOrClassOutcome(t, api, class, string(source)), class+": ")
			default:
				t.Fatalf("unexpected route %q", route)
			}
			if got != native {
				t.Fatalf("Glade %q, native %q", got, native)
			}
		})
	}
	if len(seen) != 2*19 {
		t.Fatalf("native rows = %d, want 38 (APIs 50.0-68.0 on two routes)", len(seen))
	}
}

// A semi-join sub-select whose own WHERE holds another `IN (SELECT ...)`
// fails to compile with semiJoinNestingMessage. The q3semijoin rows show it
// for a child relationship subquery whose semi-join select has a nested
// `IN (SELECT Id ...)`, at every API from 50.0 to 68.0, in anonymous Apex and
// in a saved @IsTest class (the deploy fails; no test runs).
//
// NATIVE semi-join-nesting q3semijoin/org.tsv:16 anonymous 62.0
// NATIVE semi-join-nesting q3semijoin/org.tsv:19 class_compile 67.0
// NATIVE semi-join-nesting q3semijoin/org.tsv:38 anonymous 50.0
// NATIVE semi-join-nesting q3semijoin/org.tsv:48 class_compile 50.0
func TestSemiJoinNestingQ3NativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/q3semijoin"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		if row[2] != "nested_child_rejection" {
			continue
		}
		api, route, native := row[0], row[1], row[3]
		key := api + "/" + route
		if seen[key] || native != semiJoinNestingMessage {
			t.Fatalf("org.tsv:%d invalid capture: %q", i+2, row)
		}
		seen[key] = true
		t.Run(fmt.Sprintf("%s:%d_NATIVE_%s_%s", row[2], i+2, route, api), func(t *testing.T) {
			var got string
			switch route {
			case "anonymous":
				got = semiJoinOrAnonymousOutcome(t, api, readFixtureFile(t, filepath.Join(fixture, "nested.apex")))
				// These rows keep the final diagnostic line (RUN-FACTS.txt).
				got = got[strings.LastIndex(got, "\n")+1:]
			case "class_compile":
				class := "Q3QueryNested" + strings.TrimSuffix(api, ".0")
				source, err := readVersionedQ3Source(filepath.Join(fixture, "queryreject", class+".cls"), api)
				if err != nil {
					t.Fatal(err)
				}
				got = strings.TrimPrefix(semiJoinOrClassOutcome(t, api, class, string(source)), class+": ")
				// These rows keep the final diagnostic line (RUN-FACTS.txt).
				got = got[strings.LastIndex(got, "\n")+1:]
			default:
				t.Fatalf("unexpected route %q", route)
			}
			if got != native {
				t.Fatalf("Glade %q, native %q", got, native)
			}
		})
	}
	if len(seen) != 2*19 {
		t.Fatalf("native rows = %d, want 38 (APIs 50.0-68.0 on two routes)", len(seen))
	}
}

// child_semijoin_matrix/b only asserts that these cells are rejected. Pin the
// native text of the OR cell and of the parenthesized OR group cell.
//
// NATIVE semi-join-or child_semijoin_matrix/b/org.tsv:21 istest 67.0
// NATIVE semi-join-or-group-nested child_semijoin_matrix/b/org.tsv:25 istest 67.0
func TestSemiJoinOrMatrixNativeMessages(t *testing.T) {
	const base = "testdata/conformance/child_semijoin_matrix"
	classes := map[string]string{}
	cases, err := readTSV(filepath.Join(base, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases[1:] {
		classes[c[0]] = c[2]
	}
	rows, err := readTSV(filepath.Join(base, "b", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for i, row := range rows[1:] {
		id, api, route, native := row[0], row[1], row[2], row[5]
		if shape := strings.TrimSuffix(id, "_test"); shape != "sib0_or" && shape != "sib2_conj_or" {
			continue
		}
		checked++
		t.Run(fmt.Sprintf("%s:%d_NATIVE_%s_%s", id, i+2, route, api), func(t *testing.T) {
			var got string
			if route == "istest" {
				class := classes[id]
				got = semiJoinOrClassOutcome(t, api, class, readFixtureFile(t, filepath.Join(base, "force-app/main/default/classes", class+".cls")))
			} else {
				got = semiJoinOrAnonymousOutcome(t, api, readFixtureFile(t, filepath.Join(base, classes[id])))
			}
			if got != native {
				t.Fatalf("Glade %q, native %q", got, native)
			}
		})
	}
	if checked != 8 {
		t.Fatalf("checked %d native rows, want 8", checked)
	}
}

// semiJoinOrAnonymousOutcome returns the first compile message of an
// anonymous block at api, its uncaught exception, its "OBS " debug lines
// joined by ";" (the capture's outcome format), or R=pass.
func semiJoinOrAnonymousOutcome(t *testing.T, api, body string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	index := loadTestIndex(t, root)
	for _, diag := range sema.AnalyzeAnonymous(index, body, api).Diagnostics {
		if diag.Severity == diagnostic.Error {
			return anonymousNativeMessage(diag)
		}
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return err.Error()
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	result, err := runner.newMachine().Execute(program)
	if err != nil {
		var exception *vm.RuntimeError
		if errors.As(err, &exception) {
			return exception.Type + ": " + exception.ExceptionMessage()
		}
		return err.Error()
	}
	var observed []string
	for _, line := range result.Debug {
		if at := strings.Index(line, "OBS "); at >= 0 {
			observed = append(observed, line[at:])
		}
	}
	if len(observed) > 0 {
		return strings.Join(observed, ";")
	}
	return "R=pass"
}

// semiJoinOrClassOutcome saves one @IsTest class at api and returns its
// compile exclusion as "<Class>: <message>", "run=Fail <problem>", or
// run=Pass.
func semiJoinOrClassOutcome(t *testing.T, api, class, source string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	dir := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(dir, class+".cls"), source)
	writeFile(t, filepath.Join(dir, class+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	for _, entry := range run.ExcludedClasses {
		if entry.ClassName == class {
			return class + ": " + entry.Message
		}
	}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Status == testreport.StatusPass {
				return "run=Pass"
			}
			if c.Problem != nil {
				return "run=Fail " + c.Problem.Type + ": " + c.Problem.Message
			}
		}
	}
	return "run=Fail"
}
