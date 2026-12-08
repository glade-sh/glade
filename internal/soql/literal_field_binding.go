package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Each literal predicate binds its relationship path once. A relationship may
// select a different target object on each row, so each target has its own
// field readers and literal class.
type literalFieldBinding struct {
	path         string
	uniformClass literalClass
	relations    map[predicateFieldKey][]storage.Relationship
	readers      map[string]literalRecordFields
}

type literalClass uint8

const (
	plainLiteral literalClass = iota
	currencyLiteral
	idLiteral
)

func classifyLiteralFields(fields []storage.Field, known bool) literalClass {
	if !known || len(fields) == 0 {
		return plainLiteral
	}
	currency, id := true, true
	for _, field := range fields {
		currency = currency && strings.EqualFold(field.DisplayType, "CURRENCY")
		id = id && (field.Type == storage.FieldID || field.Type == storage.FieldReference)
	}
	if currency {
		return currencyLiteral
	}
	if id {
		return idLiteral
	}
	return plainLiteral
}

type literalRecordFields struct {
	name, currency string
	calculated     *storage.Field
	class          literalClass
	amount         scanRecordField
}

type literalRecord struct {
	binding *literalFieldBinding
	fields  literalRecordFields
	owner   storage.Record
}

func (r *literalRecord) read(org storage.OrgState, definition storage.ObjectDefinition, record storage.Record, field string, actors ...storage.ID) (storage.Value, bool) {
	if r == nil {
		return recordValue(org, definition, record, field, actors...)
	}
	r.owner = record
	r.fields = r.binding.readers[definition.APIName]
	if r.fields.calculated != nil && !record.HasExplicitNull(r.fields.name) {
		if value, ok := resolvedCalculatedFieldValue(org, definition, record, *r.fields.calculated, actors...); ok {
			return value, true
		}
	}
	return r.fields.amount.value(org, definition, record, field, actors...)
}

// prepareOwner pairs the declaration with the field readers for this target
// while the predicate binds, before a scan has any rows.
func (b *literalFieldBinding) prepareOwner(org storage.OrgState, definition storage.ObjectDefinition, field, name string, declared storage.Field) storage.Field {
	reader := literalRecordFields{name: name}
	// System fields have dedicated record readers. A stored or calculated
	// amount uses the declaration chosen here throughout the scan.
	_, system := canonicalSystemFieldName(field)
	if !system && !strings.EqualFold(field, "TimeZoneSidKey") && !strings.EqualFold(field, "NamespacePrefix") {
		reader.amount = scanRecordField{name: name, reference: declared.Type == storage.FieldID || declared.Type == storage.FieldReference}
		if formulaName, ok := resolveSOQLFieldName(definition, org.Namespace, name); ok {
			formula := definition.Fields[formulaName]
			if formula.Type == storage.FieldSummary || strings.TrimSpace(formula.Formula) != "" {
				reader.calculated = &formula
				declared = formula
			}
		}
	}
	reader.class = classifyLiteralFields([]storage.Field{declared}, true)
	if reader.class == currencyLiteral {
		reader.currency = "CurrencyIsoCode"
		if iso, ok := resolveSOQLFieldName(definition, org.Namespace, reader.currency); ok {
			reader.currency = iso
		}
	}
	b.readers[definition.APIName] = reader
	return declared
}

func (s *predicateScratch) literalField(org storage.OrgState, definition storage.ObjectDefinition, field string) *literalFieldBinding {
	key := predicateFieldKey{object: definition.APIName, field: field}
	if s != nil {
		if b, ok := s.literalFields[key]; ok {
			return b
		}
	}
	if local, qualified := stripQualifiedCurrentObjectField(org, definition, field); qualified {
		field = local
	}
	b := &literalFieldBinding{path: field, readers: make(map[string]literalRecordFields)}
	var visited map[predicateFieldKey]bool
	if strings.Contains(field, ".") {
		b.relations = make(map[predicateFieldKey][]storage.Relationship)
		visited = make(map[predicateFieldKey]bool)
		// Preparing alternate parents may install an unloaded schema and seed
		// its records. Keep that discovery local to this binding.
		org = org.CloneObjectsShallow(1)
	}
	b.uniformClass = classifyLiteralFields(resolveFieldDefinitions(org, definition, field, b, visited))
	if s != nil {
		if s.literalFields == nil {
			s.literalFields = make(map[predicateFieldKey]*literalFieldBinding)
		}
		s.literalFields[key] = b
	}
	return b
}
