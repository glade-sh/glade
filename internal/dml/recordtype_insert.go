package dml

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func hasActiveCustomRecordTypes(definition storage.ObjectDefinition) bool {
	if !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") || storage.IsCustomSettingDefinition(definition) {
		return false
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.Active && !isDescribeOnlyMasterRecordTypeID(recordType.ID) {
			return true
		}
	}
	return false
}

// ScratchUngrantedRecordTypesKey names, in an object definition's metadata,
// the record types project setup found ungranted in the captured Developer
// scratch shape (standard_recordtype_routes): no profile deployed and no
// assigned permission set grants them. The value lists developer names
// separated by spaces.
const ScratchUngrantedRecordTypesKey = "scratchUngrantedRecordTypes"

// ScratchUngrantedRecordType reports whether project setup marked the record
// type as ungranted in the captured scratch shape.
func ScratchUngrantedRecordType(definition storage.ObjectDefinition, recordType storage.RecordTypeInfo) bool {
	for _, name := range strings.Fields(definition.Metadata[ScratchUngrantedRecordTypesKey]) {
		if strings.EqualFold(name, recordType.DeveloperName) {
			return true
		}
	}
	return false
}

// WithoutScratchUngrantedRecordTypes returns the definition with its
// scratch-ungranted record types at their baseline availability. Callers
// outside the captured APIs use it, so only captured shapes see those record
// types as unavailable.
func WithoutScratchUngrantedRecordTypes(definition storage.ObjectDefinition) storage.ObjectDefinition {
	marked := definition.Metadata[ScratchUngrantedRecordTypesKey]
	if marked == "" {
		return definition
	}
	definition.RecordTypes = WithoutScratchUngrantedRecordTypeInfos(marked, definition.RecordTypes)
	return definition
}

// WithoutScratchUngrantedRecordTypeInfos clears Unavailable on the record
// types named in marked (a ScratchUngrantedRecordTypesKey value).
func WithoutScratchUngrantedRecordTypeInfos(marked string, recordTypes []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	names := strings.Fields(marked)
	if len(names) == 0 {
		return recordTypes
	}
	copied := false
	for i, recordType := range recordTypes {
		if !recordType.Unavailable || !slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, recordType.DeveloperName) }) {
			continue
		}
		if !copied {
			recordTypes = slices.Clone(recordTypes)
			copied = true
		}
		recordTypes[i].Unavailable = false
	}
	return recordTypes
}

// apexRecordTypeDefinition is the definition an Apex insert or update checks
// record types against: scratch-ungranted record types are unavailable only
// at the captured APIs.
func (e *Engine) apexRecordTypeDefinition(definition storage.ObjectDefinition) storage.ObjectDefinition {
	if e.Options.ApexScratchUngrantedRecordTypes {
		return definition
	}
	return WithoutScratchUngrantedRecordTypes(definition)
}

// apexRecordTypeCheckDefinition is the definition an Apex insert or update
// checks an explicit RecordTypeId against: scratch-ungranted record types are
// unavailable only when the whole chain is at the captured APIs
// (ApexScratchUngrantedRecordTypeChecks).
func (e *Engine) apexRecordTypeCheckDefinition(definition storage.ObjectDefinition) storage.ObjectDefinition {
	if e.Options.ApexScratchUngrantedRecordTypeChecks {
		return definition
	}
	return WithoutScratchUngrantedRecordTypes(definition)
}

// UsesImplicitMasterRecordType reports when omitting RecordTypeId keeps the
// Master mapping instead of selecting a declared record type.
func UsesImplicitMasterRecordType(definition storage.ObjectDefinition) bool {
	if strings.EqualFold(definition.APIName, "BusinessLicenseApplication") {
		// standard_recordtype_routes/org.tsv: when every record type is
		// scratch-ungranted and still unavailable, an omitted RecordTypeId
		// keeps Master and gets no record-type picklist default. A record type
		// hidden any other way (a profile, another edition) keeps the baseline.
		for _, recordType := range definition.RecordTypes {
			if recordType.Default || !recordType.Unavailable || !ScratchUngrantedRecordType(definition, recordType) {
				return false
			}
		}
		return len(definition.RecordTypes) != 0
	}
	if strings.EqualFold(definition.APIName, "Account") {
		// An ungranted business record type cannot supply the omitted default.
		for _, recordType := range definition.RecordTypes {
			if recordType.PersonAccount || recordType.Default || !recordType.Unavailable {
				return false
			}
		}
		return len(definition.RecordTypes) != 0
	}
	if !hasActiveCustomRecordTypes(definition) {
		return false
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.Default {
			return false
		}
	}
	return true
}

// hasActiveRealRecordTypes: the object has an active record type besides
// Master, on custom and standard objects alike (record_type_visibility rows
// for Account and Opportunity). Custom settings have none, and an Account with
// person-account record types keeps its person-account contracts.
func hasActiveRealRecordTypes(definition storage.ObjectDefinition) bool {
	if storage.IsCustomSettingDefinition(definition) {
		return false
	}
	real := false
	for _, recordType := range definition.RecordTypes {
		if recordType.PersonAccount {
			return false
		}
		if recordType.Active && !isDescribeOnlyMasterRecordTypeID(recordType.ID) && !strings.EqualFold(recordType.DeveloperName, "Master") {
			real = true
		}
	}
	return real
}

func hasExplicitNullRecordTypeInput(record storage.Record) bool {
	value, present := record.GetField("RecordTypeId")
	return record.HasExplicitNull("RecordTypeId") || (present && value.Kind == storage.ValueNull)
}

func (e *Engine) validateApexRecordTypeInsert(definition storage.ObjectDefinition, record storage.Record, explicitPersonType bool) error {
	definition = e.apexRecordTypeCheckDefinition(definition)
	mode := e.Options.ApexRecordTypeInsertMode
	// person_account_profile_routes/org.tsv captures statement insert/upsert
	// and scalar/list Database.insert, including options and explicit modes.
	if e.Options.ApexRejectNullPersonRecordType && strings.EqualFold(definition.APIName, "Account") && isPersonAccountRecord(record) && hasExplicitNullRecordTypeInput(record) {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"RecordTypeId"}, "Record Type ID: this ID value isn't valid for the user: ")
	}
	// A user-mode insert checks a supplied person record type against the
	// running user's grants only where the caller enables it: the unassigned
	// lookup_filter_relationship_paths insert fails at 68.0 and passes at
	// 50.0-67.0, and person_record_type_identity inserts succeed at 62.0 and
	// 67.0. Omitted and null IDs keep the account-family default rules.
	if mode != "SYSTEM_MODE" && mode != "USER_MODE" {
		return nil
	}
	checkPersonGrant := mode == "USER_MODE" && explicitPersonType && e.Options.ApexCheckPersonRecordTypeGrant
	if !checkPersonGrant && !hasActiveRealRecordTypes(definition) {
		return nil
	}
	value, present := record.GetField("RecordTypeId")
	explicitNull := hasExplicitNullRecordTypeInput(record)
	if !present && !explicitNull {
		return nil
	}
	id := idFromStorageValue(value)
	// Owned 61/62/67 rows and 61/67 mode twins (record_type_id_null_insert,
	// record_type_visibility for Account and Opportunity): without a default,
	// explicit null is accepted only in USER_MODE. A default rejects it in
	// every mode (validateNullRecordTypeWithDefault). The describe-only Master
	// token is never an insertable record-type reference, and USER_MODE
	// rejects a record type the running user's profile does not see.
	if explicitNull {
		if mode == "SYSTEM_MODE" && !hasRealDefaultRecordType(definition) {
			return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"RecordTypeId"}, "Record Type ID: this ID value isn't valid for the user: ")
		}
		return nil
	}
	if mode == "USER_MODE" && e.RecordTypesForCurrentUser != nil {
		definition.RecordTypes = e.RecordTypesForCurrentUser(definition.APIName, definition.RecordTypes)
	}
	if isDescribeOnlyMasterRecordTypeID(id) || (mode == "USER_MODE" && recordTypeUnavailable(definition, id)) {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"RecordTypeId"}, "Record Type ID: this ID value isn't valid for the user: %s", storage.ID18(id.String()))
	}
	return nil
}

// validateApexRecordTypeUpdate: a USER_MODE update to a record type the
// running user's profile does not see fails (record_type_visibility update
// rows); SYSTEM_MODE keeps it.
func (e *Engine) validateApexRecordTypeUpdate(definition storage.ObjectDefinition, record, existing storage.Record) error {
	definition = e.apexRecordTypeCheckDefinition(definition)
	if e.Options.ApexRecordTypeUpdateMode != "USER_MODE" || !hasActiveRealRecordTypes(definition) {
		return nil
	}
	value, present := record.GetField("RecordTypeId")
	if !present || value.Kind == storage.ValueNull {
		return nil
	}
	id := idFromStorageValue(value)
	if previous, ok := existing.GetField("RecordTypeId"); ok && storage.IDsEqual(idFromStorageValue(previous), id) {
		return nil
	}
	if recordTypeUnavailable(definition, id) {
		return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil, "invalid record type")
	}
	return nil
}

// ApexProfileRecordTypeDefault selects the running profile's visible default
// on a custom object when the shared default is absent or explicitly hidden.
func ApexProfileRecordTypeDefault(org *storage.OrgState, definition storage.ObjectDefinition, profile string) storage.ID {
	if profile == "" || org == nil || !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") {
		return ""
	}
	assignments := org.Metadata.RecordTypeDescribeProfiles[strings.ToLower(definition.APIName)].Profiles[profile]
	if len(assignments) == 0 {
		return ""
	}
	var profileDefault storage.ID
	for _, rt := range definition.RecordTypes {
		if !rt.Active || rt.ID == "" || isDescribeOnlyMasterRecordTypeID(rt.ID) {
			continue
		}
		mapping, assigned := assignments[strings.ToLower(rt.DeveloperName)]
		if rt.Default && (!assigned || mapping.Available) {
			return ""
		}
		if mapping.Available && mapping.Default && profileDefault == "" {
			profileDefault = rt.ID
		}
	}
	return profileDefault
}

func recordTypeUnavailable(definition storage.ObjectDefinition, id storage.ID) bool {
	for _, recordType := range definition.RecordTypes {
		if id != "" && recordType.ID == id {
			return recordType.Unavailable
		}
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.ID != "" && storage.IDsEqual(recordType.ID, id) {
			return recordType.Unavailable
		}
	}
	return false
}

func hasRealDefaultRecordType(definition storage.ObjectDefinition) bool {
	for _, recordType := range definition.RecordTypes {
		if recordType.Default && recordType.Active && !isDescribeOnlyMasterRecordTypeID(recordType.ID) {
			return true
		}
	}
	return false
}

// applyUpdateNullRecordTypeDefault turns an update to a null RecordTypeId into
// the profile default record type (record_type_id_null_insert_default;
// record_type_visibility profile rows for Account).
func applyUpdateNullRecordTypeDefault(definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil || !hasActiveRealRecordTypes(definition) || !hasExplicitNullRecordTypeInput(*record) {
		return
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.Default && recordType.Active && !isDescribeOnlyMasterRecordTypeID(recordType.ID) {
			if record.Fields == nil {
				record.Fields = make(map[string]storage.Value)
			}
			record.Fields["RecordTypeId"] = storage.IDValue(recordType.ID)
			deleteExplicitNull(record.ExplicitNulls, "RecordTypeId")
			return
		}
	}
}

// validateNullRecordTypeWithDefault: with a profile default record type, an
// explicit null RecordTypeId is rejected at every API and access mode
// (record_type_id_null_insert_default; record_type_visibility profile rows
// for Account). It runs after the required-field
// checks; the native order between the two is not captured.
func validateNullRecordTypeWithDefault(definition storage.ObjectDefinition, record storage.Record) error {
	if hasActiveRealRecordTypes(definition) && hasExplicitNullRecordTypeInput(record) && hasRealDefaultRecordType(definition) {
		return dmlErrorf("INVALID_CROSS_REFERENCE_KEY", []string{"RecordTypeId"}, "Record Type ID: this ID value isn't valid for the user: ")
	}
	return nil
}

// RecordTypeFieldAbsent: an object has RecordTypeId, and the RecordType
// relationship, only once it has a record type besides Master
// (record_type_field_presence, record_type_shape and record_type_visibility
// rows): get and put raise SObjectException and SOQL raises QueryException.
// Unspecified shapes keep the field, and so do an object whose scratch
// definition sets a defaultRecordType and a definition that declares it.
func RecordTypeFieldAbsent(org *storage.OrgState, definition storage.ObjectDefinition) bool {
	if org == nil || org.HasFeature(project.UnspecifiedStandardFieldShape) ||
		org.HasFeature(project.ObjectDefaultRecordTypeFeatureFor(definition.APIName)) {
		return false
	}
	if _, declared := storage.ResolveFieldName(definition, org.Namespace, "RecordTypeId"); declared {
		return false
	}
	for _, recordType := range definition.RecordTypes {
		if !strings.EqualFold(recordType.DeveloperName, "Master") {
			return false
		}
	}
	return true
}
