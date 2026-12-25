package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/vm"
)

// knownTypeDifferences are the kinds of expression that running code and the
// checker type differently on purpose, or where no captured row decides.
var knownTypeDifferences = map[string]string{
	`TYPE name with 2 dots: running "Schema.DescribeSObjectResult", checker "Schema.SObjectType"`: "overload_by_expression has the describe result; the checker lets the token stand for it",
}

// TestDeclaredTypesMatchChecker types every expression of a project twice, as
// running code does for the choice of a method and as the checker does. A call
// that would bind to another method fails the test. GLADE_DECLARED_TYPE_PROJECTS
// names more projects, separated by colons, and lists all their differences.
func TestDeclaredTypesMatchChecker(t *testing.T) {
	projects := []string{filepath.Join("testdata", "declared-types")}
	listed := filepath.SplitList(os.Getenv("GLADE_DECLARED_TYPE_PROJECTS"))
	for _, root := range append(projects, listed...) {
		t.Run(filepath.Base(root), func(t *testing.T) {
			machine, _, err := newProjectRuntimeForRequest(loadTestIndex(t, root), nil)
			if err != nil {
				t.Fatal(err)
			}
			org, err := OrgFromIndexWithConfiguredPermissions(loadTestIndex(t, root))
			if err != nil {
				t.Fatal(err)
			}
			machine.SetOrg(&org)
			total, choices, differences := 0, 0, map[string][]string{}
			machine.CompareDeclaredTypes(func(e vm.TypedExpression) {
				total++
				if e.RunningChoice != "" {
					choices++
				}
				shape := expressionShape(&e.Expr)
				where := fmt.Sprintf("%s.%s@%d", e.Class, e.Method, e.Pos)
				if e.RunningChoice != e.CheckedChoice {
					key := "CHOICE " + shape + ": running " + e.RunningChoice + ", checker " + e.CheckedChoice
					differences[key] = append(differences[key], where)
				}
				if !strings.EqualFold(normalTypeName(e.Running), normalTypeName(e.Checked)) {
					key := fmt.Sprintf("TYPE %s: running %q, checker %q", shape, e.Running, e.Checked)
					differences[key] = append(differences[key], where)
				}
			})
			if total == 0 {
				t.Fatal("no expression was typed")
			}
			keys := make([]string, 0, len(differences))
			for key := range differences {
				keys = append(keys, key)
			}
			slices.SortFunc(keys, func(left, right string) int {
				if n := len(differences[right]) - len(differences[left]); n != 0 {
					return n
				}
				return strings.Compare(left, right)
			})
			t.Logf("%d expressions, %d calls with a choice, %d kinds of difference", total, choices, len(keys))
			for _, key := range keys {
				if knownTypeDifferences[key] != "" {
					continue
				}
				line := fmt.Sprintf("%d x %s | %s", len(differences[key]), key, differences[key][0])
				unknown := strings.Contains(key, `running ""`) || strings.Contains(key, `checker ""`) || strings.Contains(key, "running unknown") || strings.Contains(key, "checker unknown")
				if unknown || slices.Contains(listed, root) && !strings.HasPrefix(key, "CHOICE") {
					t.Log(line)
				} else {
					t.Error(line)
				}
			}
		})
	}
}

func normalTypeName(name string) string {
	name = strings.ReplaceAll(strings.ReplaceAll(name, " ", ""), "System.", "")
	return strings.ReplaceAll(name, "Schema.", "")
}

// expressionShape names the kind of an expression without the project's names.
func expressionShape(e *ir.Expr) string {
	switch e.Kind {
	case ir.ExprVariable:
		return fmt.Sprintf("name with %d dots", strings.Count(e.Name, "."))
	case ir.ExprBinary, ir.ExprUnary:
		return "operator " + e.Operator
	case ir.ExprCall:
		prefix, _, special := strings.Cut(e.Callee, ":")
		if special {
			return prefix
		}
		name := e.Callee[strings.LastIndexByte(e.Callee, '.')+1:]
		return "call " + name
	}
	return string(e.Kind)
}
