package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Small point and window queries can finish before field preparation pays off.
const minFieldPlanRows = 16

type scanFieldCache struct {
	// Most scans read one predicate field repeatedly. Keep the first field
	// at hand without hashing its name for each row.
	firstPath  string
	firstField scanRecordField
	others     map[string]scanRecordField
}

func (cache *scanFieldCache) lookup(org storage.OrgState, definition storage.ObjectDefinition, path string) scanRecordField {
	if path == cache.firstPath {
		return cache.firstField
	}
	if cache.firstPath == "" {
		cache.firstPath = path
		cache.firstField = prepareScanRecordField(org, definition, path)
		return cache.firstField
	}
	if planned, ok := cache.others[path]; ok {
		return planned
	}
	planned := prepareScanRecordField(org, definition, path)
	if cache.others == nil {
		cache.others = make(map[string]scanRecordField)
	}
	cache.others[path] = planned
	return planned
}

// scanRecordField prepares a stored field read for one schema and namespace.
// A zero plan delegates to recordValue for dynamic and special reads.
type scanRecordField struct {
	name      string
	reference bool
}

func prepareScanRecordField(org storage.OrgState, definition storage.ObjectDefinition, path string) scanRecordField {
	if strings.Contains(path, "(") {
		return scanRecordField{}
	}
	field := path
	if strings.Contains(path, ".") {
		base, qualified := stripQualifiedCurrentObjectField(org, definition, path)
		if !qualified || strings.Contains(base, ".") {
			return scanRecordField{}
		}
		field = base
	}
	if strings.EqualFold(field, "Id") {
		return scanRecordField{name: "Id"}
	}
	if _, system := canonicalSystemFieldName(field); system || strings.EqualFold(field, "TimeZoneSidKey") || strings.EqualFold(field, "NamespacePrefix") {
		return scanRecordField{}
	}
	if len(definition.Fields) == 0 {
		return scanRecordField{name: field}
	}
	name, known := resolveSOQLFieldName(definition, org.Namespace, field)
	if !known || name == "Id" || strings.EqualFold(name, "NamespacePrefix") {
		return scanRecordField{}
	}
	declared, exact := definition.Fields[name]
	if !exact || !stableScanFieldResolution(definition, org.Namespace, field, name) {
		return scanRecordField{}
	}
	// The formula reader resolves the selected name again. That lookup can
	// choose a package field or the special Id declaration.
	calculated := declared
	if calculatedName, ok := resolveSOQLFieldName(definition, org.Namespace, name); ok {
		calculated = definition.Fields[calculatedName]
	}
	if calculated.Type == storage.FieldSummary || strings.TrimSpace(calculated.Formula) != "" ||
		strings.TrimSpace(declared.Formula) != "" {
		return scanRecordField{}
	}
	return scanRecordField{name: name, reference: declared.Type == storage.FieldID || declared.Type == storage.FieldReference}
}

func stableScanFieldResolution(definition storage.ObjectDefinition, namespace, field, canonical string) bool {
	// ResolveFieldName checks these exact names before its case-folded walk.
	for _, token := range [...]string{field, storage.NamespaceTokenName(namespace, field), storage.StripNamespaceToken(namespace, field)} {
		if _, exact := definition.Fields[token]; exact {
			return true
		}
	}
	// Custom and compound names can encounter additional namespace/component
	// matches. Keep their non-exact resolution on the ordinary reader.
	if strings.Contains(field, "__") {
		return false
	}
	for name := range definition.Fields {
		if name != canonical && strings.EqualFold(name, field) {
			return false
		}
	}
	return true
}

func (field scanRecordField) value(org storage.OrgState, definition storage.ObjectDefinition, record storage.Record, path string, userIDs ...storage.ID) (storage.Value, bool) {
	if field.name == "" {
		return recordValue(org, definition, record, path, userIDs...)
	}
	if field.name == "Id" {
		return storage.IDValue(record.ID), true
	}
	if record.HasExplicitNull(field.name) {
		return storage.NullValue(), true
	}
	if value, ok := recordFieldValue(org, record, field.name); ok {
		if field.reference {
			value = idFieldValue(value)
		}
		return value, true
	}
	return missingRecordFieldValue(org, definition, record, field.name, userIDs...)
}
