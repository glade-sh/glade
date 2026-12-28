package server

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// The columns of a list view describe.
// NATIVE describe_rest_list_view/org.tsv

type listViewColumn struct {
	path, label, kind string
	searchable        bool
	sortable          bool
	// keys are the columns a relationship adds to the hidden ones.
	keys []listViewColumn
}

// listViewSortLabels are the ascending and descending labels of a column type.
var listViewSortLabels = map[string][2]string{
	"string": {"Z-A", "A-Z"}, "url": {"Z-A", "A-Z"}, "email": {"Z-A", "A-Z"},
	"picklist": {"Low to High", "High to Low"}, "boolean": {"Deselected", "Selected"},
	"date": {"New to Old", "Old to New"}, "datetime": {"New to Old", "Old to New"},
	"currency": {"9-0", "0-9"}, "double": {"9-0", "0-9"}, "int": {"9-0", "0-9"}, "percent": {"9-0", "0-9"}, "phone": {"9-0", "0-9"},
	"reference": {"Ascending", "Descending"},
}

// listViewAccountTokens are the column names of Account that are not field
// names. Some have a label of their own.
var listViewAccountTokens = map[string]struct{ field, label string }{
	"PHONE1": {"Phone", "Phone"}, "TYPE": {"Type", "Type"},
	"ADDRESS1_STREET": {field: "BillingStreet"}, "ADDRESS1_CITY": {field: "BillingCity"}, "ADDRESS1_STATE": {field: "BillingState"},
	"ADDRESS1_ZIP": {field: "BillingPostalCode"}, "ADDRESS1_COUNTRY": {field: "BillingCountry"},
}

func (s *Server) listViewColumn(def storage.ObjectDefinition, token string) listViewColumn {
	custom := strings.HasSuffix(def.APIName, "__c")
	object := labelOrFallback(def.Label, def.APIName)
	upper := strings.ToUpper(token)
	system := func(path, label, kind string, keys ...listViewColumn) listViewColumn {
		return listViewColumn{path: path, label: label, kind: kind, sortable: true, keys: keys}
	}
	user := func(relation, label string) listViewColumn {
		return system(relation+".Alias", label+" Alias", "string",
			listViewColumn{path: relation + ".Id", label: "User ID", kind: "id"},
			listViewColumn{path: relation + "Id", label: label + " ID", kind: "reference"})
	}
	switch upper {
	case "OWNER.ALIAS", "CORE.USERS.ALIAS":
		column := user("Owner", "Owner")
		if custom {
			column.keys[0].label = "Owner ID"
		} else {
			column.label = object + " Owner Alias"
		}
		// An owner that may be a queue is named by NameOrAlias.
		if owner, ok := def.Fields["OwnerId"]; custom || ok && slices.Contains(owner.ReferenceTo, "Group") {
			column.path = "Owner.NameOrAlias"
		}
		return column
	case "CREATEDBY_USER.ALIAS":
		return user("CreatedBy", "Created By")
	case "UPDATEDBY_USER.ALIAS":
		return user("LastModifiedBy", "Last Modified By")
	case "CREATED_DATE":
		return system("CreatedDate", "Created Date", "datetime")
	case "LAST_UPDATE":
		return system("LastModifiedDate", "Last Modified Date", "datetime")
	}
	name, label := token, ""
	if rest, ok := strings.CutPrefix(upper, strings.ToUpper(def.APIName)+"."); ok {
		name = rest
		if known, ok := listViewAccountTokens[rest]; ok && def.APIName == "Account" {
			name, label = known.field, known.label
		}
	}
	key, ok := storage.ResolveFieldName(def, s.Org.Namespace, name)
	// NAME is the column of the name field, whatever the object calls it.
	if !ok && strings.EqualFold(name, "Name") {
		if named := storage.NameFieldName(def); named != "" {
			key, ok = named, true
		}
	}
	if !ok {
		return listViewColumn{path: token, label: token, kind: "string", sortable: true}
	}
	field := def.Fields[key]
	kind, _, _, _ := vm.RESTFieldFacets(vm.SummaryResultField(s.Org, field))
	column := listViewColumn{path: key, label: labelOrFallback(label, labelOrFallback(field.Label, key)), kind: kind}
	column.sortable = column.kind != "multipicklist" && column.kind != "textarea"
	formula := field.Type == storage.FieldCalculated || strings.TrimSpace(field.Formula) != ""
	column.searchable = !formula && slices.Contains([]string{"string", "picklist", "multipicklist", "email", "phone"}, column.kind)
	// A custom lookup shows the name of the record it points at. A lookup with
	// several targets, or to one without a known name field, shows its Id.
	if target := s.listViewLookupNameField(field); strings.HasSuffix(key, "__c") && target != "" {
		column.path = strings.TrimSuffix(key, "__c") + "__r." + target
		column.kind, column.searchable = "reference", false
		column.keys = []listViewColumn{{path: key, label: column.label, kind: "reference"}}
	}
	return column
}

// listViewColumns are the columns of a view, then the hidden ones: the Id and
// timestamps the view does not show, and the keys of its relationships.
func (s *Server) listViewColumns(def storage.ObjectDefinition, tokens []string) (columns []map[string]any, shown int) {
	seen := map[string]bool{}
	var keys []listViewColumn
	add := func(column listViewColumn, hidden bool) {
		if seen[column.path] {
			return
		}
		seen[column.path] = true
		entry := map[string]any{
			"fieldNameOrPath": column.path, "label": column.label, "type": column.kind,
			"hidden": hidden, "searchable": column.searchable, "sortable": column.sortable,
			"selectListItem": column.path, "ascendingLabel": nil, "descendingLabel": nil,
			"sortDirection": nil, "sortIndex": nil,
		}
		if column.kind == "picklist" || column.kind == "multipicklist" {
			entry["selectListItem"] = "toLabel(" + column.path + ")"
		}
		if labels, ok := listViewSortLabels[column.kind]; ok && !hidden {
			entry["ascendingLabel"], entry["descendingLabel"] = labels[0], labels[1]
		}
		if len(columns) == 0 {
			entry["sortDirection"], entry["sortIndex"] = "ascending", 0
		}
		columns = append(columns, entry)
	}
	for _, token := range tokens {
		column := s.listViewColumn(def, token)
		add(column, false)
		keys = append(keys, column.keys...)
	}
	shown = len(columns)
	id := labelOrFallback(def.Label, def.APIName) + " ID"
	if strings.HasSuffix(def.APIName, "__c") {
		id = "Record ID"
	}
	add(listViewColumn{path: "Id", label: id, kind: "id"}, true)
	for _, stamp := range [][2]string{{"CreatedDate", "Created Date"}, {"LastModifiedDate", "Last Modified Date"}, {"SystemModstamp", "System Modstamp"}} {
		// Every custom object has them; a standard object has those it declares.
		_, declared := storage.ResolveFieldName(def, s.Org.Namespace, stamp[0])
		if declared || strings.HasSuffix(def.APIName, "__c") {
			add(listViewColumn{path: stamp[0], label: stamp[1], kind: "datetime"}, true)
		}
	}
	for _, key := range keys {
		add(key, true)
	}
	return columns, shown
}

func (s *Server) listViewLookupNameField(field storage.Field) string {
	if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 || field.ReferenceTo[0] == "User" {
		return ""
	}
	target, ok := s.Org.Objects[field.ReferenceTo[0]]
	if definition := target.Definition; ok && len(definition.Fields) != 0 {
		return storage.NameFieldName(definition)
	}
	definition, _ := storage.StandardObjectDefinition(field.ReferenceTo[0])
	return storage.NameFieldName(definition)
}

// listViewRecordPayload is one record of the results of a view. A column of a
// parent's field is the parent record under its relationship name.
func (s *Server) listViewRecordPayload(def storage.ObjectDefinition, record storage.Record, version string, paths []string) map[string]any {
	var own []string
	for _, path := range paths {
		if !strings.Contains(path, ".") {
			own = append(own, path)
		}
	}
	out := projectedRecordPayload(record, version, def.APIName, record.ID, own)
	for _, path := range paths {
		relationship, name, found := strings.Cut(path, ".")
		if !found {
			continue
		}
		key := relationship + "Id"
		if custom, ok := strings.CutSuffix(relationship, "__r"); ok {
			key = custom + "__c"
		}
		parent, ok := out[relationship].(map[string]any)
		if !ok {
			out[relationship] = nil
		}
		id, _ := storageValueJSON(record.Fields[key]).(string)
		if id == "" {
			continue
		}
		for _, target := range def.Fields[key].ReferenceTo {
			state := s.Org.Objects[target]
			related, ok := state.Records[storage.ID(id)]
			if !ok {
				continue
			}
			field := name
			if field == "NameOrAlias" {
				if field = "Alias"; target != "User" {
					field = "Name"
				}
			}
			if parent == nil {
				parent = projectedRecordPayload(related, version, target, storage.ID(id), nil)
				out[relationship] = parent
			}
			parent[name] = nil
			if value, ok := related.Fields[field]; ok {
				parent[name] = storageValueJSON(value)
			}
		}
	}
	return out
}
