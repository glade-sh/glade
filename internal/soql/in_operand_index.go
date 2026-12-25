package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// minIndexedOperands is the list length from which an IN list is indexed.
const minIndexedOperands = 8

// comparisonsPerIndexedOperand is what indexing one operand may cost, in
// comparisons with a row. A list is indexed only once its rows have cost that
// many for each operand, so the index never costs much more than the plain
// comparisons already made: a scan of few rows, or one whose rows match early
// in the list, does not build it.
const comparisonsPerIndexedOperand = 4

// verifyInOperands compares every answer of the index with the comparison of
// all operands. The tests of this package turn it on.
var verifyInOperands bool

type inOperandKey struct {
	first     *storage.Value
	count     int
	namespace string
}

// inOperandList is what a scan knows about one IN list.
type inOperandList struct {
	compared int // comparisons made without the index
	index    *inOperandIndex
}

// inOperandIndex finds the operands of one IN list that can equal a row's text
// or record ID, so a scan does not compare every row with every operand. It
// only picks operands: equalFieldValuesInOrgWithScratch still decides.
type inOperandIndex struct {
	texts map[string][]int
	ids   map[string][]int
	// undecided operands are compared with every row.
	undecided []int
}

// asciiText reports whether text folds by plain ASCII case.
func asciiText(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] >= 0x80 {
			return false
		}
	}
	return true
}

func appendASCIILower(key []byte, text string) []byte {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		key = append(key, c)
	}
	return key
}

// comparableText strips what a text comparison may ignore besides ASCII case:
// outer space and the org's namespace, as equalNamespacedTextValues does.
func comparableText(namespace, text string) string {
	return storage.StripNamespaceToken(namespace, strings.TrimSpace(text))
}

// comparableID is the part of a record ID that every ID comparison reads. The
// comparison itself then tells the 15- and 18-character forms apart.
func comparableID(text string) string {
	if len(text) > 15 {
		return text[:15]
	}
	return text
}

func operandText(value *storage.Value) (string, bool) {
	text := ""
	switch value.Kind {
	case storage.ValueString:
		text = value.String
	case storage.ValueID:
		text = string(value.ID)
	default:
		return "", false
	}
	return text, text != "" && asciiText(text)
}

// buildInOperandIndex indexes the operands, each distinct one once. Operands
// can share a key in their thousands, as names with a common start do in ids,
// so a repeated operand is found in a set and not by reading its key's list.
func buildInOperandIndex(namespace string, values []storage.Value) *inOperandIndex {
	index := &inOperandIndex{texts: make(map[string][]int, len(values)), ids: make(map[string][]int, len(values))}
	type operand struct {
		kind storage.ValueKind
		text string
	}
	seen := make(map[operand]struct{}, len(values))
	for i := range values {
		text, ok := operandText(&values[i])
		if !ok {
			index.undecided = append(index.undecided, i)
			continue
		}
		if _, repeated := seen[operand{values[i].Kind, text}]; repeated {
			continue
		}
		seen[operand{values[i].Kind, text}] = struct{}{}
		key := strings.ToLower(comparableText(namespace, text))
		index.texts[key] = append(index.texts[key], i)
		key = strings.ToLower(comparableID(text))
		index.ids[key] = append(index.ids[key], i)
	}
	return index
}

// inOperands reports whether left equals an operand of an IN list. The second
// result is false when the list has to be compared operand by operand.
func (s *predicateScratch) inOperands(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition, left storage.Value, locale string) (bool, bool) {
	if s == nil || !s.cacheFields || len(condition.Values) < minIndexedOperands || turkishTextLocale(locale) || definition.APIName == "SiteDetail" {
		return false, false
	}
	text, ok := operandText(&left)
	if !ok {
		return false, false
	}
	key := inOperandKey{first: &condition.Values[0], count: len(condition.Values), namespace: org.Namespace}
	list := s.operands[key]
	if list == nil {
		list = &inOperandList{}
		if s.operands == nil {
			s.operands = make(map[inOperandKey]*inOperandList)
		}
		s.operands[key] = list
	}
	if list.index == nil {
		if list.compared < comparisonsPerIndexedOperand*len(condition.Values) {
			at := firstEqualOperand(org, definition, condition, left, locale, s)
			if at < 0 {
				list.compared += len(condition.Values)
				return false, true
			}
			list.compared += at + 1
			return true, true
		}
		list.index = buildInOperandIndex(org.Namespace, condition.Values)
	}
	index := list.index
	var buffer [80]byte
	var candidates []int
	if left.Kind == storage.ValueID {
		candidates = index.ids[string(appendASCIILower(buffer[:0], comparableID(text)))]
	} else {
		candidates = index.texts[string(appendASCIILower(buffer[:0], comparableText(org.Namespace, text)))]
	}
	found := false
	for _, rows := range [2][]int{candidates, index.undecided} {
		for _, i := range rows {
			if equalFieldValuesInOrgWithScratch(org, definition, condition.Field, left, condition.Values[i], locale, s) {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if verifyInOperands && found != equalsAnyOperand(org, definition, condition, left, locale, s) {
		panic("soql: the index of an IN list and its operands disagree")
	}
	return found, true
}

// equalsAnyOperand compares left with the operands one by one.
func equalsAnyOperand(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition, left storage.Value, locale string, scratch *predicateScratch) bool {
	return firstEqualOperand(org, definition, condition, left, locale, scratch) >= 0
}

// firstEqualOperand returns the position of the first operand that equals left,
// or -1.
func firstEqualOperand(org storage.OrgState, definition storage.ObjectDefinition, condition *Condition, left storage.Value, locale string, scratch *predicateScratch) int {
	for i, value := range condition.Values {
		if equalFieldValuesInOrgWithScratch(org, definition, condition.Field, left, value, locale, scratch) {
			return i
		}
	}
	return -1
}
