package dml

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func (e *Engine) rollbackInsertedRecord(objectName string, definition storage.ObjectDefinition, record storage.Record, sequences map[string]uint64) {
	if e == nil || e.Org == nil || record.ID == "" {
		return
	}
	object, ok := e.Org.Objects[objectName]
	if ok && object.Records != nil {
		object.DeleteRecord(record.ID)
		e.Org.Objects[objectName] = object
	}
	e.removeUniqueIndexRecord(objectName, definition, record)
	if sequences != nil {
		e.IDs.Sequences = copySequences(sequences)
		e.Org.IDSequences = copySequences(sequences)
	}
	e.RowsTakenBack(objectName, []storage.Record{record})
}

func applyCustomSettingInsertDefaults(org *storage.OrgState, definition storage.ObjectDefinition, record *storage.Record) {
	if org == nil || record == nil || !storage.IsCustomSettingDefinition(definition) {
		return
	}
	if !strings.EqualFold(definition.Metadata["customSettingsType"], "Hierarchy") {
		return
	}
	record.HierarchyNameUsesRecordID = false
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	orgID := strings.TrimSpace(org.OrgID)
	if orgID == "" {
		orgID = storage.DefaultOrgID
	}
	_, ownerSupplied := record.GetField("SetupOwnerId")
	_, ownerDeclared := definition.Fields["SetupOwnerId"]
	if _, fieldOK := definition.Fields["SetupOwnerId"]; fieldOK {
		if value, ok := record.Fields["SetupOwnerId"]; !ok || value.Kind == storage.ValueNull || (value.Kind == storage.ValueString && strings.TrimSpace(value.String) == "") {
			record.Fields["SetupOwnerId"] = storage.StringValue(storage.ID18(orgID))
		}
	}
	if value, ok := record.Fields["Name"]; !ok || value.Kind == storage.ValueNull || (value.Kind == storage.ValueString && strings.TrimSpace(value.String) == "") {
		name := orgID
		owner, hasOwner := record.GetField("SetupOwnerId")
		ownerID := owner.String
		if owner.Kind == storage.ValueID {
			ownerID = string(owner.ID)
		}
		// C02-09 and HNO02 establish the explicit organization-owner case.
		// Retain existing null/empty-owner defaults; they remain unobserved.
		if !ok && hasOwner && storage.IDsEqual(storage.ID(ownerID), storage.ID(orgID)) && strings.TrimSpace(definition.Label) != "" {
			name = definition.Label + " (Organization)"
		}
		record.Fields["Name"] = storage.StringValue(name)
		// HNO01 named 62/67/68 distinguishes omitted owner from explicit
		// organization owner. Keep its provenance until the ID is allocated.
		nameField, nameDeclared := definition.Fields["Name"]
		record.HierarchyNameUsesRecordID = !ok && !record.HasExplicitNull("Name") && !ownerSupplied && !record.HasExplicitNull("SetupOwnerId") &&
			ownerDeclared && nameDeclared && nameField.Type == storage.FieldString && !nameField.AutoNumber && strings.TrimSpace(definition.Label) != ""
		if record.HierarchyNameUsesRecordID && definition.Fields["SetupOwnerId"].Type == storage.FieldReference {
			record.Fields["SetupOwnerId"] = storage.IDValue(storage.ID(storage.ID18(orgID)))
		}
	}
}

func applyFieldDefaults(org *storage.OrgState, definition storage.ObjectDefinition, record *storage.Record, userID storage.ID, permissionFields map[string]storage.Value) {
	if record == nil {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	retainDefaults := definition.APIName == "Lead" || definition.APIName == "Task"
	held := storage.NewFieldFilter(*record)
	for name, field := range definition.Fields {
		if existing, ok := heldField(&held, *record, definition, name); ok {
			if shouldRefreshRecordTypeDerivedDefault(definition, *record, field, existing) {
				if value, ok := defaultValueForRecordFieldWithOptions(org, definition, *record, field, FormulaEvaluationOptions{UserID: userID, PermissionUserFields: permissionFields}); ok {
					record.Fields[name] = value
				}
			}
			continue
		}
		if strings.EqualFold(name, "RecordTypeId") {
			continue
		}
		if record.ExplicitNulls != nil && record.ExplicitNulls[name] {
			continue
		}
		if name == "RowCause" && insertsManualShare(definition.APIName) {
			record.Fields[name] = storage.StringValue("Manual")
			held.Add(name)
			continue
		}
		// A calculated field without a formula is computed by the platform
		// (for example RegulatoryCode.IsActive); its describe default is not an
		// insert-time write. industries_standard_objects/org.tsv.
		if field.Type == storage.FieldCalculated && strings.TrimSpace(field.Formula) == "" {
			continue
		}
		field = storage.FieldWithInsertDefault(org, definition.APIName, field)
		if definition.APIName == "Task" && name == "TaskSubtype" && field.DefaultValue == "" {
			field.DefaultValue = "Task"
		}
		if value, ok := defaultValueForRecordFieldWithOptions(org, definition, *record, field, FormulaEvaluationOptions{UserID: userID, PermissionUserFields: permissionFields, DefaultValueFormula: true}); ok {
			if definition.APIName == "Lead" {
				value = LeadInsertFieldDefault(org, definition, *record, field, value)
			}
			record.Fields[name] = value
			held.Add(name)
			if retainDefaults {
				record.MarkInsertDefault(name, value)
			}
		}
	}
}

func heldField(held *storage.FieldFilter, record storage.Record, definition storage.ObjectDefinition, name string) (storage.Value, bool) {
	if !held.MayHold(name) {
		return storage.Value{}, false
	}
	return formulaStoredField(record, definition, name)
}

func shouldRefreshRecordTypeDerivedDefault(definition storage.ObjectDefinition, record storage.Record, field storage.Field, existing storage.Value) bool {
	rawDefault := strings.TrimSpace(field.DefaultValue)
	if !strings.EqualFold(rawDefault, "$RecordType.Name") && !strings.EqualFold(rawDefault, "$RecordType.DeveloperName") {
		return false
	}
	currentDefault := formulaRecordTypeValue(definition, record, rawDefault, false)
	if currentDefault == "" {
		return false
	}
	existingText := strings.TrimSpace(workflowValueString(existing))
	if strings.EqualFold(existingText, rawDefault) {
		return true
	}
	if existingText == "" || strings.EqualFold(existingText, currentDefault) {
		return false
	}
	for _, recordType := range definition.RecordTypes {
		candidate := recordType.Name
		if strings.EqualFold(rawDefault, "$RecordType.DeveloperName") {
			candidate = recordType.DeveloperName
		} else if candidate == "" {
			candidate = recordType.DeveloperName
		}
		if candidate != "" && strings.EqualFold(existingText, candidate) {
			return true
		}
	}
	return false
}

func (e *Engine) applyDefaultRecordTypeID(objectName string, definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil || len(definition.RecordTypes) == 0 {
		return
	}
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	// A VM-supplied default is not an explicit RecordTypeId assignment.
	if value, ok := record.GetField("RecordTypeId"); ok {
		if record.DMLRecordTypeDefaulted() && forcePersonAccountRecordType(objectName, *record, definition.RecordTypes) {
			current := idFromStorageValue(value)
			isPerson := false
			for _, rt := range definition.RecordTypes {
				if rt.ID != "" && storage.IDsEqual(rt.ID, current) {
					isPerson = rt.PersonAccount
					break
				}
			}
			if !isPerson {
				if rt, found := personAccountRecordType(definition.RecordTypes); found && rt.ID != "" {
					record.Fields["RecordTypeId"] = storage.IDValue(rt.ID)
				}
			}
		}
		return
	}
	if record.HasExplicitNull("RecordTypeId") {
		return
	}
	if id := ApexProfileRecordTypeDefault(e.Org, definition, e.Options.ApexRecordTypeInsertProfile); id != "" {
		record.Fields["RecordTypeId"] = storage.IDValue(id)
		return
	}
	if e.Options.ApexRecordTypeInsertMode != "" && UsesImplicitMasterRecordType(e.apexRecordTypeDefinition(definition)) {
		return
	}
	recordType, ok := defaultRecordTypeForRecord(objectName, definition.RecordTypes, *record)
	if strings.EqualFold(objectName, "Account") {
		recordType, ok = AccountDefaultRecordType(e.Org, e.systemUserID(), definition, *record)
	}
	if !ok || recordType.ID == "" || isDescribeOnlyMasterRecordTypeID(recordType.ID) {
		return
	}
	record.Fields["RecordTypeId"] = storage.IDValue(recordType.ID)
}

func isDescribeOnlyMasterRecordTypeID(id storage.ID) bool {
	return storage.IDsEqual(id, storage.ID("012000000000000AAA"))
}

func defaultRecordType(recordTypes []storage.RecordTypeInfo) (storage.RecordTypeInfo, bool) {
	for _, recordType := range recordTypes {
		if recordType.Default && recordType.Active && recordType.Available {
			return recordType, true
		}
	}
	for _, recordType := range recordTypes {
		if recordType.Default && recordType.Active {
			return recordType, true
		}
	}
	for _, recordType := range recordTypes {
		if recordType.Default {
			return recordType, true
		}
	}
	var fallback storage.RecordTypeInfo
	for _, recordType := range recordTypes {
		if recordType.Active && recordType.Available {
			if fallback.ID != "" {
				return storage.RecordTypeInfo{}, false
			}
			fallback = recordType
		}
	}
	if fallback.ID != "" {
		return fallback, true
	}
	for _, recordType := range recordTypes {
		if recordType.Active {
			if fallback.ID != "" {
				return storage.RecordTypeInfo{}, false
			}
			fallback = recordType
		}
	}
	if fallback.ID != "" {
		return fallback, true
	}
	return storage.RecordTypeInfo{}, false
}

func defaultValueForRecordField(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, field storage.Field) (storage.Value, bool) {
	return defaultValueForRecordFieldWithOptions(org, definition, record, field, FormulaEvaluationOptions{})
}

func defaultValueForRecordFieldWithOptions(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, field storage.Field, options FormulaEvaluationOptions) (storage.Value, bool) {
	if definition.APIName == "ContentVersion" && field.APIName == "SharingPrivacy" {
		if value, ok := ContentVersionPrivacyDefault(org, record); ok {
			return value, true
		}
	}
	if !PersonAccountCustomFieldDefaultAllowed(org, definition, record, field) {
		return storage.Value{}, false
	}
	if value, ok := storage.FeatureInsertDefault(org, definition.APIName, field.APIName); ok && strings.TrimSpace(field.DefaultValue) == "" {
		return value, true
	}
	if options.DefaultValueFormula {
		if value, ok := EvaluateFieldDefaultGlobal(org, field, func() string { return string(options.UserID) }); ok {
			return value, true
		}
	}
	rawDefault := strings.TrimSpace(field.DefaultValue)
	options.LineFeedBR = true
	if strings.EqualFold(rawDefault, "$RecordType.Name") || strings.EqualFold(rawDefault, "$RecordType.DeveloperName") {
		if value, _, ok := workflowLiteralValue(field, formulaRecordTypeValue(definition, record, rawDefault, org != nil && org.FormulaScratchUngrantedRecordTypes())); ok {
			return value, true
		}
	}
	if org != nil && (strings.Contains(rawDefault, "$RecordType") || FormulaDefaultShouldEvaluate(field, rawDefault)) {
		if value, _, ok := EvaluateRecordFormulaValueInOrgWithOptions(rawDefault, field, org, definition, record, options); ok {
			return value, true
		}
	}
	if value, ok := storage.DefaultValueForRecordField(definition, record, field); ok {
		return value, true
	}
	if org == nil || rawDefault == "" {
		return storage.Value{}, false
	}
	value, _, ok := EvaluateRecordFormulaValueInOrgWithOptions(rawDefault, field, org, definition, record, options)
	return value, ok
}

func (e *Engine) applyAutoNumberName(object storage.ObjectState, sequence uint64, record *storage.Record) {
	if record == nil {
		return
	}
	for name, field := range object.Definition.Fields {
		orderItemNumber := object.Definition.APIName == "OrderItem" && name == "OrderItemNumber"
		if !field.AutoNumber && !orderItemNumber {
			continue
		}
		// Contract's platform default already handles its number format and
		// imported-number collisions in applyContractNumberDefault.
		if object.Definition.APIName == "Contract" && name == "ContractNumber" {
			continue
		}
		if value, ok := record.Fields[name]; ok && value.Kind == storage.ValueString && strings.TrimSpace(value.String) != "" {
			continue
		}
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		// R183 requires generated fields such as CaseNumber, not only Name.
		format := field.DisplayFormat
		if format == "" && object.Definition.APIName == "Order" && name == "OrderNumber" {
			format = "{00000000}"
		}
		var number string
		if orderItemNumber && strings.TrimSpace(format) == "" {
			number = e.nextOrderItemNumber(object, sequence)
		} else {
			number = formatAutoNumber(format, storage.StandardAutoNumberOffset(object.Definition.APIName)+sequence)
		}
		record.Fields[name] = storage.StringValue(number)
		// A caller's initial null must not hide the generated value on query.
		delete(record.ExplicitNulls, name)
	}
}

// Order product numbers may already be present in imported rows even when
// their IDs did not advance the local sequence. Include deleted rows so their
// numbers remain reserved while those rows are still in storage.
type orderItemNumberIndex struct {
	token storage.RecordsToken
	// Each occupied number points to a larger candidate. Compressing these
	// paths lets later allocations skip an imported run in one lookup.
	next map[uint64]uint64
}

func (index *orderItemNumberIndex) add(record storage.Record) {
	value, _ := record.GetField("OrderItemNumber")
	if value.Kind != storage.ValueString || len(value.String) < 10 || len(value.String) > 10 && value.String[0] == '0' {
		return
	}
	number, err := strconv.ParseUint(value.String, 10, 64)
	if err != nil {
		return
	}
	if _, exists := index.next[number]; !exists {
		index.next[number] = number + 1
	}
}

func (index *orderItemNumberIndex) firstFree(start uint64) uint64 {
	number := start
	for {
		next, occupied := index.next[number]
		if !occupied {
			break
		}
		number = next
	}
	for start != number {
		next := index.next[start]
		index.next[start] = number
		start = next
	}
	return number
}

func (e *Engine) nextOrderItemNumber(object storage.ObjectState, sequence uint64) string {
	token, tracked := object.RecordsToken()
	cacheable := tracked && e.RecordCreations != nil
	var index *orderItemNumberIndex
	if cacheable {
		index = e.RecordCreations.orderItemNumbers
	}
	if index == nil || index.token != token {
		index = &orderItemNumberIndex{token: token, next: make(map[uint64]uint64, len(object.Records))}
		for _, record := range object.Records {
			index.add(record)
		}
		if cacheable {
			e.RecordCreations.orderItemNumbers = index
		}
	}
	return fmt.Sprintf("%010d", index.firstFree(sequence+100000))
}

func (e *Engine) noteOrderItemNumberInsert(object storage.ObjectState, record storage.Record) {
	if e.RecordCreations == nil || e.RecordCreations.orderItemNumbers == nil {
		return
	}
	index := e.RecordCreations.orderItemNumbers
	after, _ := object.RecordsToken()
	// A replacement or intervening write makes the index stale, including
	// writes from a nested save or rollback.
	if !after.FollowsOne(index.token) {
		e.RecordCreations.orderItemNumbers = nil
		return
	}
	index.add(record)
	index.token = after
}

// ContractNumber has a platform-specific format and must avoid collisions with
// imported values. Keep this default separate from ordinary auto-number formats.
func (e *Engine) applyContractNumberDefault(objectName string, record *storage.Record) {
	if objectName != "Contract" || record == nil {
		return
	}
	if value, ok := record.Fields["ContractNumber"]; ok && value.Kind == storage.ValueString && strings.TrimSpace(value.String) != "" {
		return
	}
	used := make(map[string]struct{})
	for _, existing := range e.Org.Objects[objectName].Records {
		if value, ok := existing.Fields["ContractNumber"]; ok && value.Kind == storage.ValueString {
			used[value.String] = struct{}{}
		}
	}
	for sequence := e.IDs.Sequences[objectName] + 1; ; sequence++ {
		number := formatAutoNumber("{00000000}", sequence)
		if _, exists := used[number]; exists {
			continue
		}
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		record.Fields["ContractNumber"] = storage.StringValue(number)
		return
	}
}

func formatAutoNumber(format string, sequence uint64) string {
	format = strings.TrimSpace(format)
	if format == "" {
		return fmt.Sprintf("%d", sequence)
	}
	start := strings.Index(format, "{")
	end := strings.Index(format, "}")
	if start < 0 || end <= start {
		return format
	}
	token := format[start+1 : end]
	width := 0
	for _, r := range token {
		if r != '0' {
			width = 0
			break
		}
		width++
	}
	number := fmt.Sprintf("%d", sequence)
	if width > 0 {
		number = fmt.Sprintf("%0*d", width, sequence)
	}
	return format[:start] + number + format[end+1:]
}

func (e *Engine) insertPlatformRecord(record storage.Record) (storage.ID, error) {
	object, objectName, err := e.object(record.Object)
	if err != nil {
		return "", err
	}
	record, err = canonicalizeRecord(e.Org.Namespace, object.Definition, objectName, record)
	if err != nil {
		return "", err
	}
	applyFieldDefaults(e.Org, object.Definition, &record, e.systemUserID(), e.PermissionUserFields)
	if err := e.checkStoredValues(storedValues{writer: platformWriter, definition: object.Definition, record: &record}); err != nil {
		return "", err
	}
	if err := e.validateObjectID(object.Definition, record); err != nil {
		return "", err
	}
	if err := e.validateReferences(object.Definition, record); err != nil {
		return "", err
	}
	if record.ID == "" {
		e.recordJournalSequence(objectName)
		id, err := e.nextInsertID(objectName)
		if err != nil {
			return "", err
		}
		record.ID = id
	}
	if err := storage.ValidateID(record.ID); err != nil {
		return "", err
	}
	if _, exists := object.Records[record.ID]; exists {
		return "", dmlErrorf("DUPLICATE_VALUE", []string{"Id"}, "dml: duplicate id %s", record.ID)
	}
	if _, cloned := storage.EnsureMutableObjectRecords(e.Org, objectName); cloned {
		object = e.Org.Objects[objectName]
	}
	stamp := e.systemTimestamp()
	userID := e.systemUserID()
	if record.System.CreatedDate == "" {
		record.System.CreatedDate = stamp
	}
	if record.System.LastModifiedDate == "" {
		record.System.LastModifiedDate = stamp
	}
	if record.System.SystemModstamp == "" {
		record.System.SystemModstamp = stamp
	}
	if record.System.CreatedByID == "" {
		record.System.CreatedByID = userID
	}
	if record.System.LastModifiedByID == "" {
		record.System.LastModifiedByID = userID
	}
	if record.System.OwnerID == "" {
		record.System.OwnerID = userID
	}
	if object.Records == nil {
		object.SetRecords(make(map[storage.ID]storage.Record))
	}
	if e.IsolationJournal != nil {
		e.IsolationJournal.RecordInsert(objectName, record.ID)
	}
	object.PutRecord(record.ID, record.Clone())
	if objectName == "EmailMessageRelation" {
		object.IndexInsertedRecord(record)
		e.noteEmailRecipientWrite(object, record.ID, storage.Record{}, record)
	}
	e.Org.Objects[objectName] = object
	e.RecordCreations.Record(record.ID)
	return record.ID, nil
}

func deleteCaseInsensitiveField(fields map[string]storage.Value, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing != field && strings.EqualFold(existing, field) {
			delete(fields, existing)
		}
	}
}

func deleteCaseInsensitiveFieldAlias(definition storage.ObjectDefinition, namespace string, fields map[string]storage.Value, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing == field {
			continue
		}
		if dmlFieldAliasMatches(definition, namespace, existing, field) {
			delete(fields, existing)
		}
	}
}

func deleteCaseInsensitiveNullAlias(definition storage.ObjectDefinition, namespace string, fields map[string]bool, field string) {
	if fields == nil || field == "" {
		return
	}
	for existing := range fields {
		if existing == field {
			continue
		}
		if dmlFieldAliasMatches(definition, namespace, existing, field) {
			delete(fields, existing)
		}
	}
}

func dmlFieldAliasMatches(definition storage.ObjectDefinition, namespace, existing, field string) bool {
	if strings.EqualFold(existing, field) {
		return true
	}
	canonicalField, ok := storage.ResolveFieldName(definition, namespace, field)
	if !ok {
		return false
	}
	canonicalExisting, ok := storage.ResolveFieldName(definition, namespace, existing)
	return ok && strings.EqualFold(canonicalExisting, canonicalField)
}

// insertsManualShare reports a share whose row cause Salesforce fills in.
// NATIVE apextest/testdata/conformance/implicit_sharing/org.tsv ShMoreTest ConR, OppR istest 62.0
func insertsManualShare(object string) bool {
	switch object {
	case "AccountShare", "CaseShare", "ContactShare", "OpportunityShare":
		return true
	}
	return false
}
