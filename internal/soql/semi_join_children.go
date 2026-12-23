package soql

import (
	"fmt"
	"strings"
)

func semiJoinCountRejection(joins []Condition) error {
	if len(joins) == 3 {
		positive := true
		for _, join := range joins {
			positive = positive && strings.EqualFold(join.Op, "IN")
		}
		if positive {
			return semiJoinError("Maximum 2 semi join sub-selects are allowed")
		}
	}
	return fmt.Errorf("soql: a WHERE clause can contain at most two semi-join or anti-join subqueries")
}

// semiJoinNestingRejection rejects a semi-join inside a semi-join. Any operator,
// field, NOT, AND or OR around the inner semi-join gives the same error at the
// inner object. A clause that a semi-join does not parse comes first.
// NATIVE soql_excerpt_columns/org.tsv aNest*, dNest*, aNotInNest anonymous 50.0-68.0
func semiJoinNestingRejection(query Query) error {
	nested := firstSemiJoin(query.Where)
	if nested == nil {
		return fmt.Errorf("soql: semi-join and anti-join subqueries cannot be nested")
	}
	if err := semiJoinClauseRejection(query, false); err != nil {
		return err
	}
	rejection := semiJoinError("Nesting of semi join sub-selects is not supported")
	rejection.CompileObject = nested.Object
	rejection.JoinObjects = []string{query.Object, nested.Object}
	return rejection
}

// firstSemiJoin returns the first semi-join subquery of the condition.
func firstSemiJoin(condition *Condition) *Query {
	if condition == nil {
		return nil
	}
	if condition.Subquery != nil {
		return condition.Subquery
	}
	for _, list := range [][]Condition{condition.And, condition.Or} {
		for i := range list {
			if nested := firstSemiJoin(&list[i]); nested != nil {
				return nested
			}
		}
	}
	return nil
}

// semiJoinClauseRejection rejects the first clause after the condition of a
// semi-join or of the semi-joins inside it: a semi-join ends there.
// NATIVE soql_excerpt_columns/org.tsv dLim*, dOrd*, dOff*, dFor*, dView*, dGrp*, dAll*, dNestInnerLimit anonymous 50.0-68.0
func semiJoinClauseRejection(query Query, nested bool) error {
	var walk func(*Condition) error
	walk = func(condition *Condition) error {
		if condition == nil {
			return nil
		}
		if condition.Subquery != nil {
			return semiJoinClauseRejection(*condition.Subquery, true)
		}
		for _, list := range [][]Condition{condition.And, condition.Or} {
			for i := range list {
				if err := walk(&list[i]); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(query.Where); err != nil {
		return err
	}
	clause := semiJoinExtraClause(query)
	if clause == "" {
		return nil
	}
	const detail = "semi-join subqueries end after the WHERE clause"
	message := "missing value at '" + clause + "'"
	if nested {
		message = "unexpected token: '" + clause + "'"
	} else if clause == "ALL" && query.Where == nil {
		message = "unexpected token: 'ROWS'"
	}
	return &SemiJoinError{QueryError: querySyntaxError(message, detail).(*QueryError), CompileMessage: "Missing ')' at '" + clause + "'"}
}

func semiJoinExtraClause(query Query) string {
	switch {
	case len(query.GroupBy) > 0:
		return "GROUP"
	case len(query.Order) > 0 || query.OrderBy != "":
		return "ORDER"
	case query.HasLimit || query.Limit != 0 || query.LimitBind != "":
		return "LIMIT"
	case query.HasOffset:
		return "OFFSET"
	case query.ForUpdate || query.ForView || query.ForReference:
		return "FOR"
	case query.AllRows:
		return "ALL"
	}
	return ""
}
