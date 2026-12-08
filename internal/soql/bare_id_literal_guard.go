package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A bare literal such as USD100000000000 spells both an ISO currency amount
// and a record ID. The parser reads it as the amount everywhere, so every
// validator and predicate path sees the tokens it always has. This guard is
// the one exception: when an equality or membership comparison is evaluated
// against a field that resolves to an Id or reference field, a literal that
// is also a valid 15- or 18-character ID compares as that ID.

// bareIDLiteral rebuilds the ID spelling of an ISO amount when the two
// coincide.
func bareIDLiteral(iso, amount string) (storage.Value, bool) {
	if len(iso) != 3 || (len(amount) != 12 && len(amount) != 15) {
		return storage.Value{}, false
	}
	id := storage.ID(iso + amount)
	if storage.ValidateID(id) != nil {
		return storage.Value{}, false
	}
	return storage.IDValue(id), true
}

// bareIDLiteralSpellings maps each list amount that is also a valid ID to its
// distinct ID spellings. The list values themselves stay amounts. A spelling
// repeated in the list is recorded once, so the map never holds more IDs than
// the list has distinct tokens.
func bareIDLiteralSpellings(tokens []string) map[string][]storage.Value {
	var out map[string][]storage.Value
	var seen map[string]struct{}
	for _, token := range tokens {
		iso, amount, ok := currencyLiteralAmount(token)
		if !ok {
			continue
		}
		id, ok := bareIDLiteral(iso, amount)
		if !ok {
			continue
		}
		if out == nil {
			out = make(map[string][]storage.Value)
			seen = make(map[string]struct{})
		}
		if _, dup := seen[token]; dup {
			continue
		}
		seen[token] = struct{}{}
		out[amount] = append(out[amount], id)
	}
	return out
}

// bareIDListValues reads a list's ambiguous amounts as IDs. Each amount
// contributes its ID spellings once, at its first occurrence; later
// occurrences add nothing to a membership test and are dropped. The result is
// therefore never longer than the list plus its distinct ambiguous tokens.
func bareIDListValues(values []storage.Value, spellings map[string][]storage.Value) []storage.Value {
	out := make([]storage.Value, 0, len(values))
	var expanded map[string]struct{}
	for _, value := range values {
		if value.Kind == storage.ValueDecimal {
			if ids, ok := spellings[value.Decimal]; ok {
				if _, done := expanded[value.Decimal]; done {
					continue
				}
				if expanded == nil {
					expanded = make(map[string]struct{}, len(spellings))
				}
				expanded[value.Decimal] = struct{}{}
				out = append(out, ids...)
				continue
			}
		}
		out = append(out, value)
	}
	return out
}

// resolveBareIDList records the list's ID reading once, when the condition is
// parsed, so neither the index path nor a per-row scan rebuilds it.
func (condition *Condition) resolveBareIDList(tokens []string) {
	condition.bareIDSpellings = bareIDLiteralSpellings(tokens)
	if condition.bareIDSpellings == nil {
		return
	}
	condition.bareIDValues = bareIDListValues(condition.Values, condition.bareIDSpellings)
	condition.bareIDSourceLen = len(condition.Values)
}

// withBareIDLiteral returns the condition with its ambiguous literals read as
// IDs when the guard applies. The receiver is never modified.
func (condition *Condition) withBareIDLiteral(org storage.OrgState, definition storage.ObjectDefinition) (*Condition, bool) {
	if condition.Range || condition.Formula != nil || condition.Subquery != nil {
		return nil, false
	}
	switch condition.Op {
	case "=", "!=":
		if condition.CurrencyISO == "" || condition.Value.Kind != storage.ValueDecimal {
			return nil, false
		}
		id, ok := bareIDLiteral(condition.CurrencyISO, condition.Value.Decimal)
		if !ok || !idOrReferenceComparisonField(org, definition, condition.Field) {
			return nil, false
		}
		guarded := *condition
		guarded.Value = id
		guarded.CurrencyISO = ""
		return &guarded, true
	case "IN", "NOT IN":
		if condition.bareIDSpellings == nil || !idOrReferenceComparisonField(org, definition, condition.Field) {
			return nil, false
		}
		guarded := *condition
		if condition.bareIDValues != nil && condition.bareIDSourceLen == len(condition.Values) {
			// Shared and read-only: every consumer only reads Values.
			guarded.Values = condition.bareIDValues
		} else {
			guarded.Values = bareIDListValues(condition.Values, condition.bareIDSpellings)
		}
		return &guarded, true
	}
	return nil, false
}

// idOrReferenceComparisonField reports whether a condition's field resolves
// to an Id or reference field through a direct name, a name qualified by the
// queried object, or a parent relationship path. Functions, aggregates, and
// HAVING (matched without a definition) do not resolve.
func idOrReferenceComparisonField(org storage.OrgState, definition storage.ObjectDefinition, field string) bool {
	if definition.APIName == "" || strings.Contains(field, "(") {
		return false
	}
	if local, ok := stripQualifiedCurrentObjectField(org, definition, field); ok {
		field = local
	}
	fields, ok := fieldDefinitionsForReference(org, definition, field)
	if !ok || len(fields) == 0 {
		return false
	}
	for _, resolved := range fields {
		if resolved.Type != storage.FieldID && resolved.Type != storage.FieldReference {
			return false
		}
	}
	return true
}
