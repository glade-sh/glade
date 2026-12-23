package gladecli

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

const untypedMetadataValueMessage = `Error parsing file:  Only the following configurations are supported : 1) if the type is mentioned i.g. type="xsi:boolean" 2) With metadata CRUD API with fullName required`

// checkCustomMetadataValues reports the first problem of each custom metadata
// record. A value element with neither an xsi:type nor xsi:nil="true" stops the
// reading of the file. The org looks for the others in this order, by field name
// within a step:
//
//  1. values for fields the type does not have;
//  2. text over the length of its field;
//  3. a FieldDefinition value whose controlling field holds an object the org
//     cannot resolve;
//  4. references to objects, fields and records that do not exist;
//  5. a FieldDefinition value without a value in its controlling field;
//  6. all required fields without a value, FieldDefinition fields last.
//
// Only the types this project declares are checked. The steps that need every
// component of the org apply to the plain org alone. Standard entities and
// fields that metadata cannot refer to (gaps.txt of the native rows) stay open.
//
// NATIVE custom_metadata_values internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func (d *componentDeployment) checkCustomMetadataValues() {
	if d.p.Namespace != "" || len(d.p.SourceNamespaces) != 0 || len(d.index.CustomMetadataRecords) == 0 {
		return
	}
	types := make(map[string]metadataRecordType)
	for _, object := range d.composed {
		if object.File == "" || !strings.HasSuffix(strings.ToLower(object.Name), "__mdt") {
			continue
		}
		if _, foreign := foreignName(object.Name, true); foreign {
			continue
		}
		fields := make(map[string]metadataRecordField)
		for _, child := range object.Children {
			if child.Element == "fields" {
				fields[strings.ToLower(child.Name)] = metadataRecordField{child.Name, child.Node}
			}
		}
		types[strings.ToLower(object.Name)] = metadataRecordType{object.Name, fields}
	}
	files := make(map[string]bool, len(d.p.CustomMetadataFiles))
	for _, path := range d.p.CustomMetadataFiles {
		files[path] = true
	}
	records := make(map[string]bool)
	for _, record := range d.index.CustomMetadataRecords {
		records[strings.ToLower(record.FullName)] = true
	}
	for _, record := range d.index.CustomMetadataRecords {
		typ, declared := types[strings.ToLower(record.ObjectName)]
		if !declared || !files[record.File] {
			continue
		}
		if value := d.untypedMetadataValue(record.File); value != nil {
			d.report(metadataValueCode, record.File, untypedMetadataValueMessage, value.Line, value.Column)
			continue
		}
		if message := d.customMetadataProblem(typ, record, records); message != "" {
			d.report(metadataValueCode, record.File, message, 0, 0)
		}
	}
}

type metadataRecordType struct {
	name   string
	fields map[string]metadataRecordField
}

type metadataRecordField struct {
	name string
	node *project.MetadataNode
}

func (f metadataRecordField) refersTo(target string) bool {
	return f.node.Value("type") == "MetadataRelationship" && f.node.Value("referenceTo") == target
}

// controllingField returns the lower-case name of the field that holds the
// object of a FieldDefinition value.
func (f metadataRecordField) controllingField() string {
	name := f.node.Value("metadataRelationshipControllingField")
	return strings.ToLower(name[strings.LastIndex(name, ".")+1:])
}

// mayHaveDefault reports a field that can fill a value the record leaves out:
// one with a default value, or a picklist unless its own values are listed
// here without a default.
func (f metadataRecordField) mayHaveDefault() bool {
	if f.node.Child("defaultValue") != nil {
		return true
	}
	if f.node.Value("type") != "Picklist" {
		return false
	}
	values := f.node.Child("valueSet").Child("valueSetDefinition")
	return values == nil || slices.ContainsFunc(values.Children, func(value *project.MetadataNode) bool {
		return value.Name == "value" && value.Value("default") == "true"
	})
}

type metadataRecordValue struct {
	text  string
	given bool // false for a nil value
}

func (d *componentDeployment) customMetadataProblem(typ metadataRecordType, record schema.CustomMetadataRecord, records map[string]bool) string {
	values := make(map[string]metadataRecordValue, len(record.Values))
	var unknown []string
	empty := d.emptyMetadataValues(record)
	for _, value := range record.Values {
		key := strings.ToLower(value.Field)
		if _, ok := typ.fields[key]; !ok {
			unknown = append(unknown, value.Field)
		}
		values[key] = metadataRecordValue{value.Value, !value.Nil || empty[key]}
	}
	if d.plain && len(unknown) != 0 {
		slices.Sort(unknown)
		return typ.name + ": could not find fields: " + strings.Join(unknown, ", ")
	}
	fields := make([]metadataRecordField, 0, len(typ.fields))
	for _, field := range typ.fields {
		fields = append(fields, field)
	}
	slices.SortFunc(fields, func(a, b metadataRecordField) int {
		last := func(f metadataRecordField) int {
			if f.refersTo("FieldDefinition") {
				return 1
			}
			return 0
		}
		return cmp.Or(last(a)-last(b), strings.Compare(a.name, b.name))
	})
	for _, field := range fields {
		text := values[strings.ToLower(field.name)].text
		if limit := metadataTextLimit(field.node); limit > 0 && utf8.RuneCountInString(text) > limit {
			return fmt.Sprintf("%s: data value too large: %s (max length=%d)", field.node.Value("label"), strings.ReplaceAll(text, "\n", " "), limit)
		}
	}
	controlled := func(absent bool) string {
		for _, field := range fields {
			if !field.refersTo("FieldDefinition") || !values[strings.ToLower(field.name)].given {
				continue
			}
			controlling, ok := typ.fields[field.controllingField()]
			if !ok {
				continue
			}
			value := values[strings.ToLower(controlling.name)]
			if absent && !value.given || !absent && value.given && (value.text == "" || d.unresolvedEntity(value.text)) {
				return "Required fields are missing: [" + controlling.name + "]"
			}
		}
		return ""
	}
	if message := controlled(false); message != "" {
		return message
	}
	for _, field := range fields {
		value := values[strings.ToLower(field.name)]
		if value.given && field.node.Value("type") == "MetadataRelationship" {
			if message := d.metadataReferenceProblem(field, value.text, values, records); message != "" {
				return message
			}
		}
	}
	if message := controlled(true); message != "" {
		return message
	}
	var required, controlledFields []string
	if record.Label == "" {
		required = append(required, "MasterLabel")
	}
	for _, field := range fields {
		value, listed := values[strings.ToLower(field.name)]
		if field.node.Value("required") != "true" || value.text != "" || !listed && field.mayHaveDefault() {
			continue
		}
		if field.refersTo("FieldDefinition") {
			controlledFields = append(controlledFields, field.name)
		} else {
			required = append(required, field.name)
		}
	}
	slices.Sort(required)
	if required = append(required, controlledFields...); len(required) != 0 {
		return "Required fields are missing: [" + strings.Join(required, ", ") + "]"
	}
	return ""
}

func (d *componentDeployment) metadataReferenceProblem(field metadataRecordField, text string, values map[string]metadataRecordValue, records map[string]bool) string {
	switch target := field.node.Value("referenceTo"); target {
	case "EntityDefinition":
		if text == "" {
			return "Required field is missing: " + field.name
		}
		if d.unresolvedEntity(text) {
			return "In field: " + field.name + " - no CustomObject named " + text + " found"
		}
	case "FieldDefinition":
		object := values[field.controllingField()].text
		if d.plain && object != "" && strings.HasSuffix(strings.ToLower(text), "__c") && !strings.Contains(text, ".") && !d.hasField(object, text) {
			for _, declared := range d.composed {
				if strings.EqualFold(declared.Name, object) {
					object = declared.Name
				}
			}
			return "In field: " + field.name + " - no CustomField named " + object + "." + text + " found"
		}
	default:
		if name := strings.TrimSuffix(target, "__mdt") + "." + text; d.plain && !records[strings.ToLower(name)] {
			return "In field: " + field.name + " - no CustomMetadata named " + name + " found"
		}
	}
	return ""
}

// unresolvedEntity reports an object name no metadata reference can resolve. A
// standard object that this org lacks is a different problem and stays open.
func (d *componentDeployment) unresolvedEntity(name string) bool {
	if neverDeployedObject(name) {
		return true
	}
	if _, standard := storage.ResolveKnownStandardObjectName(name); standard || fixedObject(name) {
		return false
	}
	return d.missingObject(name)
}

// metadataTextLimit returns the length a text field holds, or 0 for a field
// without a captured limit.
func metadataTextLimit(field *project.MetadataNode) int {
	switch field.Value("type") {
	case "Text":
		length, _ := strconv.Atoi(field.Value("length"))
		return length
	case "TextArea", "Url":
		return 255
	}
	return 0
}

// emptyMetadataValues returns the lower-case fields whose value is an empty
// element. The loaded record does not tell it from a nil value.
func (d *componentDeployment) emptyMetadataValues(record schema.CustomMetadataRecord) map[string]bool {
	absent := 0
	for _, value := range record.Values {
		if value.Nil {
			absent++
		}
	}
	if absent == 0 {
		return nil
	}
	data, err := d.p.ReadFile(record.File)
	if err != nil || bytes.Count(data, []byte(`nil="true"`)) >= absent {
		return nil
	}
	root, err := project.ParseMetadata(data)
	if err != nil {
		return nil
	}
	empty := make(map[string]bool)
	for _, node := range root.Children {
		if value := node.Child("value"); node.Name == "values" && value != nil && !value.Nil && value.Text == "" {
			empty[strings.ToLower(node.Value("field"))] = true
		}
	}
	return empty
}

// untypedMetadataValue returns the first value element of a record file with
// neither an xsi:type nor xsi:nil="true".
func (d *componentDeployment) untypedMetadataValue(path string) *project.MetadataNode {
	data, err := d.p.ReadFile(path)
	if err != nil || !mayHoldUntypedValue(data) {
		return nil
	}
	root, err := project.ParseMetadata(data)
	if err != nil {
		return nil
	}
	for _, node := range root.Children {
		if value := node.Child("value"); node.Name == "values" && value != nil && !value.Nil && !value.Typed {
			return value
		}
	}
	return nil
}

// mayHoldUntypedValue spares the usual record, whose values all have a type or
// are nil, a second parse.
func mayHoldUntypedValue(data []byte) bool {
	for {
		_, rest, found := bytes.Cut(data, []byte("<value"))
		if !found {
			return false
		}
		tag, after, _ := bytes.Cut(rest, []byte(">"))
		if !bytes.HasPrefix(tag, []byte("s")) && !bytes.Contains(tag, []byte(":type=")) && !bytes.Contains(tag, []byte(`:nil="true"`)) {
			return true
		}
		data = after
	}
}
