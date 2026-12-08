package sema

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// Saved subquery errors locate the query in Apex and the missing relationship
// in SOQL. For a compact projection Salesforce counts a space after each comma
// in the reported column, while printing the original source.
func (ctx queryTextContext) savedChildQueryDeploymentProblem(item diagnostic.Diagnostic, offset int, message string) diagnostic.Diagnostic {
	line := ctx.queryText
	if offset < 0 || offset >= len(line) || strings.ContainsAny(line, "\r\n") {
		return item
	}
	column := offset + 1
	spans := newSemaCodeSpans(line)
	for i := 0; i < offset; i++ {
		if line[i] == ',' && !isWhitespace(line[i+1]) && spans.contains(i) {
			column++
		}
	}
	if column == offset+1 {
		return item
	}
	position := ctx.locator.position(ctx.openingBracket)
	item.NativePosition = &position
	item.NativeMessage = savedQueryLineExcerpt(line, 1, column, message, true)
	return item
}

func savedQueryLineExcerpt(line string, row, column int, message string, compactProjection bool) string {
	boundary := func(c byte) bool {
		return isWhitespace(c) || compactProjection && c == ','
	}
	start := min(len(line), max(0, column-30))
	for start > 0 && !boundary(line[start-1]) {
		start--
	}
	end := min(len(line), column+30)
	for end < len(line) && !boundary(line[end]) {
		end++
	}
	return fmt.Sprintf("%s\n%s^\nERROR at Row:%d:Column:%d\n%s",
		line[start:end], strings.Repeat(" ", column-1-start), row, column, message)
}

func savedMissingCustomChildSize(typ typesys.TypeSymbol, parent, field, method string, model *semaTypeMemberView) bool {
	if (!model.anonymous && !semaNamedApexSourceType(typ)) ||
		!strings.EqualFold(method, "size") ||
		!semaHasAPISuffixFold(field, "__r") || strings.Count(field, "__") != 1 || strings.Contains(field, ".") {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, parent)
	if !known || !members.sobject || !storage.IsKnownStandardObject(members.name) {
		return false
	}
	// Resolve declared members directly. The open SObject fallback only
	// provides an opaque field and cannot establish a child collection.
	_, found := semaResolveField(model, parent, field, make(map[string]bool))
	return !found
}
