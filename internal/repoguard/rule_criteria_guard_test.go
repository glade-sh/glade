package repoguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ruleOperatorTables names the files that tell the operators of a filter apart,
// with the number of lines that do. Rules (workflow, assignment, auto-response,
// duplicate, sharing) have one table, in rule_criteria.go; a flow and a list
// view have their own.
var ruleOperatorTables = map[string]int{
	"internal/dml/rule_criteria.go":      2,
	"internal/dml/automation.go":         3,
	"internal/server/list_view_query.go": 2,
	"internal/server/source_metadata.go": 1,
}

// TestRuleCriteriaHaveOneEvaluator fails when a file gets its own table of
// criteria operators, or when code other than a flow calls the comparison of
// flow filters directly. Ask a ruleSubject in internal/dml instead: a
// difference between two kinds of rule belongs into rule_criteria.go.
func TestRuleCriteriaHaveOneEvaluator(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, dir := range []string{"internal/dml", "internal/vm", "internal/server", "internal/automation", "internal/resource"} {
		files, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %d files, %v", dir, len(files), err)
		}
		for _, file := range files {
			name := filepath.Base(file)
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			rel, tables := dir+"/"+name, 0
			flow := strings.HasPrefix(name, "flow_") || name == "automation.go" || name == "rule_criteria.go"
			for number, line := range strings.Split(string(text), "\n") {
				if strings.Contains(strings.ToLower(line), `"notcontain"`) {
					tables++
				}
				if !flow && strings.Contains(line, "evaluateWorkflowCriteria") {
					t.Errorf("%s:%d compares a criterion without a ruleSubject", rel, number+1)
				}
			}
			if tables > ruleOperatorTables[rel] {
				t.Errorf("%s has %d lines that tell filter operators apart, want at most %d; ask a ruleSubject", rel, tables, ruleOperatorTables[rel])
			}
		}
	}
}
