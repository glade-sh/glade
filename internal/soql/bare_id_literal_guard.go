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
	if len(condition.Values) == 0 {
		return
	}
	condition.bareIDSpellings = bareIDLiteralSpellings(tokens)
	if condition.bareIDSpellings == nil {
		return
	}
	condition.bareIDValues = bareIDListValues(condition.Values, condition.bareIDSpellings)
	condition.bareIDSource = &condition.Values[0]
	condition.bareIDSourceLen = len(condition.Values)
}

// bindLiteral shares the field classification across validation, index
// selection and row scans. Only an Id or reference field uses the ID
// interpretation of an ambiguous equality or membership operand.
func (s *predicateScratch) bindLiteral(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition) (*Condition, *literalFieldBinding) {
	field := s.conditionLiteralField(org, definition, condition)
	if field == nil {
		return condition, nil
	}
	return field.uniformClass.bindCondition(condition), field
}

func (s *predicateScratch) conditionLiteralField(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition) *literalFieldBinding {
	if (condition.CurrencyISO == "" && condition.bareIDSpellings == nil) || definition.APIName == "" || condition.Formula != nil || strings.Contains(condition.Field, "(") {
		return nil
	}
	return s.literalField(org, definition, condition.Field)
}

func (class literalClass) bindCondition(condition *Condition) *Condition {
	if class != idLiteral || condition.Range || condition.Subquery != nil {
		return condition
	}
	switch condition.Op {
	case "=", "!=":
		if condition.Value.Kind != storage.ValueDecimal {
			break
		}
		id, ok := bareIDLiteral(condition.CurrencyISO, condition.Value.Decimal)
		if !ok {
			break
		}
		guarded := *condition
		guarded.Value = id
		guarded.CurrencyISO = ""
		return &guarded
	case "IN", "NOT IN":
		if condition.bareIDSpellings == nil {
			break
		}
		guarded := *condition
		if condition.hasOriginalBareIDOperands() {
			// Shared and read-only: every consumer only reads Values.
			guarded.Values = condition.bareIDValues
		} else {
			guarded.Values = bareIDListValues(condition.Values, condition.bareIDSpellings)
		}
		return &guarded
	}
	return condition
}

// hasOriginalBareIDOperands distinguishes the parsed list from a replacement
// with the same number of operands.
func (condition *Condition) hasOriginalBareIDOperands() bool {
	return len(condition.Values) != 0 && len(condition.Values) == condition.bareIDSourceLen &&
		&condition.Values[0] == condition.bareIDSource
}
