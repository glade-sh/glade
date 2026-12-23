package soql

import (
	"errors"
	"strings"
	"time"
)

// semiJoinSameObjectRejection rejects a semi-join on the object of the outer
// query. Salesforce reports it before a NOT around the semi-join and before
// every name in the WHERE clause.
// NATIVE soql_excerpt_columns/org.tsv dNot, dLeftUnk, dUnk, dMode anonymous 50.0-68.0
func semiJoinSameObjectRejection(object string, where *Condition) error {
	if where == nil {
		return nil
	}
	if inner := where.Subquery; inner != nil && strings.EqualFold(inner.Object, object) && !inner.Count && len(inner.Aggregates) == 0 {
		rejection := semiJoinError(SemiJoinSameObjectMessage)
		rejection.CompileObject = inner.Object
		return rejection
	}
	for _, list := range [][]Condition{where.And, where.Or} {
		for i := range list {
			if err := semiJoinSameObjectRejection(object, &list[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// RejectedJoinSelection returns the object and the select list of a query that
// does not parse only because of the structure of its semi-joins. Salesforce
// reports an unknown name there before the structure error.
// A child query is refused where it is written: nothing after it is read.
// NATIVE soql_excerpt_columns/org.tsv dSel, dNestSel, dNotSel, dChildSel anonymous 50.0-68.0
// NATIVE soql_child_join_order/org.tsv anonymous 50.0-68.0
func RejectedJoinSelection(input string, rejection error) (Query, bool) {
	return rejectedJoinSelection(input, rejection, lex)
}

// RejectedInlineJoinSelection is RejectedJoinSelection for an inline query.
func RejectedInlineJoinSelection(input string, rejection error) (Query, bool) {
	return rejectedJoinSelection(input, rejection, lexInline)
}

func rejectedJoinSelection(input string, rejection error, lex func(string) ([]token, error)) (Query, bool) {
	var syntax *QueryError
	if errors.As(rejection, &syntax) && syntax.CompileSyntax {
		return Query{}, false
	}
	tokens, err := lex(input)
	if err != nil {
		return Query{}, false
	}
	p := parser{tokens: tokens, now: time.Now(), fiscalYearStartMonth: 1, dateLiteralTimeZoneID: "UTC", withoutJoinRules: true}
	query, err := p.parseQuery()
	if err != nil {
		return Query{}, false
	}
	return query.selectList(), true
}

func (query Query) selectList() Query {
	for i, child := range query.ChildQueries {
		if validateSemiAntiQuery(child.Query) != nil {
			return query.selectionUpTo(i, child.Query.selectList())
		}
	}
	part := query.selection()
	part.Where = nil
	return part
}
