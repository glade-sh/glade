package sosl

import (
	"errors"
	"strings"
	"testing"
)

func TestSearchExpressionResourceLimits(t *testing.T) {
	parse := func(search string) (Query, error) {
		return Parse("FIND {" + search + "} RETURNING Contact(Id)")
	}
	requireQueryException := func(t *testing.T, search string) {
		t.Helper()
		_, err := parse(search)
		var contractError *ContractError
		if !errors.As(err, &contractError) || contractError.Type != "QueryException" || contractError.Message != errSearchExpressionTooComplex.Error() {
			t.Fatalf("error = %v, want QueryException complexity limit", err)
		}
	}

	t.Run("bytes", func(t *testing.T) {
		requireQueryException(t, strings.Repeat("x", maxSearchExpressionBytes+1))
	})
	t.Run("byte boundary remains valid", func(t *testing.T) {
		query, err := parse(strings.Repeat("x", maxSearchExpressionBytes))
		if err != nil || len(query.Terms) != 1 || query.Expression == nil {
			t.Fatalf("byte boundary terms = %d, expression = %t, error = %v", len(query.Terms), query.Expression != nil, err)
		}
	})
	t.Run("tokens", func(t *testing.T) {
		requireQueryException(t, strings.TrimSpace(strings.Repeat("x ", maxSearchExpressionTokens+1)))
	})
	t.Run("nested groups", func(t *testing.T) {
		requireQueryException(t, strings.Repeat("(", maxSearchExpressionDepth)+"x"+strings.Repeat(")", maxSearchExpressionDepth))
	})
	t.Run("nested operands", func(t *testing.T) {
		for _, open := range []string{"x OR (", "x AND (", "x (", "x AND NOT ("} {
			requireQueryException(t, strings.Repeat(open, maxSearchExpressionDepth)+"x"+strings.Repeat(")", maxSearchExpressionDepth))
		}
	})
	t.Run("flat chains", func(t *testing.T) {
		for _, tc := range []struct {
			join  string
			terms int
			last  bool // result when only the last term matches
		}{{" ", 4096, false}, {" AND ", 2048, false}, {" OR ", 2048, true}, {" AND NOT ", 1365, false}} {
			query, err := parse(strings.Repeat("x"+tc.join, tc.terms-1) + "last")
			if err != nil || len(query.Terms) != tc.terms || query.Expression == nil {
				t.Fatalf("%q chain: terms = %d, error = %v", tc.join, len(query.Terms), err)
			}
			got, err := query.Expression.Match(func(e *SearchExpression) (bool, error) { return e.Term.Text == "last", nil })
			if err != nil || got != tc.last {
				t.Fatalf("%q chain: match = %t, error = %v", tc.join, got, err)
			}
			if tc.join == " " {
				got, err = ImplicitOr(query.Expression).Match(func(e *SearchExpression) (bool, error) { return e.Term.Text == "last", nil })
				if err != nil || !got {
					t.Fatalf("implicit OR: match = %t, error = %v", got, err)
				}
			}
		}
	})

	t.Run("nested boundary remains valid", func(t *testing.T) {
		groups := maxSearchExpressionDepth - 1
		query, err := parse(strings.Repeat("(", groups) + "x" + strings.Repeat(")", groups))
		if err != nil || len(query.Terms) != 1 || query.Expression == nil || query.Expression.Operator != "TERM" {
			t.Fatalf("nested boundary query = %#v, error = %v", query, err)
		}
	})
	t.Run("ordinary grouping remains valid", func(t *testing.T) {
		query, err := parse("(Alpha OR Beta) AND Gamma")
		if err != nil || len(query.Terms) != 3 || query.Expression == nil || query.Expression.Operator != "AND" {
			t.Fatalf("ordinary query = %#v, error = %v", query, err)
		}
	})
}

// The expected trees are the merge base's recursive parser output.
func TestSearchExpressionAssociativity(t *testing.T) {
	var show func(*SearchExpression) string
	show = func(e *SearchExpression) string {
		if e.Operator == "TERM" {
			return e.Term.Text
		}
		return "(" + show(e.Left) + " " + e.Operator + " " + show(e.Right) + ")"
	}
	var eval func(*SearchExpression, string) bool
	eval = func(e *SearchExpression, matching string) bool {
		switch e.Operator {
		case "AND":
			return eval(e.Left, matching) && eval(e.Right, matching)
		case "OR":
			return eval(e.Left, matching) || eval(e.Right, matching)
		case "AND NOT":
			return eval(e.Left, matching) && !eval(e.Right, matching)
		}
		return strings.Contains(matching, e.Term.Text)
	}
	for search, want := range map[string]string{
		"a AND b c AND d":                     "(a AND (b AND (c AND d)))",
		"a OR b OR c":                         "((a OR b) OR c)",
		"a AND NOT b AND NOT c":               "((a AND NOT b) AND NOT c)",
		"a AND b AND NOT c AND d":             "(a AND ((b AND NOT c) AND d))",
		"a OR b AND c OR d":                   "((a OR (b AND c)) OR d)",
		"a AND NOT (b OR c AND NOT d) OR c d": "((a AND NOT (b OR (c AND NOT d))) OR (c AND d))",
	} {
		_, e, err := parseSearchExpression(search)
		if err != nil {
			t.Fatal(err)
		}
		if got := show(e); got != want {
			t.Fatalf("%s: got %s, want %s", search, got, want)
		}
		for bits := range 16 {
			matching := ""
			for i, name := range []string{"a", "b", "c", "d"} {
				if bits&(1<<i) != 0 {
					matching += name
				}
			}
			got, err := e.Match(func(e *SearchExpression) (bool, error) { return strings.Contains(matching, e.Term.Text), nil })
			if err != nil || got != eval(e, matching) {
				t.Fatalf("%s matching %q: got %t, %v", search, matching, got, err)
			}
		}
	}
}

func TestWhereConditionNestingLimit(t *testing.T) {
	const limit = 128
	const leaf = "Name = 'Example'"
	parse := func(filter string) (Query, error) {
		return Parse("FIND {Example} RETURNING Contact(Id WHERE " + filter + ")")
	}

	for _, group := range []struct {
		name string
		open string
		end  string
	}{
		{"parentheses", "(", ")"},
		{"NOT", "NOT ", ""},
	} {
		t.Run(group.name, func(t *testing.T) {
			atDepth := func(depth int) string {
				return strings.Repeat(group.open, depth) + leaf + strings.Repeat(group.end, depth)
			}
			if _, err := parse(atDepth(limit)); err != nil {
				t.Fatalf("filter at maximum depth was rejected: %v", err)
			}
			_, err := parse(atDepth(limit + 1))
			var queryErr *ContractError
			if !errors.As(err, &queryErr) || queryErr.Type != "QueryException" {
				t.Fatalf("error above maximum depth = %v, want QueryException", err)
			}
		})
	}

	for _, operator := range []string{" AND ", " OR "} {
		if _, err := parse(strings.Repeat(leaf+operator, limit*2) + leaf); err != nil {
			t.Errorf("flat %q filter was rejected: %v", operator, err)
		}
	}
}
