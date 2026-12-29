package automation

import (
	"bytes"
	"encoding/xml"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowUnreadReference is the resource of a value for which the loader has none of the
// given sources, such as $Label.Name or $User.Email. The value is unknown then, not
// empty, and the step that uses it fails (flow_value.go in dml). Each filter, each written
// value and each input of a subflow goes through here.
func flowUnreadReference(value flowValueXML, constants map[string]flowValueXML, sources ...string) string {
	reference := strings.TrimSpace(value.ElementReference)
	if _, constant := constants[strings.ToLower(reference)]; constant || strings.HasPrefix(strings.ToLower(reference), "$globalconstant.") {
		return ""
	}
	for _, source := range sources {
		if source != "" {
			return ""
		}
	}
	return reference
}

// flowMarkUnread keeps the reference of a value that a flow writes or passes on.
func flowMarkUnread(update storage.WorkflowFieldUpdate, value flowValueXML) storage.WorkflowFieldUpdate {
	update.UnreadReference = flowUnreadReference(value, nil, update.LiteralValue, update.Formula, update.SourceField)
	return update
}

// flowRecordFilter is a filter of Get, Update or Delete Records.
func flowRecordFilter(filter flowFilterXML, variables map[string]flowVariableXML, constants map[string]flowValueXML, lookups []flowRecordLookupXML) storage.WorkflowCriteriaItem {
	item := storage.WorkflowCriteriaItem{
		Field:       trimObjectPrefix(strings.TrimSpace(filter.Field)),
		Operation:   flowOperator(strings.TrimSpace(filter.Operator)),
		Value:       flowLiteralOrVariableOrConstantValue(filter.Value, variables, constants),
		SourceField: flowLookupCriteriaSourceFieldValue(filter.Value, variables, constants, lookups),
	}
	item.UnreadReference = flowUnreadReference(filter.Value, constants, item.Value, item.SourceField)
	item.Related = strings.Contains(strings.TrimSpace(filter.Field), ".")
	item.Certain = filter.certain
	return item
}

// flowFiltersTheRecord reports a flow in which an Update Records element on $Record has a
// filter.
func flowFiltersTheRecord(raw flowXML) bool {
	for _, update := range raw.RecordUpdates {
		if strings.TrimSpace(update.Object) == "" && flowUpdatesTriggeringRecord(update.InputReference) && len(update.Filters) != 0 {
			return true
		}
	}
	return false
}

// flowMarkFilterOrigins marks each filter of Get, Update and Delete Records whose value
// has a certain origin. The engine compares every other filter as release 0.5.4 did: the
// loader names a value by a short reference, and the engine reads what the interview
// holds under that name, which is not always what the flow means.
//
// Certain is: a fixed value; the date, the time and the fault message of the flow; a
// field of the running user; a field of $Record or $Record__Prior that no resource of
// the flow shares its name with and that no Assignment of the flow fills; a field of the one record of a Get Records element
// that no other resource shares its name with; and a simple variable that only the flow
// itself fills, by Assignments of a fixed value, of another such variable or of a stored
// field of these two records, or that the caller of the flow gives. Everything else is
// not: a field of a record variable, a formula, a field of a parent, the output of an
// action or a loop, a variable that an Assignment fills from a calculated field.
func flowMarkFilterOrigins(raw *flowXML, data []byte, definitions ...map[string]storage.ObjectDefinition) {
	names, written := flowResourceNames(data)
	if bytes.Contains(data, []byte("<scheduledPaths>")) {
		written["$record__prior"] = "scheduledPaths" // A path that runs later has no record as it was before.
	}
	origin := flowOrigins{raw: raw, names: names, written: written, variables: map[string]flowVariableXML{}, constants: map[string]bool{}, gets: map[string]string{}, seen: map[string]bool{}}
	if len(definitions) > 0 {
		origin.definitions = definitions[0]
	}
	for _, variable := range raw.Variables {
		origin.variables[strings.ToLower(strings.TrimSpace(variable.Name))] = variable
	}
	for _, constant := range raw.Constants {
		origin.constants[strings.ToLower(strings.TrimSpace(constant.Name))] = true
	}
	for _, lookup := range raw.RecordLookups {
		if lookup.StoreOutputAutomatically && lookup.GetFirstRecordOnly {
			origin.gets[strings.ToLower(strings.TrimSpace(firstNonBlank(lookup.Name, lookup.Label)))] = strings.TrimSpace(lookup.Object)
		}
	}
	for i := range raw.RecordLookups {
		for j := range raw.RecordLookups[i].Filters {
			raw.RecordLookups[i].Filters[j].certain = origin.certain(raw.RecordLookups[i].Filters[j].Value)
		}
	}
	for i := range raw.RecordUpdates {
		for j := range raw.RecordUpdates[i].Filters {
			raw.RecordUpdates[i].Filters[j].certain = origin.certain(raw.RecordUpdates[i].Filters[j].Value)
		}
	}
	for i := range raw.RecordDeletes {
		for j := range raw.RecordDeletes[i].Filters {
			raw.RecordDeletes[i].Filters[j].certain = origin.certain(raw.RecordDeletes[i].Filters[j].Value)
		}
	}
}

type flowOrigins struct {
	raw       *flowXML
	names     map[string]int    // How many resources and elements of the flow have a name.
	written   map[string]string // What fills a name outside an Assignment, such as a loop.
	variables map[string]flowVariableXML
	constants map[string]bool
	gets      map[string]string // The object of each Get Records element that finds one record.
	seen      map[string]bool
	// definitions are the objects of the project, where the loader has them.
	definitions map[string]storage.ObjectDefinition
}

func (o flowOrigins) certain(value flowValueXML) bool {
	reference := strings.ToLower(strings.TrimSpace(value.ElementReference))
	if reference == "" {
		// A text with a merge field such as {!Total} is no fixed value.
		return value.Formula == "" && value.Expression == "" && !strings.Contains(value.StringValue, "{!")
	}
	if o.constants[reference] || strings.HasPrefix(reference, "$globalconstant.") || reference == "$flow.currentdate" || reference == "$flow.currentdatetime" || reference == "$flow.faultmessage" {
		return true
	}
	root, field, dotted := strings.Cut(reference, ".")
	switch {
	case !dotted:
		return o.variable(reference)
	case strings.Contains(field, "."):
		return false // A field of a parent.
	case o.written[reference] != "":
		return false // A field that the flow itself assigns.
	case root == "$record" || root == "$record__prior":
		return o.names[field] == 0 && o.written[root] == ""
	case root == "$user":
		return true // A field of the running user: no name of the flow can stand for it.
	}
	return o.gets[root] != "" && o.names[root] == 1
}

// stored reports a field that the object stores: no formula and no roll-up summary. It
// is false where the loader does not know the object or the field.
func (o flowOrigins) stored(object, field string) bool {
	for name, definition := range o.definitions {
		if !strings.EqualFold(name, object) {
			continue
		}
		resolved, ok := storage.ResolveFieldName(definition, "", field)
		if !ok {
			return false
		}
		found := definition.Fields[resolved]
		return strings.TrimSpace(found.Formula) == "" && found.Type != storage.FieldSummary && found.Type != storage.FieldCalculated
	}
	return false
}

// variable reports a simple variable whose value is certain.
func (o flowOrigins) variable(name string) bool {
	variable, declared := o.variables[name]
	if !declared || variable.IsCollection || o.names[name] != 1 || o.written[name] != "" || o.seen[name] {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(variable.DataType)) {
	case "string", "number", "currency", "boolean", "date", "datetime":
	default:
		return false
	}
	o.seen[name] = true
	defer delete(o.seen, name)
	if !o.certainFixed(variable.Value) {
		return false
	}
	for _, assignment := range o.raw.Assignments {
		for _, item := range assignment.Items {
			if !strings.EqualFold(strings.TrimSpace(item.AssignToReference), name) {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(item.Operator), "Assign") || len(item.merge) != 0 || !o.certainFixed(item.Value) {
				return false
			}
		}
	}
	return true
}

// certainFixed reports what a variable can be filled with: a fixed value, another variable
// whose value is certain, or a stored field of $Record or of the one record of a Get
// Records element. A calculated field is not: an Assignment copies what the engine holds
// for it, which is not always what a query answers.
func (o flowOrigins) certainFixed(value flowValueXML) bool {
	reference := strings.ToLower(strings.TrimSpace(value.ElementReference))
	if reference == "" {
		return value.Formula == "" && value.Expression == "" && !strings.Contains(value.StringValue, "{!")
	}
	if o.constants[reference] || strings.HasPrefix(reference, "$globalconstant.") {
		return true
	}
	root, field, dotted := strings.Cut(reference, ".")
	switch {
	case !dotted:
		return o.variable(reference)
	case strings.Contains(field, "."), o.written[reference] != "":
		return false
	case root == "$user":
		return true
	case root == "$record":
		return o.names[field] == 0 && o.stored(o.raw.Start.Object, field)
	}
	return o.gets[root] != "" && o.names[root] == 1 && o.stored(o.gets[root], field)
}

// flowResourceNames reads the names of the resources and elements of a flow, and what
// fills a name outside an Assignment: the output of Get Records, of an action or of a
// subflow, a loop, the Id of a created record.
func flowResourceNames(data []byte) (names map[string]int, written map[string]string) {
	names, written = map[string]int{}, map[string]string{}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var path []string
	for {
		token, err := decoder.Token()
		if err != nil {
			return names, written
		}
		switch t := token.(type) {
		case xml.StartElement:
			path = append(path, t.Name.Local)
		case xml.EndElement:
			if len(path) > 0 {
				path = path[:len(path)-1]
			}
		case xml.CharData:
			text := strings.ToLower(strings.TrimSpace(string(t)))
			if text == "" || len(path) < 3 {
				continue
			}
			switch tag := path[len(path)-1]; {
			case tag == "name" && (len(path) == 3 || path[len(path)-2] == "fields"):
				names[text]++
			case path[1] != "assignments" && (tag == "assignToReference" || tag == "assignNextValueToReference" || tag == "assignRecordIdToReference" || tag == "outputReference"):
				written[text] = path[1]
			case tag == "assignToReference" && strings.Contains(text, "."):
				written[text] = path[1] // A field of a record that an Assignment fills.
			}
		}
	}
}
