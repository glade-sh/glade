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
	t.Run("implicit conjunction", func(t *testing.T) {
		requireQueryException(t, strings.TrimSpace(strings.Repeat("x ", maxSearchExpressionDepth+1)))
	})
	t.Run("left associated disjunction", func(t *testing.T) {
		requireQueryException(t, strings.Repeat("x OR ", maxSearchExpressionDepth)+"x")
	})

	t.Run("boundary remains valid", func(t *testing.T) {
		search := strings.TrimSpace(strings.Repeat("x ", maxSearchExpressionDepth))
		query, err := parse(search)
		if err != nil || len(query.Terms) != maxSearchExpressionDepth || query.Expression == nil {
			t.Fatalf("boundary query = %#v, error = %v", query, err)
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
