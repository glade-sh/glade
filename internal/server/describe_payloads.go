package server

import (
	"encoding/base64"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func isDefaultValuesRoute(parts []string) bool {
	return len(parts) == 2 && parts[1] == "defaultValues"
}

func isQuickActionsRoute(parts []string) bool {
	if len(parts) == 2 {
		return parts[1] == "quickActions"
	}
	if len(parts) == 3 {
		return parts[1] == "quickActions"
	}
	return len(parts) == 4 && parts[1] == "quickActions" && parts[3] == "defaultValues"
}

func isListViewsRoute(parts []string) bool {
	return isListViewCollectionRoute(parts) || (len(parts) == 4 && parts[1] == "listviews" && (parts[3] == "describe" || parts[3] == "results"))
}

func isListViewCollectionRoute(parts []string) bool {
	return len(parts) == 2 && parts[1] == "listviews"
}

func isRowTemplatePlaceholder(id storage.ID) bool {
	text := string(id)
	return strings.Contains(text, "{") || strings.Contains(text, "}")
}

func isObjectMetadataRoute(parts []string) bool {
	if len(parts) == 2 {
		return parts[1] == "layouts" || parts[1] == "compactLayouts"
	}
	if len(parts) == 3 && parts[1] == "describe" {
		return parts[2] == "layouts" || parts[2] == "approvalLayouts" || parts[2] == "namedLayouts" || parts[2] == "compactLayouts"
	}
	if len(parts) == 4 && parts[1] == "describe" && parts[2] == "compactLayouts" {
		return parts[3] != ""
	}
	return len(parts) == 3 && parts[1] == "namedLayouts"
}

func isCompactLayoutsRoute(parts []string) bool {
	return (len(parts) == 2 && parts[1] == "compactLayouts") ||
		(len(parts) == 3 && parts[1] == "describe" && parts[2] == "compactLayouts") ||
		(len(parts) == 4 && parts[1] == "describe" && parts[2] == "compactLayouts" && parts[3] != "")
}

func describePayload(def storage.ObjectDefinition, org *storage.OrgState) map[string]any {
	fields := make([]map[string]any, 0, len(def.Fields))
	names := make([]string, 0, len(def.Fields))
	for name := range def.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		field := org.CurrencyFieldForDescribe(def.APIName, def.Fields[name])
		field.PicklistValues = storage.StandardDescribePicklistValues(def.APIName, field)
		payload := describeFieldPayload(field, vm.SummaryResultField(org, field))
		applyRESTPicklistDependency(payload, def, field)
		fields = append(fields, payload)
	}
	return map[string]any{
		"name":                def.APIName,
		"apiName":             def.APIName,
		"label":               labelOrFallback(def.Label, def.APIName),
		"labelPlural":         labelOrFallback(def.PluralLabel, labelOrFallback(def.Label, def.APIName)),
		"custom":              strings.HasSuffix(def.APIName, "__c") || strings.HasSuffix(def.APIName, "__mdt"),
		"keyPrefix":           def.KeyPrefix,
		"fields":              fields,
		"searchable":          def.EnableSearch,
		"queryable":           true,
		"createable":          true,
		"updateable":          true,
		"deletable":           true,
		"recordTypeInfos":     describeRecordTypeInfos(def.RecordTypes),
		"defaultRecordTypeId": defaultRecordTypeID(def.RecordTypes),
		"childRelationships":  describeChildRelationships(def.APIName, org),
	}
}

func applyChangeEventDescribeCapabilities(payload map[string]any, def storage.ObjectDefinition, createable bool) {
	if storage.IsChangeEventObject(def) || (strings.HasSuffix(def.APIName, "ChangeEvent") && storage.IsKnownStandardObject(def.APIName)) {
		payload["queryable"], payload["createable"] = false, createable
		payload["updateable"], payload["deletable"] = false, false
	}
}

// describeFieldPayload describes field with the type and sizes of typed, which
// differs from it for a roll-up summary.
func describeFieldPayload(field, typed storage.Field) map[string]any {
	createable := field.Type != storage.FieldID && field.Type != storage.FieldCalculated
	if field.Createable != nil {
		createable = *field.Createable
	}
	updateable := createable
	if field.Updateable != nil {
		updateable = *field.Updateable
	}
	referenceTo := append([]string(nil), field.ReferenceTo...)
	sort.Strings(referenceTo)
	required := field.Required || field.Type == storage.FieldID || strings.EqualFold(field.APIName, "Id")
	compoundFieldName := strings.TrimSpace(field.CompoundFieldName)
	// Salesforce uses a lowercase vocabulary for the types of a REST describe.
	restType, soapType, length, byteLength := vm.RESTFieldFacets(typed)
	return map[string]any{
		"name":                  field.APIName,
		"apiName":               field.APIName,
		"label":                 labelOrFallback(field.Label, field.APIName),
		"type":                  restType,
		"soapType":              soapType,
		"byteLength":            byteLength,
		"dependentPicklist":     field.PicklistController != "",
		"dataType":              lightningFieldDataType(field),
		"length":                length,
		"nillable":              storage.FieldFlagValue(field.Nillable, !required),
		"required":              required,
		"accessible":            storage.FieldFlagValue(field.Accessible, true),
		"calculated":            field.Type == storage.FieldCalculated || strings.TrimSpace(field.Formula) != "",
		"compound":              describeFieldCompound(field),
		"compoundComponentName": describeCompoundComponentName(field, compoundFieldName),
		"compoundFieldName":     nullableString(compoundFieldName),
		"controllerName":        nullableString(field.PicklistController),
		"controllingFields":     append([]string(nil), field.FilteredLookupInfo.ControllingFields...),
		"createable":            createable,
		"custom":                strings.Contains(field.APIName, "__"),
		"extraTypeInfo":         describeFieldExtraTypeInfo(field),
		"filterable":            true,
		"filteredLookupInfo":    describeFilteredLookupInfo(field.FilteredLookupInfo),
		"htmlFormatted":         describeFieldHTMLFormatted(field),
		"inlineHelpText":        nullableString(field.InlineHelpText),
		"polymorphicForeignKey": len(referenceTo) > 1,
		"precision":             field.Precision,
		"reference":             field.Type == storage.FieldReference,
		"referenceTargetField":  nil,
		"scale":                 field.Scale,
		"searchPrefilterable":   false,
		"sortable":              field.Type != storage.FieldAddress && field.Type != storage.FieldLocation,
		"externalId":            field.ExternalID,
		"unique":                field.Unique,
		"idLookup":              field.Type == storage.FieldID || strings.EqualFold(field.APIName, "Id") || field.ExternalID,
		"referenceTo":           referenceTo,
		"referenceToInfos":      describeReferenceToInfos(referenceTo),
		"relationshipName":      nullableString(field.RelationshipName),
		"picklistValues":        describePicklistValues(field.PicklistValues),
		"nameField":             strings.EqualFold(field.APIName, "Name"),
		"updateable":            updateable,
	}
}

func describeReferenceToInfos(referenceTo []string) []map[string]any {
	out := make([]map[string]any, 0, len(referenceTo))
	for _, apiName := range referenceTo {
		apiName = strings.TrimSpace(apiName)
		if apiName == "" {
			continue
		}
		out = append(out, map[string]any{
			"apiName":    apiName,
			"name":       apiName,
			"nameFields": []string{"Name"},
		})
	}
	return out
}

func nullableString(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func describeFieldCompound(_ storage.Field) bool {
	return false
}

func describeCompoundComponentName(field storage.Field, compoundFieldName string) any {
	if compoundFieldName == "" {
		return nil
	}
	componentName := strings.TrimPrefix(field.APIName, compoundFieldName)
	componentName = strings.TrimPrefix(componentName, "_")
	if componentName == "" {
		return nil
	}
	return componentName
}

func describeFieldExtraTypeInfo(field storage.Field) any {
	displayType := strings.ToUpper(strings.TrimSpace(field.DisplayType))
	switch {
	case strings.Contains(displayType, "RICHTEXT"):
		return "RichTextArea"
	case strings.Contains(displayType, "TEXTAREA") || strings.Contains(displayType, "LONGTEXT"):
		return "PlainTextArea"
	default:
		return nil
	}
}

func describeFieldHTMLFormatted(field storage.Field) bool {
	return strings.Contains(strings.ToUpper(strings.TrimSpace(field.DisplayType)), "RICHTEXT")
}

func describeFilteredLookupInfo(info storage.FilteredLookupInfo) any {
	if len(info.ControllingFields) == 0 && !info.Dependent && !info.OptionalFilter {
		return nil
	}
	return map[string]any{
		"controllingFields": append([]string(nil), info.ControllingFields...),
		"dependent":         info.Dependent,
		"optionalFilter":    info.OptionalFilter,
	}
}

func lightningFieldDataType(field storage.Field) string {
	switch field.Type {
	case storage.FieldString:
		return "String"
	case storage.FieldPicklist:
		return "Picklist"
	case storage.FieldMultiPicklist:
		return "Multipicklist"
	case storage.FieldBoolean:
		return "Boolean"
	case storage.FieldInteger:
		return "Int"
	case storage.FieldDecimal:
		return "Double"
	case storage.FieldDate:
		return "Date"
	case storage.FieldDateTime:
		return "DateTime"
	case storage.FieldReference, storage.FieldID:
		return "Reference"
	case storage.FieldCalculated:
		return "Calculated"
	default:
		if field.DisplayType != "" {
			return strings.Title(strings.ToLower(field.DisplayType))
		}
		return string(field.Type)
	}
}

func defaultRecordTypeID(recordTypes []storage.RecordTypeInfo) string {
	for _, recordType := range recordTypes {
		if recordType.Default && recordType.ID != "" {
			return string(recordType.ID)
		}
	}
	for _, recordType := range recordTypes {
		if recordType.ID != "" && (recordType.Active || recordType.Available) {
			return string(recordType.ID)
		}
	}
	return "012000000000000AAA"
}

func applyRESTIndependentPicklistFacets(payload map[string]any, definition storage.ObjectDefinition, field storage.Field, profile string) {
	if field.PicklistController != "" {
		return
	}
	entries, _ := payload["picklistValues"].([]map[string]any)
	if len(entries) == 0 {
		return
	}
	nameType := definition.APIName == "Name" && field.APIName == "Type"
	if profile != "P0" && profile != "P1" && !(profile == "PU" && nameType) {
		return
	}

	var nullLabels map[string]bool
	if profile == "P0" && nameType && !field.PicklistValuesConfigured {
		nullLabels = make(map[string]bool)
		// A value is unlabeled only when no saved entry for it has a label.
		for _, value := range field.PicklistValues {
			if value.Label != "" {
				nullLabels[value.Value] = false
			} else if _, seen := nullLabels[value.Value]; !seen {
				nullLabels[value.Value] = true
			}
		}
	}
	for _, entry := range entries {
		entry["validFor"] = nil
		if value, _ := entry["value"].(string); nullLabels[value] {
			entry["label"] = nil
		}
	}
}

func describePicklistValues(values []storage.PicklistValue) []map[string]any {
	out := make([]map[string]any, 0, len(values))
	for _, value := range values {
		out = append(out, map[string]any{
			"value":        value.Value,
			"label":        labelOrFallback(value.Label, value.Value),
			"active":       value.Active,
			"defaultValue": value.Default,
		})
	}
	return out
}

// applyRESTPicklistDependency gives each picklist entry its validFor: null for
// an independent field, else the controlling values it is valid for, as bits
// from the most significant of the first byte, in groups of three bytes. A
// checkbox controls by false, then true.
// NATIVE describe_rest_dependent_picklist/org.tsv
func applyRESTPicklistDependency(payload map[string]any, def storage.ObjectDefinition, field storage.Field) {
	entries, _ := payload["picklistValues"].([]map[string]any)
	if len(entries) == 0 {
		return
	}
	positions := map[string]int{}
	if field.PicklistController != "" {
		// A standard dependency without its value settings here is not known.
		if len(field.PicklistValueSettings) == 0 && !strings.HasSuffix(field.APIName, "__c") {
			return
		}
		name, ok := storage.ResolveFieldName(def, "", field.PicklistController)
		if !ok {
			return
		}
		payload["controllerName"] = name
		controller := def.Fields[name]
		// The bit of an inactive controlling value is not captured.
		if slices.ContainsFunc(controller.PicklistValues, func(value storage.PicklistValue) bool { return !value.Active }) {
			return
		}
		if controller.Type == storage.FieldBoolean {
			positions["unchecked"], positions["checked"] = 0, 1
		} else {
			for i, value := range controller.PicklistValues {
				positions[value.Value] = i
			}
		}
	}
	settings := map[string][]string{}
	for _, setting := range field.PicklistValueSettings {
		settings[setting.ValueName] = setting.ControllingFieldValues
	}
	for _, entry := range entries {
		if field.PicklistController == "" {
			entry["validFor"] = nil
			continue
		}
		value, _ := entry["value"].(string)
		var bits []byte
		for _, control := range settings[value] {
			index, known := positions[control]
			if !known {
				continue
			}
			for index/8 >= len(bits) {
				bits = append(bits, 0, 0, 0)
			}
			bits[index/8] |= 1 << uint(7-index%8)
		}
		entry["validFor"] = base64.StdEncoding.EncodeToString(bits)
	}
}

func describeRecordTypeInfos(recordTypes []storage.RecordTypeInfo) []map[string]any {
	sorted := append([]storage.RecordTypeInfo(nil), recordTypes...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].DeveloperName == sorted[j].DeveloperName {
			if sorted[i].Name == sorted[j].Name {
				return sorted[i].ID < sorted[j].ID
			}
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].DeveloperName < sorted[j].DeveloperName
	})
	out := make([]map[string]any, 0, len(sorted))
	for _, recordType := range sorted {
		out = append(out, map[string]any{
			"recordTypeId":             recordType.ID.String(),
			"developerName":            recordType.DeveloperName,
			"name":                     labelOrFallback(recordType.Name, recordType.DeveloperName),
			"active":                   recordType.Active,
			"available":                recordType.Available,
			"defaultRecordTypeMapping": recordType.Default,
		})
	}
	return out
}

func describeChildRelationships(objectName string, org *storage.OrgState) []map[string]any {
	if org == nil {
		return []map[string]any{}
	}
	var childNames []string
	children := org.ReadChildRelations[objectName]
	if org.ReadChildRelations != nil {
		childNames = slices.Collect(maps.Keys(children))
	} else {
		childNames = make([]string, 0, len(org.Objects))
		for childName := range org.Objects {
			if !org.SuppressesSpreadObject(childName) {
				childNames = append(childNames, childName)
			}
		}
	}
	sort.Strings(childNames)
	out := make([]map[string]any, 0)
	for _, childName := range childNames {
		relations := org.Objects[childName].Definition.Relations
		if org.ReadChildRelations != nil {
			relations = children[childName]
		}
		relationships := slices.Clone(relations)
		sort.Slice(relationships, func(i, j int) bool {
			if relationships[i].Field == relationships[j].Field {
				return relationships[i].ChildRelationship < relationships[j].ChildRelationship
			}
			return relationships[i].Field < relationships[j].Field
		})
		for _, relationship := range relationships {
			if !relationshipTargetsObject(relationship, objectName) {
				continue
			}
			out = append(out, map[string]any{
				"cascadeDelete":       relationship.CascadeDelete,
				"childSObject":        childName,
				"deprecatedAndHidden": false,
				"field":               relationship.Field,
				"relationshipName":    relationship.ChildRelationship,
				"restrictedDelete":    relationship.RestrictedDelete,
			})
		}
	}
	return out
}

// The REST captures at APIs 62.0 and 67.0 supply Scorecard relationship
// metadata independently of which child definitions the source-backed org has loaded.
func capturedScorecardRESTChildRelationships(org *storage.OrgState, parent, version string, loaded []map[string]any) []map[string]any {
	if (parent != "Scorecard" && parent != "Group" && parent != "User") || (version != "v62.0" && version != "v67.0") || !org.StandardSpreadSourceBacked() {
		return loaded
	}
	profile, captured := storage.StandardDescribeCaptureProfile(org.ResolvedFeaturesReadOnly())
	if !captured {
		return loaded
	}
	if parent == "Group" {
		// Group describes omit the reverse edge from Scorecard.OwnerId.
		return slices.DeleteFunc(loaded, func(row map[string]any) bool {
			return row["childSObject"] == "Scorecard" && row["field"] == "OwnerId"
		})
	}
	if parent == "User" {
		for _, row := range loaded {
			if row["childSObject"] != "Scorecard" {
				continue
			}
			switch row["field"] {
			case "CreatedById", "LastModifiedById", "OwnerId":
				row["relationshipName"] = nil
				row["junctionIdListNames"] = []string{}
				row["junctionReferenceTo"] = []string{}
			}
		}
		return loaded
	}
	if profile != "P0" && profile != "PU" {
		return loaded
	}

	var capturedRows []map[string]any
	projected := make(map[[2]string]bool)
	found := storage.VisitStandardChildRelationships(parent, func(child string, relation storage.Relationship) {
		projected[[2]string{child, relation.Field}] = true
		// This row in the shared catalog is absent from the P0 and PU captures.
		if child == "PendingServiceRoutingInteractionInfo" && relation.Field == "TargetObjectId" {
			return
		}
		capturedRows = append(capturedRows, map[string]any{
			"cascadeDelete":       relation.CascadeDelete,
			"childSObject":        child,
			"deprecatedAndHidden": false,
			"field":               relation.Field,
			"junctionIdListNames": []string{},
			"junctionReferenceTo": []string{},
			"relationshipName":    nullableString(relation.ChildRelationship),
			"restrictedDelete":    relation.RestrictedDelete,
		})
	})
	if !found {
		return loaded
	}
	for _, row := range loaded {
		key := [2]string{row["childSObject"].(string), row["field"].(string)}
		if !projected[key] {
			capturedRows = append(capturedRows, row)
		}
	}
	return capturedRows
}

func relationshipTargetsObject(relationship storage.Relationship, objectName string) bool {
	for _, parent := range relationship.ParentObjects {
		if strings.EqualFold(parent, objectName) {
			return true
		}
	}
	return false
}

func labelOrFallback(label, fallback string) string {
	if label != "" {
		return label
	}
	return fallback
}

func listViewsPayload(def storage.ObjectDefinition, version string) map[string]any {
	return map[string]any{
		"done":       true,
		"size":       0,
		"listviews":  []map[string]any{},
		"objectType": def.APIName,
		"url":        "/services/data/" + version + "/sobjects/" + def.APIName + "/listviews",
		"message":    "List view metadata is not modeled; returning an empty local stub.",
	}
}

func (s *Server) listViewsPayload(def storage.ObjectDefinition, version string) map[string]any {
	views := s.Source.ListViews[def.APIName]
	if len(views) == 0 {
		return listViewsPayload(def, version)
	}
	items := make([]map[string]any, 0, len(views))
	for _, view := range views {
		base := "/services/data/" + version + "/sobjects/" + def.APIName + "/listviews/" + view.ID
		items = append(items, map[string]any{
			"id":             view.ID,
			"developerName":  view.DeveloperName,
			"label":          view.Label,
			"describeUrl":    base + "/describe",
			"resultsUrl":     base + "/results",
			"soqlCompatible": true,
			"url":            base,
		})
	}
	return map[string]any{
		"done":           true,
		"size":           len(items),
		"listviews":      items,
		"sobjectType":    def.APIName,
		"nextRecordsUrl": nil,
	}
}

func (s *Server) handleListViewMetadata(w http.ResponseWriter, object storage.ObjectState, version string, parts []string) {
	if len(parts) != 4 || parts[1] != "listviews" {
		writeSalesforceError(w, errUnsupportedFeature, "SObject list view describe and result execution are not modeled in the local server; collection discovery returns an empty local stub")
		return
	}
	if len(s.Source.ListViews[object.Definition.APIName]) == 0 {
		writeSalesforceError(w, errUnsupportedFeature, "SObject list view describe and result execution are not modeled in the local server; collection discovery returns an empty local stub")
		return
	}
	view, ok := s.findListView(object.Definition.APIName, parts[2])
	if !ok {
		writeSalesforceError(w, errUnknownEndpoint, "list view not found")
		return
	}
	switch parts[3] {
	case "describe":
		writeJSON(w, http.StatusOK, s.listViewDescribePayload(object.Definition, version, view))
	case "results":
		writeJSON(w, http.StatusOK, s.listViewResultsPayload(object, version, view))
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) findListView(objectName, idOrName string) (listViewMetadata, bool) {
	for _, view := range s.Source.ListViews[objectName] {
		if view.ID == idOrName || strings.EqualFold(view.DeveloperName, idOrName) {
			return view, true
		}
	}
	return listViewMetadata{}, false
}

func (s *Server) listViewDescribePayload(def storage.ObjectDefinition, version string, view listViewMetadata) map[string]any {
	columns := view.Columns
	if len(columns) == 0 {
		columns = []string{"Id"}
		if _, ok := def.Fields["Name"]; ok {
			columns = append(columns, "Name")
		}
	}
	describeColumns, shown := s.listViewColumns(def, columns)
	if payload, ok := s.listViewQuery(def, version, view, describeColumns); ok {
		return payload
	}
	// Keep the existing response for scopes and expressions we cannot render.
	displayColumns := make([]map[string]any, 0, shown)
	for _, column := range describeColumns[:shown] {
		displayColumns = append(displayColumns, map[string]any{
			"fieldNameOrPath": column["fieldNameOrPath"],
			"label":           column["label"],
			"sortable":        column["sortable"],
		})
	}
	query := "SELECT " + strings.Join(columns, ", ") + " FROM " + def.APIName
	base := "/services/data/" + version + "/sobjects/" + def.APIName + "/listviews/" + view.ID
	return map[string]any{
		"id":             view.ID,
		"developerName":  view.DeveloperName,
		"label":          view.Label,
		"sobjectType":    def.APIName,
		"columns":        describeColumns,
		"displayColumns": displayColumns,
		"query":          query,
		"describeUrl":    base + "/describe",
		"resultsUrl":     base + "/results",
		"url":            base,
	}
}

func (s *Server) listViewResultsPayload(object storage.ObjectState, version string, view listViewMetadata) map[string]any {
	columns := view.Columns
	if len(columns) == 0 {
		columns = []string{"Id"}
		if _, ok := object.Definition.Fields["Name"]; ok {
			columns = append(columns, "Name")
		}
	}
	// The records hold the columns the describe of the view lists.
	described, _ := s.listViewColumns(object.Definition, columns)
	columns = make([]string, 0, len(described))
	for _, column := range described {
		columns = append(columns, column["fieldNameOrPath"].(string))
	}
	ids := make([]string, 0, len(object.Records))
	for id, record := range object.Records {
		if !record.System.IsDeleted && (s.access == nil || s.access.Visible(object.Definition.APIName, record)) {
			ids = append(ids, string(id))
		}
	}
	sort.Strings(ids)
	rows := make([]map[string]any, 0, len(ids))
	for _, idText := range ids {
		record := object.Records[storage.ID(idText)]
		rows = append(rows, s.listViewRecordPayload(object.Definition, record, version, columns))
	}
	return map[string]any{
		"id":         view.ID,
		"label":      view.Label,
		"size":       len(rows),
		"done":       true,
		"columns":    columns,
		"records":    rows,
		"query":      "SELECT " + strings.Join(columns, ", ") + " FROM " + object.Definition.APIName,
		"listViewId": view.ID,
	}
}

func compactLayoutsPayload(def storage.ObjectDefinition) map[string]any {
	return map[string]any{
		"compactLayouts":         []map[string]any{},
		"defaultCompactLayoutId": nil,
		"objectType":             def.APIName,
		"message":                "Compact layout metadata is not modeled; returning an empty local stub.",
	}
}

func (s *Server) compactLayoutsPayload(def storage.ObjectDefinition, parts []string) map[string]any {
	layouts := s.Source.Compact[def.APIName]
	if len(layouts) == 0 {
		return compactLayoutsPayload(def)
	}
	items := make([]map[string]any, 0, len(layouts))
	for _, layout := range layouts {
		items = append(items, map[string]any{
			"id":            layout.ID,
			"developerName": layout.DeveloperName,
			"label":         layout.Label,
			"fields":        layout.Fields,
			"objectType":    def.APIName,
		})
	}
	defaultID := layouts[0].ID
	payload := map[string]any{
		"compactLayouts":         items,
		"defaultCompactLayoutId": defaultID,
		"objectType":             def.APIName,
	}
	if len(parts) == 4 {
		for _, item := range items {
			if item["id"] == parts[3] || strings.EqualFold(fmt.Sprint(item["developerName"]), parts[3]) {
				return item
			}
		}
	}
	return payload
}

func (s *Server) hasLayoutMetadata(objectName string) bool {
	return len(s.Source.Layouts[objectName]) > 0
}

func (s *Server) layoutMetadataPayload(def storage.ObjectDefinition, version string, parts []string) map[string]any {
	layouts := s.Source.Layouts[def.APIName]
	items := make([]map[string]any, 0, len(layouts))
	for _, layout := range layouts {
		items = append(items, s.layoutMetadataItemPayload(def, version, layout))
	}
	if len(parts) == 3 && parts[1] == "namedLayouts" {
		for _, item := range items {
			if strings.EqualFold(fmt.Sprint(item["name"]), parts[2]) {
				return item
			}
		}
	}
	return map[string]any{
		"layouts":    items,
		"objectType": def.APIName,
		"url":        "/services/data/" + version + "/sobjects/" + def.APIName + "/describe/layouts",
	}
}

func (s *Server) layoutMetadataItemPayload(def storage.ObjectDefinition, version string, layout layoutMetadata) map[string]any {
	base := "/services/data/" + version + "/sobjects/" + def.APIName + "/namedLayouts/" + url.PathEscape(layout.Name)
	namespace := ""
	if s.Org != nil {
		namespace = s.Org.Namespace
	}
	item := map[string]any{
		"id":           layout.ID,
		"name":         layout.Name,
		"objectType":   def.APIName,
		"url":          base,
		"layoutType":   "Full",
		"mode":         "View",
		"recordTypeId": defaultRecordTypeID(def.RecordTypes),
		"sections":     []map[string]any{},
	}
	if len(layout.Sections) > 0 {
		item["sections"] = sourceLayoutSectionsPayload(layout, def, namespace)
	}
	return item
}

func objectResourcePayload(object storage.ObjectState, version string, a *vm.DataAccess) map[string]any {
	return map[string]any{
		"objectDescribe": objectSummaryPayload(object.Definition, version),
		"recentItems":    recentPayload(object, version, defaultRecentLimit, a),
	}
}

func objectSummaryPayload(def storage.ObjectDefinition, version string) map[string]any {
	name := def.APIName
	label := def.Label
	if label == "" {
		label = name
	}
	base := "/services/data/" + version + "/sobjects/" + name
	describe := base + "/describe"
	urls := map[string]string{
		"rowTemplate":     base + "/{ID}",
		"defaultValues":   base + "/defaultValues?recordTypeId&fields",
		"describe":        describe,
		"updated":         base + "/updated",
		"deleted":         base + "/deleted",
		"items":           base,
		"layouts":         describe + "/layouts",
		"approvalLayouts": describe + "/approvalLayouts",
		"compactLayouts":  base + "/compactLayouts",
		"namedLayouts":    base + "/namedLayouts/{LAYOUT_NAME}",
		"quickActions":    base + "/quickActions",
		"listviews":       base + "/listviews",
	}
	if name != "User" {
		urls["recent"] = base + "/recent"
	}
	return map[string]any{
		"name":      name,
		"label":     label,
		"keyPrefix": def.KeyPrefix,
		"custom":    strings.HasSuffix(name, "__c"),
		"urls":      urls,
	}
}

func readableKey(a *vm.DataAccess, object, field string) bool {
	return a == nil || a.Object(object, "isAccessible") && a.ReadField(object, field)
}

func findExternalIDRecord(a *vm.DataAccess, object storage.ObjectState, fieldName string, field storage.Field, value storage.Value) (storage.Record, storage.ID, int) {
	name := object.Definition.APIName
	if !readableKey(a, name, fieldName) {
		return storage.Record{}, "", 0
	}
	matches := make([]storage.ID, 0, 1)
	for id, record := range object.Records {
		if record.System.IsDeleted {
			continue
		}
		storedValue, ok := record.Fields[fieldName]
		if !ok || !storageValuesEqual(field, storedValue, value) || a != nil && !a.Visible(name, record) {
			continue
		}
		matches = append(matches, id)
	}
	if len(matches) != 1 {
		return storage.Record{}, "", len(matches)
	}
	id := matches[0]
	record := object.Records[id]
	if record.ID == "" {
		record.ID = id
	}
	if record.Object == "" {
		record.Object = object.Definition.APIName
	}
	return record, id, 1
}

func writeExternalIDLookupResult(w http.ResponseWriter, objectName, fieldName string, matches int) bool {
	switch matches {
	case 1:
		return true
	case 0:
		writeSalesforceError(w, errUnknownRecord)
	default:
		writeSalesforceError(w, errDuplicateValue, fmt.Sprintf("external id %s.%s matched multiple records", objectName, fieldName))
	}
	return false
}

func externalIDValueFromPath(field storage.Field, raw string) (storage.Value, error) {
	switch field.Type {
	case storage.FieldID, storage.FieldReference:
		return storage.IDValue(storage.ID(raw)), nil
	case storage.FieldInteger:
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return storage.Value{}, fmt.Errorf("invalid external id integer value %q", raw)
		}
		return storage.IntegerValue(value), nil
	case storage.FieldBoolean:
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return storage.Value{}, fmt.Errorf("invalid external id boolean value %q", raw)
		}
		return storage.BooleanValue(value), nil
	case storage.FieldDecimal:
		return storage.DecimalValue(raw), nil
	case storage.FieldDate:
		return storage.DateValue(raw), nil
	case storage.FieldDateTime:
		return storage.DateTimeValue(raw), nil
	default:
		return storage.StringValue(raw), nil
	}
}

func storageValuesEqual(field storage.Field, left, right storage.Value) bool {
	if left.Kind == storage.ValueString && right.Kind == storage.ValueString && !field.CaseSensitive {
		return strings.EqualFold(left.String, right.String)
	}
	if left.Kind != right.Kind {
		if left.Kind == storage.ValueID && right.Kind == storage.ValueString {
			if !field.CaseSensitive {
				return strings.EqualFold(string(left.ID), right.String)
			}
			return string(left.ID) == right.String
		}
		if left.Kind == storage.ValueString && right.Kind == storage.ValueID {
			if !field.CaseSensitive {
				return strings.EqualFold(left.String, string(right.ID))
			}
			return left.String == string(right.ID)
		}
		return false
	}
	switch left.Kind {
	case storage.ValueNull:
		return true
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
		return left.String == right.String
	case storage.ValueDecimal:
		return left.Decimal == right.Decimal
	case storage.ValueInteger:
		return left.Integer == right.Integer
	case storage.ValueBoolean:
		return left.Boolean == right.Boolean
	case storage.ValueID:
		return left.ID == right.ID
	default:
		return false
	}
}

func recordPayload(record storage.Record, version string, objectName string, id storage.ID) map[string]any {
	return recordPayloadWithProjection(record, version, objectName, id, nil, false)
}

func (s *Server) restRecordDefinition(definition storage.ObjectDefinition) storage.ObjectDefinition {
	if s.lightningObjects[definition.APIName] {
		view := s.Org.CloneObjectsShallow(0)
		if _, object, ok := findOrgObject(&view, definition.APIName); ok {
			return object.Definition
		}
	}
	return definition
}

func recordFieldProjectionFromRequest(w http.ResponseWriter, r *http.Request, definition storage.ObjectDefinition, namespace string) ([]string, bool, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("fields"))
	if raw == "" {
		return nil, false, true
	}
	fields := make([]string, 0)
	seen := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		requested := strings.TrimSpace(part)
		if requested == "" {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, requested)
		if !ok {
			writeSalesforceError(w, errInvalidField, fmt.Sprintf("No such column %q on entity %q", requested, definition.APIName))
			return nil, false, false
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		fields = append(fields, canonical)
	}
	if len(fields) == 0 {
		return nil, false, true
	}
	return fields, true, true
}

func recordPayloadWithProjection(record storage.Record, version string, objectName string, id storage.ID, projection []string, projected bool) map[string]any {
	if record.Object != "" {
		objectName = record.Object
	}
	if record.ID != "" {
		id = record.ID
	}
	visibleID := id
	if storage.IsProjectEventSubscriber(record) {
		visibleID = storage.EventSubscriberVisibleID
		if triggerID := storage.ProjectEventSubscriberTriggerID(record); triggerID != "" {
			id = triggerID
		}
	}
	out := map[string]any{
		"attributes": map[string]any{
			"type": objectName,
			"url":  "/services/data/" + version + "/sobjects/" + objectName + "/" + string(id),
		},
		"Id": string(visibleID),
	}
	if projected {
		for _, name := range projection {
			if name == "Id" {
				continue
			}
			if system := restSystemField(record.System, name); system != "" {
				out[name] = system
			} else if value, ok := record.Fields[name]; ok {
				out[name] = storageValueJSON(value)
			} else {
				out[name] = nil
			}
		}
		return out
	}
	fieldNames := make([]string, 0, len(record.Fields)+len(record.ExplicitNulls))
	seen := make(map[string]bool, len(record.Fields)+len(record.ExplicitNulls))
	for name := range record.Fields {
		if name == "Id" || name == "attributes" {
			continue
		}
		fieldNames = append(fieldNames, name)
		seen[name] = true
	}
	for name, isNull := range record.ExplicitNulls {
		if !isNull || name == "Id" || name == "attributes" || seen[name] {
			continue
		}
		fieldNames = append(fieldNames, name)
	}
	sort.Strings(fieldNames)
	for _, name := range fieldNames {
		if value, ok := record.Fields[name]; ok {
			out[name] = storageValueJSON(value)
			continue
		}
		out[name] = nil
	}
	return out
}

func compositeRetrieveFields(w http.ResponseWriter, definition storage.ObjectDefinition, namespace, rawFields string) ([]string, bool, bool) {
	if strings.TrimSpace(rawFields) == "" {
		return nil, false, true
	}
	parts := strings.Split(rawFields, ",")
	fields := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, raw := range parts {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		canonical, ok := storage.ResolveFieldName(definition, namespace, name)
		if !ok {
			writeSalesforceError(w, errInvalidField, fmt.Sprintf("unknown field %s.%s", definition.APIName, name))
			return nil, false, false
		}
		if seen[canonical] {
			continue
		}
		seen[canonical] = true
		fields = append(fields, canonical)
	}
	if len(fields) == 0 {
		return nil, false, true
	}
	return fields, true, true
}

func projectedRecordPayload(record storage.Record, version string, objectName string, id storage.ID, fields []string) map[string]any {
	if record.Object != "" {
		objectName = record.Object
	}
	if record.ID != "" {
		id = record.ID
	}
	out := map[string]any{
		"attributes": map[string]any{
			"type": objectName,
			"url":  "/services/data/" + version + "/sobjects/" + objectName + "/" + string(id),
		},
		"Id": string(id),
	}
	for _, name := range fields {
		if name == "Id" {
			continue
		}
		if value, ok := record.Fields[name]; ok {
			out[name] = storageValueJSON(value)
			continue
		}
		out[name] = nil
	}
	return out
}

func storageValueJSON(value storage.Value) any {
	switch value.Kind {
	case storage.ValueNull:
		return nil
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
		return value.String
	case storage.ValueInteger:
		return value.Integer
	case storage.ValueBoolean:
		return value.Boolean
	case storage.ValueDecimal:
		return value.Decimal
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueList:
		items := make([]any, 0, len(value.List))
		for _, item := range value.List {
			items = append(items, storageValueJSON(item))
		}
		return items
	default:
		return nil
	}
}

const (
	defaultRecentLimit = 25
	maxRecentLimit     = 200
)

func recentLimit(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultRecentLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 || limit > maxRecentLimit {
		return 0, fmt.Errorf("limit must be a positive integer no greater than 200")
	}
	return limit, nil
}

func recentPayload(object storage.ObjectState, version string, limit int, a *vm.DataAccess) []map[string]any {
	ids := make([]string, 0, len(object.Records))
	for id, record := range object.Records {
		if record.System.IsDeleted || a != nil && !a.Visible(object.Definition.APIName, record) {
			continue
		}
		ids = append(ids, string(id))
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ids)))
	if len(ids) > limit {
		ids = ids[:limit]
	}
	out := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		record := object.Records[storage.ID(id)]
		name := id
		if value, ok := record.Fields["Name"]; ok && (a == nil || a.ReadField(object.Definition.APIName, "Name")) {
			name = value.String
		}
		objectName := record.Object
		if objectName == "" {
			objectName = object.Definition.APIName
		}
		out = append(out, map[string]any{"Id": id, "Name": name, "attributes": map[string]any{"type": objectName, "url": "/services/data/" + version + "/sobjects/" + objectName + "/" + id}})
	}
	return out
}

type updatedResourcePayload struct {
	LatestDateCovered string   `json:"latestDateCovered"`
	IDs               []string `json:"ids"`
}

type deletedResourcePayload struct {
	EarliestDateAvailable string                 `json:"earliestDateAvailable"`
	LatestDateCovered     string                 `json:"latestDateCovered"`
	DeletedRecords        []deletedResourceEntry `json:"deletedRecords"`
}

type deletedResourceEntry struct {
	ID          string `json:"id"`
	DeletedDate string `json:"deletedDate"`
}

func updatedPayload(object storage.ObjectState, r *http.Request, a *vm.DataAccess) (updatedResourcePayload, error) {
	bounds, err := queryDateBounds(r)
	if err != nil {
		return updatedResourcePayload{}, err
	}
	ids := make([]string, 0, len(object.Records))
	latest := ""
	for id, record := range object.Records {
		if record.System.IsDeleted || a != nil && !a.Visible(object.Definition.APIName, record) {
			continue
		}
		stamp := recordChangeTimestamp(record.System)
		if stamp == "" || !timestampInBounds(stamp, bounds) {
			continue
		}
		ids = append(ids, string(id))
		if compareTimestamps(stamp, latest) > 0 {
			latest = stamp
		}
	}
	sort.Strings(ids)
	return updatedResourcePayload{LatestDateCovered: latest, IDs: ids}, nil
}

func deletedPayload(object storage.ObjectState, r *http.Request) (deletedResourcePayload, error) {
	return deletedPayloadFor(object, r, nil)
}

func deletedPayloadFor(object storage.ObjectState, r *http.Request, a *vm.DataAccess) (deletedResourcePayload, error) {
	bounds, err := queryDateBounds(r)
	if err != nil {
		return deletedResourcePayload{}, err
	}
	ids := make([]string, 0, len(object.Records))
	deletedDates := make(map[string]string, len(object.Records))
	earliest := ""
	latest := ""
	for id, record := range object.Records {
		if !record.System.IsDeleted || a != nil && !a.Visible(object.Definition.APIName, record) {
			continue
		}
		stamp := recordChangeTimestamp(record.System)
		if stamp == "" {
			continue
		}
		if earliest == "" || compareTimestamps(stamp, earliest) < 0 {
			earliest = stamp
		}
		if !timestampInBounds(stamp, bounds) {
			continue
		}
		stringID := string(id)
		ids = append(ids, stringID)
		deletedDates[stringID] = stamp
		if compareTimestamps(stamp, latest) > 0 {
			latest = stamp
		}
	}
	sort.Strings(ids)
	records := make([]deletedResourceEntry, 0, len(ids))
	for _, id := range ids {
		records = append(records, deletedResourceEntry{ID: id, DeletedDate: deletedDates[id]})
	}
	return deletedResourcePayload{EarliestDateAvailable: earliest, LatestDateCovered: latest, DeletedRecords: records}, nil
}

type dateBounds struct {
	hasStart bool
	start    time.Time
	hasEnd   bool
	end      time.Time
}

func queryDateBounds(r *http.Request) (dateBounds, error) {
	query := r.URL.Query()
	var bounds dateBounds
	if raw := firstQueryValue(query, "start", "startDate"); raw != "" {
		start, err := parseRESTTimestamp(raw)
		if err != nil {
			return bounds, fmt.Errorf("malformed start date %q", raw)
		}
		bounds.hasStart = true
		bounds.start = start
	}
	if raw := firstQueryValue(query, "end", "endDate"); raw != "" {
		end, err := parseRESTTimestamp(raw)
		if err != nil {
			return bounds, fmt.Errorf("malformed end date %q", raw)
		}
		bounds.hasEnd = true
		bounds.end = end
	}
	return bounds, nil
}

func firstQueryValue(query map[string][]string, names ...string) string {
	for _, name := range names {
		for _, value := range query[name] {
			if value != "" {
				return value
			}
		}
	}
	return ""
}

func recordChangeTimestamp(system storage.SystemFields) string {
	if system.LastModifiedDate != "" {
		return system.LastModifiedDate
	}
	if system.SystemModstamp != "" {
		return system.SystemModstamp
	}
	return system.CreatedDate
}

func timestampInBounds(stamp string, bounds dateBounds) bool {
	if !bounds.hasStart && !bounds.hasEnd {
		return true
	}
	parsed, err := parseRESTTimestamp(stamp)
	if err != nil {
		return false
	}
	if bounds.hasStart && parsed.Before(bounds.start) {
		return false
	}
	if bounds.hasEnd && !parsed.Before(bounds.end) {
		return false
	}
	return true
}

func compareTimestamps(left, right string) int {
	if right == "" {
		if left == "" {
			return 0
		}
		return 1
	}
	leftTime, leftErr := parseRESTTimestamp(left)
	rightTime, rightErr := parseRESTTimestamp(right)
	if leftErr == nil && rightErr == nil {
		switch {
		case leftTime.Before(rightTime):
			return -1
		case leftTime.After(rightTime):
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(left, right)
}

func parseRESTTimestamp(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.000-0700",
		"2006-01-02T15:04:05.000Z0700",
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05Z0700",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("malformed date")
}

func (s *Server) recentAllPayload(version string, limit int) []map[string]any {
	out := make([]map[string]any, 0)
	for name, object := range s.Org.Objects {
		if s.access != nil && !s.access.Object(name, "isAccessible") {
			continue
		}
		out = append(out, recentPayload(object, version, limit, s.access)...)
	}
	sort.Slice(out, func(i, j int) bool {
		left, _ := out[i]["Id"].(string)
		right, _ := out[j]["Id"].(string)
		return left > right
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func toolingDiscoveryPayload(version string) map[string]string {
	base := "/services/data/" + version + "/tooling/"
	names := []string{"apexCache", "apexCacheWarmer", "apexManifest", "completions", "composite", "executeAnonymous", "jobs", "query", "runTestsAsynchronous", "runTestsSynchronous", "sandboxAuth", "search", "serviceTemplates", "sobjects"}
	major := canonicalRESTMajor(version)
	if major >= 64 {
		names = append(names, "tests")
	}
	if major >= 67 {
		names = append(names, "runIntegrationTestsAsynchronous", "runIntegrationTestsSynchronous", "symbols")
	}
	if major >= 68 {
		names = append(names, "apexCompileResults")
	}
	resources := make(map[string]string, len(names))
	for _, name := range names {
		resources[name] = base + name
	}
	return resources
}

func metadataRESTDiscoveryPayload(version string) map[string]string {
	base := "/services/data/" + version + "/metadata"
	return map[string]string{
		"components":       base + "/components",
		"deployRequest":    base + "/deployRequest",
		"describe":         base + "/describe",
		"describeMetadata": base + "/describeMetadata",
		"listMetadata":     base + "/listMetadata",
		"retrieveRequest":  base + "/retrieveRequest",
	}
}

func isMetadataReadDiscoveryRoute(name string) bool {
	switch name {
	case "components", "describe", "describeMetadata", "listMetadata":
		return true
	default:
		return false
	}
}

func metadataReadDiscoveryUnsupportedMessage(name string) string {
	switch name {
	case "components":
		return "Metadata REST component discovery is not implemented in the local server; use source files and glade inspect/check for local metadata state"
	case "describe", "describeMetadata":
		return "Metadata REST describeMetadata is not implemented in the local server; use SObject describe and project metadata files for local shape information"
	case "listMetadata":
		return "Metadata REST listMetadata is not implemented in the local server; use source file discovery for local metadata listings"
	default:
		return "Metadata REST read/discovery is not implemented in the local server"
	}
}

func bulkJobsDiscoveryPayload(version string) map[string]string {
	base := "/services/data/" + version + "/jobs"
	return map[string]string{
		"query":  base + "/query",
		"ingest": base + "/ingest",
	}
}

func resourceDiscoveryPayload(version string) map[string]string {
	base := "/services/data/" + version
	return map[string]string{
		"actions":      base + "/actions",
		"analytics":    base + "/analytics",
		"appMenu":      base + "/appMenu",
		"chatter":      base + "/chatter",
		"composite":    base + "/composite",
		"connect":      base + "/connect",
		"jobs":         base + "/jobs",
		"limits":       base + "/limits",
		"metadata":     base + "/metadata",
		"process":      base + "/process",
		"query":        base + "/query",
		"queryAll":     base + "/queryAll",
		"quickActions": base + "/quickActions",
		"recent":       base + "/recent",
		"search":       base + "/search",
		"sobjects":     base + "/sobjects",
		"support":      base + "/support",
		"tabs":         base + "/tabs",
		"theme":        base + "/theme",
		"tooling":      base + "/tooling",
		"wave":         base + "/wave",
	}
}

func (s *Server) apiVersionDiscoveryPayload() []apiVersionEntry {
	versions := make([]apiVersionEntry, 0, len(storage.SupportedRESTAPIVersions))
	for _, version := range storage.SupportedRESTAPIVersions {
		versions = append(versions, apiVersionEntry{
			Version: version,
			Label:   "GLADE Local API v" + version,
			URL:     "/services/data/v" + version,
		})
	}
	return versions
}

func unsupportedRESTNamespaceMessage(namespace string) (string, bool) {
	display, ok := unsupportedRESTNamespaces[namespace]
	if !ok {
		return "", false
	}
	return display + " REST namespace is not implemented in the local server", true
}

func compositeResults(results []dml.Result, referenceIDs []string) []map[string]any {
	return compositeResultRows(results, referenceIDs, false)
}

func compositeUpsertResults(results []dml.Result, referenceIDs []string) []map[string]any {
	return compositeResultRows(results, referenceIDs, true)
}

func compositeAllOrNoneRollbackResults(results []dml.Result) []dml.Result {
	out := make([]dml.Result, len(results))
	copy(out, results)
	for i, result := range out {
		if !result.Success {
			continue
		}
		out[i].Success = false
		out[i].StatusCode = "ALL_OR_NONE_OPERATION_ROLLED_BACK"
		out[i].Error = "Record rolled back because not all records were valid and the request was using AllOrNone header"
		out[i].Errors = []dml.Error{{
			StatusCode: "ALL_OR_NONE_OPERATION_ROLLED_BACK",
			Message:    "Record rolled back because not all records were valid and the request was using AllOrNone header",
			Fields:     []string{},
		}}
	}
	return out
}

func compositeResultRows(results []dml.Result, referenceIDs []string, includeCreated bool) []map[string]any {
	out := make([]map[string]any, 0, len(results))
	for i, result := range results {
		row := map[string]any{"id": result.ID, "success": result.Success, "errors": []map[string]any{}}
		if includeCreated {
			row["created"] = result.UpsertCreated
		}
		if i < len(referenceIDs) && referenceIDs[i] != "" {
			row["referenceId"] = referenceIDs[i]
		}
		if !result.Success {
			row["errors"] = compositeErrorRows(result)
			// A failed insert row has no id, including collection upsert.
			if result.ID == "" && (!includeCreated || result.UpsertCreated) {
				delete(row, "id")
			}
		}
		out = append(out, row)
	}
	return out
}

func compositeErrorRows(result dml.Result) []map[string]any {
	if len(result.Errors) == 0 {
		statusCode := result.StatusCode
		if statusCode == "" {
			statusCode = salesforceErrorCode(errDMLFailure)
		}
		statusCode, message, fields := restDMLFieldError(statusCode, result.Error, result.Fields, []string{})
		return []map[string]any{{"statusCode": statusCode, "message": message, "fields": fields}}
	}
	errors := make([]map[string]any, 0, len(result.Errors))
	for _, err := range result.Errors {
		statusCode := err.StatusCode
		if statusCode == "" {
			statusCode = salesforceErrorCode(errDMLFailure)
		}
		statusCode, message, fields := restDMLFieldError(statusCode, err.Message, err.Fields, []string{})
		errors = append(errors, map[string]any{"statusCode": statusCode, "message": message, "fields": fields})
	}
	return errors
}

func nonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func splitPath(path string) []string {
	raw := strings.Split(strings.Trim(path, "/"), "/")
	out := raw[:0]
	for _, part := range raw {
		if part != "" {
			unescaped, err := url.PathUnescape(part)
			if err != nil {
				unescaped = part
			}
			out = append(out, unescaped)
		}
	}
	return out
}

func URL(addr string) string {
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		return addr
	}
	return fmt.Sprintf("http://%s", addr)
}
