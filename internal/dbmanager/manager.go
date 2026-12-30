package dbmanager

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// ReadAccess applies to the current request only.
type ReadAccess interface {
	Object(string, string) bool
	ReadField(string, string) bool
	Visible(string, storage.Record) bool
}

type Manager struct {
	access ReadAccess
	schema func(string, storage.ObjectState) storage.ObjectDefinition
	Org    *storage.OrgState
	engine Engine
	// Zone is the time zone of the user, in which the page shows and takes a
	// datetime. Without one it is UTC.
	Zone *time.Location
}

func (m Manager) zone() *time.Location {
	if m.Zone == nil {
		return time.UTC
	}
	return m.Zone
}

// Engine saves the records of the editor.
type Engine interface {
	Insert([]storage.Record) []dml.Result
	Update([]storage.Record) []dml.Result
	Delete([]storage.Record) []dml.Result
	Undelete([]storage.Record) []dml.Result
}

func (m Manager) WithReadAccess(access ReadAccess, schema func(string, storage.ObjectState) storage.ObjectDefinition) Manager {
	m.access, m.schema = access, schema
	return m
}

// NewWithEngine saves through an engine that works on org.
func NewWithEngine(org *storage.OrgState, engine Engine) Manager {
	return Manager{Org: org, engine: engine}
}

func (m Manager) mutationEngine() Engine {
	if m.engine != nil {
		return m.engine
	}
	return &dml.RequestEngine{Engine: dml.NewEngine(m.Org)}
}

func New(org *storage.OrgState) Manager {
	return Manager{Org: org}
}

type ListObjectsOptions struct {
	Query string
}

type ObjectList struct {
	Objects []ObjectSummary `json:"objects"`
}

type ObjectSummary struct {
	Name         string             `json:"name"`
	Label        string             `json:"label"`
	PluralLabel  string             `json:"pluralLabel,omitempty"`
	KeyPrefix    string             `json:"keyPrefix,omitempty"`
	Category     string             `json:"category"`
	Capabilities ObjectCapabilities `json:"capabilities"`
	Records      int                `json:"records"`
}

type ObjectDetail struct {
	Name         string             `json:"name"`
	Label        string             `json:"label"`
	PluralLabel  string             `json:"pluralLabel,omitempty"`
	KeyPrefix    string             `json:"keyPrefix,omitempty"`
	Category     string             `json:"category"`
	Capabilities ObjectCapabilities `json:"capabilities"`
	Fields       []FieldEditor      `json:"fields"`
}

type ObjectCapabilities struct {
	Queryable   bool   `json:"queryable"`
	Createable  bool   `json:"createable"`
	Updateable  bool   `json:"updateable"`
	Deletable   bool   `json:"deletable"`
	Undeletable bool   `json:"undeletable"`
	Reason      string `json:"reason,omitempty"`
}

type FieldEditor struct {
	Name           string           `json:"name"`
	Label          string           `json:"label"`
	Type           string           `json:"type"`
	DisplayType    string           `json:"displayType,omitempty"`
	Control        string           `json:"control"`
	Required       bool             `json:"required"`
	Createable     bool             `json:"createable"`
	Updateable     bool             `json:"updateable"`
	Nillable       bool             `json:"nillable"`
	ReferenceTo    []string         `json:"referenceTo,omitempty"`
	PicklistValues []PicklistChoice `json:"picklistValues,omitempty"`
	DefaultValue   *FieldInput      `json:"defaultValue,omitempty"`
}

type PicklistChoice struct {
	Value   string `json:"value"`
	Label   string `json:"label"`
	Active  bool   `json:"active"`
	Default bool   `json:"default"`
}

type ListRecordsOptions struct {
	Query          string
	Limit          int
	Offset         int
	IncludeDeleted bool
}

type RecordList struct {
	Object  string      `json:"object"`
	Total   int         `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
	Records []RecordRow `json:"records"`
}

type RecordRow struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Title   string         `json:"title"`
	Deleted bool           `json:"deleted,omitempty"`
	Fields  map[string]any `json:"fields"`
	// Version changes with the values above. RecordDetail sets it, so that a
	// form can say which state of the record it shows.
	Version string `json:"version,omitempty"`
}

func recordVersion(row RecordRow) (string, error) {
	fields := make(map[string]any, len(row.Fields))
	for name, value := range row.Fields {
		// An empty field is stored as null or not at all.
		if value != nil {
			fields[name] = value
		}
	}
	data, err := json.Marshal([]any{row.ID, row.Deleted, fields})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:16]), nil
}

func (m Manager) ListObjects(opts ListObjectsOptions) ObjectList {
	if m.Org == nil {
		return ObjectList{}
	}
	query := strings.ToLower(strings.TrimSpace(opts.Query))
	names := make([]string, 0, len(m.Org.Objects))
	for name := range m.Org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	out := ObjectList{Objects: make([]ObjectSummary, 0, len(names))}
	for _, name := range names {
		if m.access != nil && !m.access.Object(name, "isAccessible") {
			continue
		}
		object := m.Org.Objects[name]
		category, capabilities := objectCategoryAndCapabilities(name, object.Definition)
		summary := ObjectSummary{
			Name:         firstNonEmpty(object.Definition.APIName, name),
			Label:        firstNonEmpty(object.Definition.Label, object.Definition.APIName, name),
			PluralLabel:  object.Definition.PluralLabel,
			KeyPrefix:    object.Definition.KeyPrefix,
			Category:     category,
			Capabilities: capabilities,
		}
		if query != "" && !objectSummaryMatches(summary, query) {
			continue
		}
		summary.Records = m.liveRecordCount(name, object)
		out.Objects = append(out.Objects, summary)
	}
	return out
}

func (m Manager) ObjectDetail(objectName string) (ObjectDetail, error) {
	resolved, object, ok := m.object(objectName)
	if !ok {
		return ObjectDetail{}, fmt.Errorf("unknown object %s", objectName)
	}
	category, capabilities := objectCategoryAndCapabilities(resolved, object.Definition)
	return ObjectDetail{
		Name:         firstNonEmpty(object.Definition.APIName, resolved),
		Label:        firstNonEmpty(object.Definition.Label, object.Definition.APIName, resolved),
		PluralLabel:  object.Definition.PluralLabel,
		KeyPrefix:    object.Definition.KeyPrefix,
		Category:     category,
		Capabilities: capabilities,
		Fields:       fieldEditors(object.Definition),
	}, nil
}

func (m Manager) ListRecords(objectName string, opts ListRecordsOptions) (RecordList, error) {
	resolved, object, ok := m.object(objectName)
	if !ok {
		return RecordList{}, fmt.Errorf("unknown object %s", objectName)
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}
	query := strings.ToLower(strings.TrimSpace(opts.Query))
	rows := make([]RecordRow, 0, len(object.Records))
	ids := sortedRecordIDs(object)
	for _, id := range ids {
		record := object.Records[id]
		record.ID = id
		record.Object = resolved
		if record.System.IsDeleted && !opts.IncludeDeleted || m.access != nil && !m.access.Visible(resolved, record) {
			continue
		}
		row := m.recordRow(resolved, object.Definition, record)
		if query != "" && !rowMatches(row, query) {
			continue
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		left := strings.ToLower(rows[i].Title)
		right := strings.ToLower(rows[j].Title)
		if left == right {
			return rows[i].ID < rows[j].ID
		}
		return left < right
	})
	total := len(rows)
	if offset > len(rows) {
		rows = nil
	} else {
		rows = rows[offset:]
	}
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return RecordList{Object: resolved, Total: total, Limit: limit, Offset: offset, Records: rows}, nil
}

func (m Manager) RecordDetail(objectName, id string) (RecordRow, error) {
	resolved, object, ok := m.object(objectName)
	if !ok {
		return RecordRow{}, fmt.Errorf("unknown object %s", objectName)
	}
	storedID, record, ok := storage.LookupRecordByID(object.Records, storage.ID(id))
	if !ok || m.access != nil && !m.access.Visible(resolved, record) {
		return RecordRow{}, fmt.Errorf("record %s not found", id)
	}
	record.ID = storedID
	record.Object = resolved
	row := m.recordRow(resolved, object.Definition, record)
	var err error
	row.Version, err = recordVersion(row)
	return row, err
}

func (m Manager) object(objectName string) (string, storage.ObjectState, bool) {
	if m.Org == nil {
		return "", storage.ObjectState{}, false
	}
	resolved, ok := storage.ResolveObjectName(*m.Org, objectName)
	if !ok {
		return "", storage.ObjectState{}, false
	}
	object, ok := m.Org.Objects[resolved]
	if ok && m.access != nil {
		if !m.access.Object(resolved, "isAccessible") {
			return "", storage.ObjectState{}, false
		}
		object.Definition = m.schema(resolved, object)
	}
	return resolved, object, ok
}

func (m Manager) liveRecordCount(name string, object storage.ObjectState) int {
	count := 0
	for _, record := range object.Records {
		if !record.System.IsDeleted && (m.access == nil || m.access.Visible(name, record)) {
			count++
		}
	}
	return count
}

func objectCategoryAndCapabilities(objectName string, definition storage.ObjectDefinition) (string, ObjectCapabilities) {
	apiName := firstNonEmpty(definition.APIName, objectName)
	if setupReason := setupObjectReason(apiName, definition); setupReason != "" {
		return "setup", ObjectCapabilities{
			Queryable: true,
			Reason:    setupReason,
		}
	}
	category := "standard"
	if isCustomDataObject(apiName, definition) {
		category = "custom"
	}
	return category, ObjectCapabilities{
		Queryable:   true,
		Createable:  true,
		Updateable:  true,
		Deletable:   true,
		Undeletable: true,
	}
}

func setupObjectReason(apiName string, definition storage.ObjectDefinition) string {
	if strings.HasSuffix(strings.ToLower(apiName), "__mdt") || strings.EqualFold(definition.Metadata["kind"], "customMetadata") {
		return fmt.Sprintf("%s is metadata-backed. Edit metadata source, then reload or reseed the project database.", apiName)
	}
	if metadataBackedSetupObjects[strings.ToLower(apiName)] {
		return fmt.Sprintf("%s is metadata-backed. Edit metadata source, then reload or reseed the project database.", apiName)
	}
	return ""
}

func isCustomDataObject(apiName string, definition storage.ObjectDefinition) bool {
	if strings.HasSuffix(strings.ToLower(apiName), "__c") {
		return true
	}
	if strings.EqualFold(definition.Metadata["kind"], "customSetting") || definition.Metadata["customSettingsType"] != "" {
		return true
	}
	return false
}

var metadataBackedSetupObjects = map[string]bool{
	"apexclass":                             true,
	"apexclassaccess":                       true,
	"apexpage":                              true,
	"apexpageaccess":                        true,
	"contentasset":                          true,
	"contentfolder":                         true,
	"currencytype":                          true,
	"custompermission":                      true,
	"datacategorygroup":                     true,
	"datedconversionrate":                   true,
	"emailtemplate":                         true,
	"fieldpermissions":                      true,
	"flowdefinitionview":                    true,
	"flowinterview":                         true,
	"flowversionview":                       true,
	"folder":                                true,
	"group":                                 true,
	"network":                               true,
	"objectpermissions":                     true,
	"opportunitystage":                      true,
	"organization":                          true,
	"permissionset":                         true,
	"permissionsetassignment":               true,
	"permissionsetapexclassaccess":          true,
	"permissionsetapexpageaccess":           true,
	"permissionsetapplicationvisibility":    true,
	"permissionsetcustommetadatatypeaccess": true,
	"permissionsetcustompermissions":        true,
	"permissionsetexternaldatasourceaccess": true,
	"permissionsetfieldpermissions":         true,
	"permissionsetgroup":                    true,
	"permissionsettabsetting":               true,
	"profile":                               true,
	"recordtype":                            true,
	"setupentityaccess":                     true,
	"staticresource":                        true,
	"userlicense":                           true,
	"userlogin":                             true,
	"userrole":                              true,
}

func fieldEditors(definition storage.ObjectDefinition) []FieldEditor {
	names := make([]string, 0, len(definition.Fields))
	for name := range definition.Fields {
		names = append(names, name)
	}
	sort.SliceStable(names, func(i, j int) bool {
		return fieldSortKey(names[i], definition.Fields[names[i]]) < fieldSortKey(names[j], definition.Fields[names[j]])
	})
	fields := make([]FieldEditor, 0, len(names))
	for _, name := range names {
		field := definition.Fields[name]
		editor := FieldEditor{
			Name:        firstNonEmpty(field.APIName, name),
			Label:       firstNonEmpty(field.Label, field.APIName, name),
			Type:        string(field.Type),
			DisplayType: field.DisplayType,
			Control:     fieldControl(name, field),
			Required:    fieldRequired(field),
			Nillable:    fieldNillable(field),
			ReferenceTo: append([]string(nil), field.ReferenceTo...),
		}
		editor.Createable = fieldCreateable(editor.Control, field)
		editor.Updateable = fieldUpdateable(editor.Control, field)
		for _, value := range field.PicklistValues {
			editor.PicklistValues = append(editor.PicklistValues, PicklistChoice{
				Value:   value.Value,
				Label:   firstNonEmpty(value.Label, value.Value),
				Active:  value.Active,
				Default: value.Default,
			})
		}
		if value, ok := storage.DefaultValueForRecordField(definition, storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{}}, field); ok {
			input := FieldInputFromStorageValue(field, value)
			editor.DefaultValue = &input
		}
		fields = append(fields, editor)
	}
	return fields
}

func fieldSortKey(name string, field storage.Field) string {
	apiName := firstNonEmpty(field.APIName, name)
	lower := strings.ToLower(apiName)
	switch {
	case strings.EqualFold(apiName, "Id"):
		return "00|" + lower
	case strings.EqualFold(apiName, "Name"):
		return "01|" + lower
	case fieldRequired(field):
		return "02|" + lower
	default:
		return "03|" + lower
	}
}

func fieldControl(name string, field storage.Field) string {
	if strings.EqualFold(firstNonEmpty(field.APIName, name), "Id") || field.AutoNumber || field.Type == storage.FieldCalculated || field.Type == storage.FieldSummary {
		return "readonly"
	}
	if field.Createable != nil && !*field.Createable && field.Updateable != nil && !*field.Updateable {
		return "readonly"
	}
	switch field.Type {
	case storage.FieldPicklist:
		return "picklist"
	case storage.FieldMultiPicklist:
		return "multipicklist"
	case storage.FieldReference:
		return "lookup"
	case storage.FieldBoolean:
		return "checkbox"
	case storage.FieldDate:
		return "date"
	case storage.FieldDateTime:
		return "datetime"
	case storage.FieldInteger, storage.FieldDecimal:
		return "number"
	case storage.FieldBlob:
		return "textarea"
	case storage.FieldString:
		if field.LongTextArea || strings.EqualFold(field.DisplayType, "TEXTAREA") {
			return "textarea"
		}
	}
	return "text"
}

func fieldRequired(field storage.Field) bool {
	if field.Required {
		return true
	}
	return field.Nillable != nil && !*field.Nillable && !storage.FieldFlagValue(field.DefaultedOnCreate, false)
}

func fieldNillable(field storage.Field) bool {
	return storage.FieldFlagValue(field.Nillable, true)
}

func fieldCreateable(control string, field storage.Field) bool {
	if control == "readonly" {
		return false
	}
	return storage.FieldFlagValue(field.Createable, true)
}

func fieldUpdateable(control string, field storage.Field) bool {
	if control == "readonly" {
		return false
	}
	return storage.FieldFlagValue(field.Updateable, true)
}

func sortedRecordIDs(object storage.ObjectState) []storage.ID {
	ids := make([]string, 0, len(object.Records))
	for id := range object.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	out := make([]storage.ID, 0, len(ids))
	for _, id := range ids {
		out = append(out, storage.ID(id))
	}
	return out
}

func (m Manager) recordRow(objectName string, definition storage.ObjectDefinition, record storage.Record) RecordRow {
	row := RecordRow{
		ID:      string(record.ID),
		Object:  objectName,
		Title:   m.recordTitle(objectName, record),
		Deleted: record.System.IsDeleted,
		Fields:  make(map[string]any, len(definition.Fields)),
	}
	for name, field := range definition.Fields {
		apiName := firstNonEmpty(field.APIName, name)
		if record.HasExplicitNull(apiName) || record.HasExplicitNull(name) {
			row.Fields[apiName] = nil
			continue
		}
		if value, ok := record.GetField(apiName); ok {
			row.Fields[apiName] = StorageValueJSON(value)
			continue
		}
		if value, ok := record.GetField(name); ok {
			row.Fields[apiName] = StorageValueJSON(value)
		}
	}
	if row.Title == "" {
		row.Title = row.ID
	}
	return row
}

func (m Manager) recordTitle(objectName string, record storage.Record) string {
	for _, field := range []string{"Name", "DeveloperName", "Username", "Subject"} {
		if m.access != nil && !m.access.ReadField(objectName, field) {
			continue
		}
		value, ok := record.GetField(field)
		if !ok {
			continue
		}
		if text := strings.TrimSpace(storageValueString(value)); text != "" {
			return text
		}
	}
	return string(record.ID)
}

func rowMatches(row RecordRow, query string) bool {
	if strings.Contains(strings.ToLower(row.ID), query) || strings.Contains(strings.ToLower(row.Title), query) || strings.Contains(strings.ToLower(row.Object), query) {
		return true
	}
	for _, value := range row.Fields {
		if value == nil {
			continue
		}
		if strings.Contains(strings.ToLower(fmt.Sprint(value)), query) {
			return true
		}
	}
	return false
}

func objectSummaryMatches(summary ObjectSummary, query string) bool {
	for _, value := range []string{summary.Name, summary.Label, summary.PluralLabel} {
		lower := strings.ToLower(value)
		if strings.HasPrefix(lower, query) {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
