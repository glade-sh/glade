package soql

import "fmt"

const (
	semiJoinOrMessage          = "Semi join sub-selects are not allowed with the 'OR' operator"
	semiJoinNestedWhereMessage = "Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions."
)

// SemiJoinError keeps captured semi-join contracts distinct from ordinary
// parser recovery. Dynamic callers still unwrap the native QueryException.
type SemiJoinError struct {
	*QueryError
	CompileObject  string
	CompileField   string
	CompileMessage string
	// JoinObjects are the objects Salesforce resolves before this error.
	JoinObjects []string
}

func (e *SemiJoinError) Unwrap() error { return e.QueryError }

func semiJoinError(message string) *SemiJoinError {
	return &SemiJoinError{QueryError: &QueryError{Message: message, Err: fmt.Errorf("soql: %s", message)}}
}

// Only an OR ancestor of a semi-join is prohibited. Scalar OR siblings under
// the outer AND are accepted. Parentheses around the whole WHERE expression
// preserve its top level; a descendant parenthesized AND containing the join
// is the captured nested-WHERE rejection.
//
// A join under an OR reports the nested-WHERE rejection instead of the OR one
// when a parenthesized AND or OR group below the WHERE root is on its path.
// Parentheses around the join alone are not a group: `(join) OR x` keeps the
// OR rejection. The rows (semi_join_or_operator, APIs 50.0-68.0) show this in
// a main and a child WHERE, for static and dynamic SOQL: an OR group beside
// the top-level AND, under a top-level OR, two levels down, inside a
// parenthesized whole WHERE, with three operands, an AND group under a
// top-level OR, and a parenthesized join inside such a group.
func semiJoinBooleanRejection(condition *Condition) error {
	var walk func(*Condition, bool, bool, bool, bool) error
	walk = func(current *Condition, underOr, nestedAnd, ungroupedAnd, grouped bool) error {
		if current == nil {
			return nil
		}
		underOr = underOr || len(current.Or) > 0
		nestedAnd = nestedAnd || current != condition && current.Parenthesized && current.SourceAnd
		ungroupedAnd = ungroupedAnd || underOr && current.SourceAnd && !current.Parenthesized
		grouped = grouped || current != condition && current.Parenthesized && (len(current.And) > 0 || len(current.Or) > 0)
		if current.Subquery != nil {
			if underOr {
				if ungroupedAnd {
					// SOQL selection R160 has scalar AND semi-join OR scalar, without
					// grouping the AND operand. Its OR syntax rejection
					// precedes the direct semi-join OR contract.
					return unexpectedToken("OR", "semi-join and anti-join subqueries cannot be combined with OR")
				}
				if grouped {
					return semiJoinError(semiJoinNestedWhereMessage)
				}
				return semiJoinError(semiJoinOrMessage)
			}
			if nestedAnd {
				return semiJoinError(semiJoinNestedWhereMessage)
			}
		}
		for i := range current.And {
			if err := walk(&current.And[i], underOr, nestedAnd, ungroupedAnd, grouped); err != nil {
				return err
			}
		}
		for i := range current.Or {
			if err := walk(&current.Or[i], underOr, nestedAnd, ungroupedAnd, grouped); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(condition, false, false, false, false)
}
