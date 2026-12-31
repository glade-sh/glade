package dml

import (
	"maps"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/storage"
)

// UpsertKey is a key that names a record: the external key of an upsert row, or the one by
// which a child names its parent. This file alone decides which stored record a key means
// and whether two rows have the same key, for Apex, REST, SOAP and Bulk.
//
// White space at the ends of a text does not count, and letter case counts only if the field
// says so. An update by key leaves the stored key as it is.
//
// NATIVE upsert_key_match, upsert_key_more and upsert_key_versions org.tsv istest 30.0 49.0
// 50.0 62.0, and upsert_key_match rest-org.tsv 50.0 62.0 and named-org.tsv 62.0 (path,
// collection, Bulk 1.0 and 2.0, a parent by key, and a read by key).
type UpsertKey struct {
	Field string

	definition storage.Field
	value      storage.Value
}

// The no-break space is not among them.
// NATIVE upsert_key_more/org.tsv end_* and front_*
const keyTrimSet = " \t\r\n\u3000"

func NewUpsertKey(name string, field storage.Field, value storage.Value) UpsertKey {
	value = normalizeEmailFieldValue(field, normalizeStoredFieldValue(field, value))
	if value.Kind == storage.ValueString && field.Type == storage.FieldString {
		value.String = strings.Trim(value.String, keyTrimSet)
	}
	return UpsertKey{Field: name, definition: field, value: value}
}

// Blank reports a key without a value.
func (k UpsertKey) Blank() bool {
	return k.value.Kind == "" || k.value.Kind == storage.ValueNull || k.value.Kind == storage.ValueString && k.value.String == ""
}

// Names reports whether a stored value of the field is this key.
func (k UpsertKey) Names(stored storage.Value) bool {
	left, right := keyText(stored), keyText(k.value)
	if left == "" || right == "" {
		return storage.FieldValuesEqual(k.definition, stored, k.value)
	}
	// An Id in a path is compared like the text of the field.
	return left == right || !k.definition.CaseSensitive &&
		(strings.EqualFold(left, right) || !(plainKey(left) && plainKey(right)) && foldKey(left) == foldKey(right))
}

// Same reports whether two rows have the same key.
func (k UpsertKey) Same(other UpsertKey) bool {
	return strings.EqualFold(k.Field, other.Field) && k.Names(other.value)
}

func keyText(value storage.Value) string {
	switch value.Kind {
	case storage.ValueString:
		return value.String
	case storage.ValueID:
		return string(value.ID)
	}
	return ""
}

func plainKey(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool { return r >= 0x80 })
}

// foldKey gives equal text for keys that differ in what Salesforce ignores: letter case,
// "ß" for "ss", and a zero width space.
// NATIVE upsert_key_more/org.tsv sharps_*, eacute_* and end_zero_*
func foldKey(text string) string {
	if plainKey(text) {
		return strings.ToUpper(text)
	}
	return foldedKey.Replace(strings.Map(func(r rune) rune {
		least := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			least = min(least, next)
		}
		return least
	}, text))
}

var foldedKey = strings.NewReplacer("ß", "SS", "\u200b", "")

// Bucket is equal for keys of a field that name the same record. Compare with Names too.
func (k UpsertKey) Bucket() string {
	switch k.value.Kind {
	case storage.ValueInteger:
		return strconv.FormatInt(k.value.Integer, 10)
	case storage.ValueDecimal:
		if number, ok := new(big.Rat).SetString(k.value.Decimal); ok {
			return number.RatString()
		}
		return k.value.Decimal
	case storage.ValueBoolean:
		return strconv.FormatBool(k.value.Boolean)
	case storage.ValueString, storage.ValueID:
		if !k.definition.CaseSensitive {
			return foldKey(keyText(k.value))
		}
		return keyText(k.value)
	}
	return k.value.String
}

// Matches gives the records with this key that are not deleted, at most limit of them if
// limit is not 0.
func (k UpsertKey) Matches(object storage.ObjectState, limit int) []storage.ID {
	var matches []storage.ID
	for id, record := range object.Records {
		if record.System.IsDeleted {
			continue
		}
		if stored, ok := record.GetField(k.Field); ok && k.Names(stored) {
			if matches = append(matches, id); len(matches) == limit {
				break
			}
		}
	}
	return matches
}

// SetOn gives the row its key as it is stored: that of the record which it updates, or
// for a new record its own without the white space.
func (k UpsertKey) SetOn(row *storage.Record, updated *storage.Record) {
	kept := k.value
	if updated != nil {
		kept, _ = updated.GetField(k.Field)
	}
	if kept.Kind != storage.ValueString {
		return
	}
	for name, given := range row.Fields {
		if given.Kind != storage.ValueString || given.String == kept.String ||
			!strings.EqualFold(storage.StripAnyNamespaceToken(name), storage.StripAnyNamespaceToken(k.Field)) {
			continue
		}
		row.Fields = maps.Clone(row.Fields)
		if kept.String != "" {
			row.Fields[name] = kept
			return
		}
		delete(row.Fields, name)
		row.ExplicitNulls = maps.Clone(row.ExplicitNulls)
		if row.ExplicitNulls == nil {
			row.ExplicitNulls = make(map[string]bool, 1)
		}
		row.ExplicitNulls[name] = true
		return
	}
}

// repeats reports a key that only one row of a save may have. Two rows with the same number
// are both saved. NATIVE upsert_key_more/org.tsv type_*
func (k UpsertKey) repeats() bool {
	field := k.definition
	return field.ExternalID && field.Type == storage.FieldString && field.Formula == "" && !field.AutoNumber &&
		(strings.EqualFold(field.DisplayType, "STRING") || strings.EqualFold(field.DisplayType, "EMAIL")) &&
		k.value.Kind == storage.ValueString && k.value.String != ""
}

// RepeatedKeys refuses every row of an upsert whose key another row of the same 200 has
// too, before anything is saved. key gives the key of a row that is matched by one.
//
// NATIVE upsert_order/org.tsv keyTwinNew, keyTwinStored and keyFarTwin rows, and
// upsert_key_match/org.tsv both and two rows, rest-org.tsv *.both, *.two and *.twosame
func RepeatedKeys(rows int, key func(row int) (object string, key UpsertKey, ok bool)) map[int]Result {
	var refused map[int]Result
	first := make(map[string]int, min(rows, maxUpsertRun))
	texts := make(map[int]string, min(rows, maxUpsertRun))
	for i := range rows {
		if i%maxUpsertRun == 0 {
			clear(first)
		}
		object, k, ok := key(i)
		if !ok || !k.repeats() {
			continue
		}
		bucket := strings.ToLower(object+"\x00"+k.Field) + "\x00" + k.Bucket()
		j, seen := first[bucket]
		if !seen {
			first[bucket], texts[i] = i, k.value.String
			continue
		}
		if refused == nil {
			refused = make(map[int]Result)
		}
		text := texts[j]
		if !k.definition.CaseSensitive {
			text = strings.ToLower(text)
		}
		refused[i] = failedResult("", "Duplicate external id specified: "+text, "DUPLICATE_VALUE", []string{k.Field})
		refused[j] = refused[i]
	}
	return refused
}

// SeveralMatches is the text for a key that names more than one stored record. Label is
// that of the key field.
// NATIVE server/testdata/conformance/parent_key_update/org.tsv *.twice at v62.0
func SeveralMatches(label string, ids []string) string {
	return label + ": more than one record found for external id field: [" + strings.Join(slices.Sorted(slices.Values(ids)), ", ") + "]"
}
