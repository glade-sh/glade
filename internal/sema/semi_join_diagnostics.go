package sema

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
)

// Saved and anonymous API 50–60 reject a child projection beside a scalar
// field inside this semi-join before reporting its two-level nesting.
func semiJoinHasDeepChildProjection(condition soql.Condition) bool {
	if query := condition.Subquery; query != nil && len(query.Fields) == 1 && soql.ChildQueryDepth(*query) > 1 {
		return true
	}
	for _, child := range condition.And {
		if semiJoinHasDeepChildProjection(child) {
			return true
		}
	}
	for _, child := range condition.Or {
		if semiJoinHasDeepChildProjection(child) {
			return true
		}
	}
	return false
}

func semiJoinCompileDiagnosticMessage(ctx queryTextContext, err error) (string, bool) {
	var captured *soql.SemiJoinError
	if errors.As(err, &captured) {
		if captured.CompileMessage != "" {
			return captured.CompileMessage, true
		}
		if captured.CompileField != "" {
			if offset := semiJoinNegatedFieldOffset(ctx.queryText, captured.CompileField); offset >= 0 {
				return ctx.nativeMissingColumnDiagnostic(captured.Message, captured.CompileField, offset, ctx.file == "").NativeMessage, true
			}
		}
		if captured.CompileObject != "" && (captured.Message == soql.SemiJoinSameObjectMessage || captured.Message == soql.SemiJoinInnerObjectMessage(captured.CompileObject)) {
			offset := semiJoinInnerObjectOffset(ctx.queryText, captured.CompileObject, 0)
			return ctx.nativeMissingColumnDiagnostic(captured.Message, captured.CompileObject, offset, ctx.file == "").NativeMessage, true
		}
		if captured.CompileObject != "" {
			if offset := semiJoinNestedObjectOffset(ctx.queryText, captured.CompileObject); offset >= 0 {
				if ctx.file == "" {
					return ctx.nativeMissingColumnDiagnostic(captured.Message, captured.CompileObject, offset, true).NativeMessage, true
				}
				return semiJoinNativeDiagnostic(ctx, captured.Message, captured.CompileObject, offset, true).NativeMessage, true
			}
		}
		return captured.Message, true
	}
	return "", false
}

// semiJoinRefusal gives a rejected semi-join of a static query its deployment
// position: the opening bracket, wherever the query stands. A semi-join inside
// another one also has the excerpt of the printed query, with the caret under
// the object of the inner select.
//
// NATIVE soql_semi_join_refusal internal/apextest/testdata/conformance/soql_semi_join_refusal/deploy.tsv deploy 50.0, 62.0, 68.0
func (c querySemanticsChecker) semiJoinRefusal(ctx queryTextContext, err error, item diagnostic.Diagnostic) diagnostic.Diagnostic {
	var captured *soql.SemiJoinError
	if c.anonymousRoute || ctx.file == "" || !errors.As(err, &captured) || captured.CompileMessage != "" {
		return item
	}
	item = ctx.atOpeningBracket(item)
	if captured.CompileObject != "" {
		offset := semiJoinNestedObjectOffset(ctx.queryText, captured.CompileObject)
		if offset < 0 {
			return item
		}
		item = c.deployedQueryProblem(ctx, item, offset, captured.Message)
		item.Message = item.NativeMessage
	}
	return item
}

// semiJoinNestedObjectOffset finds the object of a select inside a semi-join:
// two selects deep, or three inside a child relationship query.
func semiJoinNestedObjectOffset(query, object string) int {
	if offset := selectObjectOffset(query, object, 2); offset >= 0 {
		return offset
	}
	return selectObjectOffset(query, object, 3)
}

// selectObjectOffset finds the object of a select nested selectDepth deep.
// Parentheses that group a condition do not count as a level.
func selectObjectOffset(query, object string, selectDepth int) int {
	spans := newSemaCodeSpans(query)
	var selects []bool
	depth := 0
	for i := 0; i < len(query); i++ {
		if !spans.contains(i) {
			continue
		}
		switch query[i] {
		case '(':
			next := i + 1
			for next < len(query) && isWhitespace(query[next]) {
				next++
			}
			opens := wordAtFold(query, next, "SELECT")
			selects = append(selects, opens)
			if opens {
				depth++
			}
		case ')':
			if len(selects) > 0 {
				if selects[len(selects)-1] {
					depth--
				}
				selects = selects[:len(selects)-1]
			}
		}
		if depth != selectDepth || !wordAtFold(query, i, "FROM") {
			continue
		}
		offset := i + len("FROM")
		for offset < len(query) && isWhitespace(query[offset]) {
			offset++
		}
		end := offset + len(object)
		if end <= len(query) && strings.EqualFold(query[offset:end], object) && (end == len(query) || !isQueryIdentPart(query[end])) {
			return offset
		}
	}
	return -1
}

// rejectedJoinObjectDiagnostics reports an unknown object of nested semi-joins,
// which Salesforce resolves before it rejects the nesting.
// NATIVE soql_excerpt_columns/org.tsv aNestUnknownObj anonymous 50.0-68.0
func (c querySemanticsChecker) rejectedJoinObjectDiagnostics(ctx queryTextContext, err error) []diagnostic.Diagnostic {
	var rejected *soql.SemiJoinError
	if !errors.As(err, &rejected) {
		return nil
	}
	for i, object := range rejected.JoinObjects {
		if _, known := c.object(object); known || c.isKnownType(normalizeName(object)) {
			continue
		}
		offset := semiJoinInnerObjectOffset(ctx.queryText, object, 0)
		if i > 0 {
			offset = semiJoinNestedObjectOffset(ctx.queryText, object)
		}
		item := ctx.nativeMissingColumnDiagnostic(soql.MissingObjectMessage(object), object, offset, c.anonymousRoute)
		item.Code = "GLADESEMA_QUERY_OBJECT"
		return []diagnostic.Diagnostic{item}
	}
	return nil
}

func (c querySemanticsChecker) semiJoinOperandDiagnostic(objectName string, condition soql.Condition, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	if condition.Subquery == nil || c.packagedObjectUnknown(objectName) {
		return diagnostic.Diagnostic{}, false
	}
	fieldName := soql.SemiJoinOperandField(objectName, condition.Field)
	field, known := c.field(objectName, fieldName)
	prefix, _, dotted := strings.Cut(fieldName, ".")
	_, _, relationship := c.relationshipField(objectName, prefix)
	if !c.hasFieldMetadata(objectName) {
		// Named-class indexes can mark standard objects partial. The complete
		// catalog still decides known standard operands; unknown org-owned
		// fields/relationships keep the existing incomplete-metadata boundary.
		provider := semaStandardSObjectFieldProviderFor(objectName)
		if provider == nil {
			return diagnostic.Diagnostic{}, false
		}
		field, known = provider.lookup(fieldName)
		relationship = false
		if dotted {
			provider.visit(func(candidate schema.Field) {
				if strings.EqualFold(candidate.RelationshipName, prefix) && len(candidate.ReferenceTo) > 0 {
					relationship = true
				}
			})
		}
		if !known && !relationship {
			return diagnostic.Diagnostic{}, false
		}
	}
	reference := len(field.ReferenceTo) > 0 && (strings.EqualFold(field.Type, "Reference") || strings.EqualFold(field.Type, "Lookup") || strings.EqualFold(field.Type, "MasterDetail"))
	rejection := soql.SemiJoinOperandRejection(objectName, condition.Field, known, reference, dotted && relationship)
	if rejection == nil {
		return diagnostic.Diagnostic{}, false
	}
	offset := findQueryIdentifier(ctx.queryText, condition.Field, cursor)
	return semiJoinNativeDiagnostic(ctx, rejection.Message, condition.Field, offset, dotted), true
}

// semiJoinInnerObjectOffset finds the object of the semi-join.
func semiJoinInnerObjectOffset(query, object string, cursor int) int {
	pattern, err := regexp.Compile(`(?i)\bIN\s*\(\s*SELECT\s+[^()]*?\bFROM\s+(` + regexp.QuoteMeta(object) + `)\b`)
	if err == nil {
		start := min(max(0, cursor), len(query))
		if match := pattern.FindStringSubmatchIndex(query[start:]); match != nil {
			return start + match[2]
		}
	}
	return findQueryIdentifier(query, object, cursor)
}

// semiJoinNegatedFieldOffset finds the left operand of the semi-join under NOT.
func semiJoinNegatedFieldOffset(query, field string) int {
	pattern, err := regexp.Compile(`(?i)\bNOT\b[^\x00]*?\b(` + regexp.QuoteMeta(field) + `)\s+(?:NOT\s+)?IN\s*\(\s*SELECT\b`)
	if err == nil {
		if match := pattern.FindStringSubmatchIndex(query); match != nil {
			return match[2]
		}
	}
	return -1
}

// semiJoinNameDiagnostics reports the unknown names Salesforce reads first in a
// semi-join: the inner object and its selected field.
func (c querySemanticsChecker) semiJoinNameDiagnostics(condition soql.Condition, ctx queryTextContext, cursor int) []diagnostic.Diagnostic {
	if condition.Subquery != nil {
		join, _ := soql.SemiJoins(&condition)
		return c.checkSOQLQuery(*join.Subquery, join.Subquery.Object, ctx, cursor, nil, true)
	}
	var diagnostics []diagnostic.Diagnostic
	for _, list := range [][]soql.Condition{condition.And, condition.Or} {
		for _, child := range list {
			diagnostics = append(diagnostics, c.semiJoinNameDiagnostics(child, ctx, cursor)...)
		}
	}
	return diagnostics
}

// semiJoinFieldDiagnostic rejects a known inner field that a semi-join cannot
// select: a relationship path, a field that holds no record Id, or an Id of
// another object than the left operand holds. An unknown name is left to the
// field checks.
// NATIVE soql_access_mode_order/org.tsv aJoinPathId, aJoinTypeNoMode, aJoinTypeWrongTarget anonymous 50.0-68.0
func (c querySemanticsChecker) semiJoinFieldDiagnostic(objectName string, condition soql.Condition, ctx queryTextContext, cursor int) (diagnostic.Diagnostic, bool) {
	query := condition.Subquery
	if len(query.Fields) != 1 || strings.ContainsAny(query.Fields[0], "()") {
		return diagnostic.Diagnostic{}, false
	}
	written := query.Fields[0]
	offset := semiJoinInnerFieldOffset(ctx.queryText, written, query.Object, cursor)
	name := soql.SemiJoinOperandField(query.Object, written)
	if strings.Contains(name, ".") {
		return ctx.nativeMissingColumnDiagnostic(soql.SemiJoinInnerPathMessage(written), written, offset, c.anonymousRoute), true
	}
	inner := c.semiJoinTargets(query.Object, name)
	if len(inner) == 0 {
		field, known := c.semiJoinField(query.Object, name)
		if !known {
			return diagnostic.Diagnostic{}, false
		}
		switch strings.ToLower(field.Type) {
		case "", "id", "reference", "lookup", "masterdetail", "hierarchy", "externallookup", "indirectlookup", "metadatarelationship":
			return diagnostic.Diagnostic{}, false
		}
		item := semiJoinNativeDiagnostic(ctx, soql.SemiJoinFieldTypeMessage(written), written, offset, false)
		item.Code = "GLADESEMA_QUERY_FIELD"
		return item, true
	}
	outer := c.semiJoinTargets(objectName, soql.SemiJoinOperandField(objectName, condition.Field))
	if len(outer) == 0 || slices.ContainsFunc(outer, func(target string) bool { return slices.Contains(inner, target) }) {
		return diagnostic.Diagnostic{}, false
	}
	return ctx.nativeMissingColumnDiagnostic(soql.SemiJoinTargetMessage(written, condition.Field), written, offset, c.anonymousRoute), true
}

// semiJoinTargets returns the objects whose Ids the field holds, or nothing for
// a field that holds no Id or whose targets are not known.
// NATIVE semi_join_targets/org.tsv acO, owA, shA, hiA, evWhoBad, attP, evW anonymous 50.0, 60.0-62.0, 67.0, 68.0
func (c querySemanticsChecker) semiJoinTargets(objectName, name string) []string {
	if strings.EqualFold(name, "Id") {
		return []string{c.semiJoinTargetName(objectName)}
	}
	field, known := c.semiJoinField(objectName, name)
	if !known || soql.SemiJoinOpenTargets(field.ReferenceTo) {
		return nil
	}
	targets := make([]string, 0, len(field.ReferenceTo))
	for _, target := range field.ReferenceTo {
		// "Name" stands for a polymorphic reference.
		if strings.EqualFold(target, "Name") {
			switch strings.ToLower(name) {
			case "ownerid", "userorgroupid":
				return []string{"group", "user"}
			case "setupownerid":
				return []string{"organization", "profile", "user"}
			}
			return nil
		}
		targets = append(targets, c.semiJoinTargetName(target))
	}
	return append(targets, soql.SemiJoinShapeTargets(objectName, name)...)
}

// semiJoinField returns a field whose type is known: a declared custom field,
// or a standard field as the catalog gives it. The other fields of an object
// are guessed from their use in the source: their type proves nothing.
func (c querySemanticsChecker) semiJoinField(objectName, name string) (schema.Field, bool) {
	if c.packagedObjectUnknown(objectName) {
		return schema.Field{}, false
	}
	if semaHasAPISuffixFold(name, "__c") {
		if !c.customFieldDeclared(objectName, name) {
			return schema.Field{}, false
		}
		return c.field(objectName, name)
	}
	if provider := semaStandardSObjectFieldProviderFor(objectName); provider != nil {
		return provider.lookup(name)
	}
	if object, ok := c.object(objectName); ok {
		for _, field := range semaCommonSObjectSchemaFields(object) {
			if strings.EqualFold(field.Name, name) {
				return field, true
			}
		}
	}
	return schema.Field{}, false
}

func (c querySemanticsChecker) semiJoinTargetName(objectName string) string {
	objectName = strings.TrimPrefix(objectName, "Schema.")
	if object, ok := c.object(objectName); ok && !c.packagedObjectUnknown(objectName) {
		objectName = object.Name
	}
	return normalizeName(objectName)
}

// packagedObjectUnknown reports an object of another namespace that the schema
// does not hold. c.object then falls back to the project's own object of the
// same local name, which is a different object.
func (c querySemanticsChecker) packagedObjectUnknown(objectName string) bool {
	objectName = strings.TrimPrefix(objectName, "Schema.")
	if !semaIsExternalManagedPackageAPIName(c.namespace, objectName) {
		return false
	}
	_, known := c.knownObject(normalizeName(objectName))
	return !known
}

// foreignTwin reports an object of another namespace that resolves only to the
// project's own object of the same local name. A semi-join on such a name gets
// no semi-join diagnostic.
func (c querySemanticsChecker) foreignTwin(objectName string) bool {
	_, local := c.object(strings.TrimPrefix(objectName, "Schema."))
	return local && c.packagedObjectUnknown(objectName)
}

// semiJoinInnerFieldOffset finds the selected field of the semi-join on the
// given object.
func semiJoinInnerFieldOffset(query, field, object string, cursor int) int {
	pattern, err := regexp.Compile(`(?i)\bIN\s*\(\s*SELECT\s+(` + regexp.QuoteMeta(field) + `)\s+FROM\s+` + regexp.QuoteMeta(object) + `\b`)
	if err == nil {
		start := min(max(0, cursor), len(query))
		if match := pattern.FindStringSubmatchIndex(query[start:]); match != nil {
			return start + match[2]
		}
	}
	return findQueryIdentifier(query, field, cursor)
}

// The captured compiler excerpts differ from the existing compact query
// diagnostics. Keep their native projection separate from source ranges and
// dynamic QueryException text.
func semiJoinNativeDiagnostic(ctx queryTextContext, message, token string, offset int, excerpt bool) diagnostic.Diagnostic {
	item := ctx.diagnostic("GLADESEMA_QUERY_CONTRACT", message, token, offset)
	item.NativeMessage = message
	if !excerpt || offset < 0 {
		return item
	}
	column := nativeSOQLColumn(ctx.queryText, offset)
	start := max(0, column-31)
	for start > 0 && !isWhitespace(ctx.queryText[start-1]) {
		start--
	}
	end := min(len(ctx.queryText), column+30)
	for end < len(ctx.queryText) && !isWhitespace(ctx.queryText[end]) {
		end++
	}
	leading := ""
	if ctx.file == "" {
		leading = "\n"
	}
	item.NativeMessage = fmt.Sprintf("%s%s\n%s^\nERROR at Row:1:Column:%d\n%s", leading, ctx.queryText[start:end], strings.Repeat(" ", max(0, column-1-start)), column, message)
	return item
}
