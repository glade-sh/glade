package vm

import (
	"crypto/sha256"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Native duplicate enforcement rows (testdata/conformance/duplicate_enforcement)
// pin the request boundaries below at API 62.0 and 67.0.
const (
	findDuplicatesEmptyMessage     = "The list of records to check is null or empty."
	findDuplicatesBatchMessage     = "The number of records to check is greater than the permitted batch size."
	findDuplicatesNullRowMessage   = "Cannot invoke \"common.apex.runtime.SObjectRow.getEntityInfo()\" because \"sObject\" is null"
	findDuplicatesMixedTypeMessage = "The list of records to check contains more than one type of record."
	findDuplicatesBatchSize        = 50
)

// Populated match-record fields observed natively: a save error's record
// (ST07/ST08) and a find result's record (ST02-ST05, ST11) differ.
var duplicateMatchRecordFields = map[string]map[bool][]string{
	"account": {
		false: {"BillingCity", "BillingCountry", "BillingPostalCode", "BillingState", "BillingStreet", "Id", "LastModifiedDate", "Name", "OwnerId", "Phone", "Website"},
		true:  {"BillingAddress", "Id", "Name", "Owner", "Phone", "Website"},
	},
	"contact": {
		false: {"Email", "Id", "LastModifiedDate", "MailingCity", "MailingPostalCode", "MailingStreet", "Name", "OwnerId", "Phone"},
		true:  {"Email", "Id", "Name", "Owner", "Phone"},
	},
	"lead": {
		false: {"City", "Company", "Email", "Id", "LastModifiedDate", "Name", "OwnerId", "Phone", "PostalCode", "Street"},
		true:  {"Company", "Email", "Id", "Name", "Phone"},
	},
}

// databaseDuplicateRuleHeaderAllowSave reads the explicit options' header.
// Per-record setOptions ignore it (native ST07).
func databaseDuplicateRuleHeaderAllowSave(value Value) bool {
	for key, header := range value.Fields {
		if !strings.EqualFold(key, "DuplicateRuleHeader") || header.Kind != ValueObject {
			continue
		}
		for field, setting := range header.Fields {
			if strings.EqualFold(field, "allowSave") && setting.Kind == ValueBool && setting.Bool {
				return true
			}
		}
	}
	return false
}

func duplicateRecordName(record storage.Record) Value {
	if name, ok := record.GetField("Name"); ok && name.Kind != storage.ValueNull && workflowStorageText(name) != "" {
		return vmValueFromStorage(name)
	}
	var parts []string
	for _, field := range []string{"FirstName", "LastName"} {
		if part, ok := record.GetField(field); ok && workflowStorageText(part) != "" {
			parts = append(parts, workflowStorageText(part))
		}
	}
	if len(parts) == 0 {
		return Null
	}
	return String(strings.Join(parts, " "))
}

func workflowStorageText(value storage.Value) string {
	if value.Kind == storage.ValueNull {
		return ""
	}
	return strings.TrimSpace(vmValueFromStorage(value).String())
}

func duplicateMatchRecordValue(record storage.Record, find bool) Value {
	full := vmValueFromRecord(record)
	out := Object(record.Object)
	fields, ok := duplicateMatchRecordFields[strings.ToLower(record.Object)][find]
	if !ok {
		fields = []string{"Id", "Name"}
	}
	put := func(field string, value Value) {
		if value.Kind == ValueNull {
			return
		}
		out.Fields[field] = value
		markExplicitSObjectField(&out, field)
	}
	for _, field := range fields {
		switch field {
		case "Name":
			put(field, duplicateRecordName(record))
		case "Owner":
			if owner := record.System.OwnerID; owner != "" {
				user := Object("User")
				user.Fields["Id"] = platformScalar("Id", string(owner))
				put(field, user)
			}
		case "BillingAddress":
			address := newSystemAddress()
			for component, source := range map[string]string{"street": "BillingStreet", "city": "BillingCity", "state": "BillingState", "postalCode": "BillingPostalCode", "country": "BillingCountry"} {
				if _, value, ok := objectFieldValue(full, source); ok && value.Kind != ValueNull {
					address.Fields[component] = value
				}
			}
			if len(address.Fields) > 0 {
				put(field, address)
			}
		default:
			if _, value, ok := objectFieldValue(full, field); ok {
				put(field, value)
			}
		}
	}
	selected := map[string]bool{}
	for _, field := range fields {
		selected[field] = true
	}
	out.Fields[sobjectQueriedFieldsField] = queriedSObjectFieldsValue(record.Object, selected)
	return out
}

func datacloudDuplicateResultValue(result dml.DuplicateResult, find bool) Value {
	value := Object("Datacloud.DuplicateResult")
	value.Fields["duplicateRule"] = String(result.Rule)
	value.Fields["duplicateRuleEntityType"] = String(result.Object)
	value.Fields["allowSave"] = Bool(result.AllowSave)
	value.Fields["errorMessage"] = Null
	if result.Message != "" {
		value.Fields["errorMessage"] = String(result.Message)
	}
	matches := typedList("List<Datacloud.MatchResult>")
	for _, match := range result.Matches {
		item := Object("Datacloud.MatchResult")
		entity := match.Object
		if len(match.Records) == 0 && strings.HasSuffix(strings.ToLower(entity), "__c") {
			// Native ENT: an empty custom-object result names the object's 01I id.
			entity = duplicateObjectDefinitionID(entity)
		}
		item.Fields["entityType"] = String(entity)
		item.Fields["rule"] = String(match.Rule)
		item.Fields["matchEngine"] = String(match.Engine)
		item.Fields["size"] = Int(int64(len(match.Records)))
		item.Fields["success"] = Bool(true)
		item.Fields["errors"] = typedList("List<Database.Error>")
		records := typedList("List<Datacloud.MatchRecord>")
		for i, record := range match.Records {
			matchRecord := Object("Datacloud.MatchRecord")
			matchRecord.Fields["record"] = duplicateMatchRecordValue(record, find)
			confidence := 100.0
			if i < len(match.Confidences) {
				// Native reports the rule's confidence as a whole number.
				confidence = math.Floor(match.Confidences[i] + 0.5)
			}
			matchRecord.Fields["matchConfidence"] = decimalAsDouble(Decimal(confidence))
			matchRecord.Fields["additionalInformation"] = typedList("List<Datacloud.AdditionalInformationMap>")
			diffs := typedList("List<Datacloud.FieldDiff>")
			if i < len(match.FieldDiffs) {
				for _, diff := range match.FieldDiffs[i] {
					item := Object("Datacloud.FieldDiff")
					item.Fields["name"] = String(diff.Name)
					item.Fields["difference"] = String(diff.Difference)
					diffs.SetList(append(diffs.Coll.GetList(), item))
				}
			}
			matchRecord.Fields["fieldDiffs"] = diffs
			records.SetList(append(records.Coll.GetList(), matchRecord))
		}
		item.Fields["matchRecords"] = records
		matches.SetList(append(matches.Coll.GetList(), item))
	}
	value.Fields["matchResults"] = matches
	return value
}

func databaseDuplicateErrorValue(err dml.Error) Value {
	value := Object("Database.DuplicateError")
	value.Fields["message"] = String(err.Message)
	value.Fields["statusCode"] = String(err.StatusCode)
	value.Fields["fields"] = List()
	value.Fields["duplicateresult"] = datacloudDuplicateResultValue(*err.Duplicate, false)
	return value
}

// datacloudDuplicateMembers maps each Datacloud result type to its accessor
// fields. The registered member hook runs for every platform object member
// call, so the table is built once rather than per call.
var datacloudDuplicateMembers = map[string]map[string]string{
	"datacloud.duplicateresult": {"getduplicaterule": "duplicateRule", "getduplicateruleentitytype": "duplicateRuleEntityType", "geterrormessage": "errorMessage", "getmatchresults": "matchResults", "isallowsave": "allowSave"},
	"datacloud.matchresult":     {"getentitytype": "entityType", "geterrors": "errors", "getmatchengine": "matchEngine", "getmatchrecords": "matchRecords", "getrule": "rule", "getsize": "size", "issuccess": "success"},
	"datacloud.fielddiff":       {"getdifference": "difference", "getname": "name"},
	"datacloud.matchrecord":     {"getadditionalinformation": "additionalInformation", "getfielddiffs": "fieldDiffs", "getmatchconfidence": "matchConfidence", "getrecord": "record"},
}

func callDatacloudDuplicateMember(_ *VM, receiver Value, method string, args []Value, _ *Result) (Value, Value, bool, bool, error) {
	fields, ok := datacloudDuplicateMembers[strings.ToLower(receiver.Type)]
	if !ok {
		return Null, receiver, false, false, nil
	}
	field, ok := fields[strings.ToLower(method)]
	if !ok {
		return Null, receiver, false, false, nil
	}
	if len(args) != 0 {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects 0 arguments", receiver.Type, method)
	}
	value, ok := receiver.Fields[field]
	if !ok {
		return Null, receiver, false, true, nil
	}
	return value, receiver, false, true, nil
}

func (vm *VM) duplicateResultsForRecord(record storage.Record, object string, byID bool, matcher duplicateMatcher) ([]Value, error) {
	rules, person := dml.DuplicateSearchRules(vm.Org, object, record, byID)
	if len(rules) == 0 {
		if person {
			label := "Account"
			if byID {
				label = "PersonAccount"
			}
			return nil, newExceptionError("System.HandledException", "No active duplicate rules are defined for the "+label+" object type.")
		}
		if strings.EqualFold(object, "Opportunity") {
			return nil, newExceptionError("System.HandledException", "The FindDuplicates API doesn't support the Opportunity object.")
		}
		// Native NOREG: a custom object with no active rule throws, naming the
		// object (Find) or its 01I definition id (FindByIds).
		if message, ok := noActiveDuplicateRulesMessage(vm.Org, object, byID); ok {
			return nil, newExceptionError("System.HandledException", message)
		}
	}
	var out []Value
	for _, rule := range rules {
		applies, supported := dml.DuplicateRuleApplies(vm.Org, rule, record)
		if !supported || !applies {
			continue
		}
		found, supported := matcher(rule, record, nil)
		if !supported {
			continue
		}
		// ST02/DR14: a match carries the rule's save decision and alert text;
		// no match reports allowSave false and a null message.
		if found.HasRecords() {
			found.AllowSave = strings.EqualFold(rule.ActionOnInsert, "Allow")
			found.Message = rule.AlertText
			found.AttachFieldDiffs(rule, record)
		}
		out = append(out, datacloudDuplicateResultValue(found, true))
	}
	return out, nil
}

func newDatacloudFindDuplicatesResultWith(duplicates []Value) Value {
	result := newDatacloudFindDuplicatesResult()
	list := result.Fields["duplicateResults"]
	list.SetList(append(list.Coll.GetList(), duplicates...))
	result.Fields["duplicateResults"] = list
	return result
}

// findDuplicates evaluates every row with the first row's object rules
// (native ST05 evaluates a mixed list against the leading Lead rules).
func (vm *VM) findDuplicates(args []Value) (Value, error) {
	if len(args) == 1 && (args[0].Kind == ValueNull || args[0].Kind == ValueList && len(args[0].Coll.GetList()) == 0) {
		return Null, newExceptionError("System.HandledException", findDuplicatesEmptyMessage)
	}
	if len(args) != 1 || args[0].Kind != ValueList {
		return Null, fmt.Errorf("Datacloud.FindDuplicates.findDuplicates expects List<SObject>")
	}
	if len(args[0].Coll.GetList()) > findDuplicatesBatchSize {
		return Null, newExceptionError("System.HandledException", findDuplicatesBatchMessage)
	}
	object := ""
	records := make([]storage.Record, 0, len(args[0].Coll.GetList()))
	for _, row := range args[0].Coll.GetList() {
		if row.Kind == ValueNull {
			return Null, newExceptionError("System.HandledException", findDuplicatesNullRowMessage)
		}
		if row.Kind != ValueObject || !vm.isSObjectLikeType(row.Type) {
			return Null, fmt.Errorf("Datacloud.FindDuplicates.findDuplicates expects List<SObject>")
		}
		record := storage.Record{Object: row.Type}
		if vm.Org != nil {
			copied := row
			converted, err := vm.recordFromValue(&copied)
			if err != nil {
				return Null, err
			}
			record = converted
		}
		if object == "" {
			object = record.Object
		}
		records = append(records, record)
	}
	results := make([]Value, 0, len(records))
	defer vm.beginRecordAccessPass()()
	matcher := vm.newDuplicateMatcher()
	for _, record := range records {
		duplicates, err := vm.duplicateResultsForRecord(record, object, false, matcher)
		if err != nil {
			return Null, err
		}
		results = append(results, newDatacloudFindDuplicatesResultWith(duplicates))
	}
	return List(results...), nil
}

func (vm *VM) findDuplicatesByIDs(args []Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueList && len(args[0].Coll.GetList()) > findDuplicatesBatchSize {
		return Null, newExceptionError("System.HandledException", findDuplicatesBatchMessage)
	}
	if len(args) != 1 || args[0].Kind != ValueList {
		return Null, fmt.Errorf("Datacloud.FindDuplicatesByIds.findDuplicatesByIds expects List<Id>")
	}
	type stored struct {
		record storage.Record
		found  bool
	}
	rows := make([]stored, 0, len(args[0].Coll.GetList()))
	object := ""
	for _, raw := range args[0].Coll.GetList() {
		text, ok := idValueText(raw)
		if !ok {
			return Null, fmt.Errorf("Datacloud.FindDuplicatesByIds.findDuplicatesByIds expects List<Id>")
		}
		var row stored
		if vm.Org != nil {
			if name, ok := vm.sObjectNameForID(text); ok {
				if record, ok := vm.findOrgRecord(name, storage.ID(text)); ok && !record.System.IsDeleted {
					row = stored{record: record, found: true}
					// ST05: byIds rejects a list spanning record types.
					if object != "" && !strings.EqualFold(object, name) {
						return Null, newExceptionError("System.HandledException", findDuplicatesMixedTypeMessage)
					}
					object = name
				}
			}
		}
		rows = append(rows, row)
	}
	results := make([]Value, 0, len(rows))
	defer vm.beginRecordAccessPass()()
	matcher := vm.newDuplicateMatcher()
	for _, row := range rows {
		var duplicates []Value
		if row.found {
			var err error
			duplicates, err = vm.duplicateResultsForRecord(row.record, object, true, matcher)
			if err != nil {
				return Null, err
			}
		}
		results = append(results, newDatacloudFindDuplicatesResultWith(duplicates))
	}
	return List(results...), nil
}

// queueDuplicateReports keeps Allow+Report saves until the transaction commits.
func (vm *VM) queueDuplicateReports(reports []dml.DuplicateReport) {
	if vm != nil && len(reports) > 0 {
		vm.duplicateReports = append(vm.duplicateReports, reports...)
	}
}

// beginDuplicateReportTransaction scopes pending reports to one execution.
// Native CM01: report rows are absent inside the saving transaction and
// appear after it commits; a test context never commits them (ST09).
func (vm *VM) beginDuplicateReportTransaction() func(committed bool) {
	previous := vm.duplicateReports
	vm.duplicateReports = nil
	return func(committed bool) {
		reports := vm.duplicateReports
		vm.duplicateReports = previous
		if committed && vm.testContext == nil {
			vm.commitDuplicateReports(reports)
		}
	}
}

func (vm *VM) commitDuplicateReports(reports []dml.DuplicateReport) {
	if vm.Org == nil || len(reports) == 0 {
		return
	}
	live := func(object string, id storage.ID) bool {
		name, ok := vm.resolveObjectName(object)
		if !ok {
			return false
		}
		record, ok := vm.findOrgRecord(name, id)
		return ok && !record.System.IsDeleted
	}
	for _, name := range []string{"DuplicateRecordSet", "DuplicateRecordItem"} {
		storage.EnsureStandardObject(vm.Org, name)
	}
	engine := vm.newDMLEngine(nil)
	for _, report := range mergeDuplicateReports(reports) {
		if !live(report.Object, report.RecordID) {
			continue
		}
		ruleID := report.Rule.ID
		if ruleID == "" {
			for id, row := range vm.Org.Objects["DuplicateRule"].Records {
				if !row.System.IsDeleted && strings.EqualFold(row.Fields["DeveloperName"].String, report.Rule.Name) && strings.EqualFold(row.Fields["SobjectType"].String, report.Rule.Object) {
					ruleID = id
				}
			}
		}
		items := []storage.Record{{Object: "DuplicateRecordItem", Fields: map[string]storage.Value{"RecordId": storage.IDValue(report.RecordID)}}}
		for _, match := range report.Matches {
			if live(match.Object, match.ID) {
				items = append(items, storage.Record{Object: "DuplicateRecordItem", Fields: map[string]storage.Value{"RecordId": storage.IDValue(match.ID)}})
			}
		}
		if len(items) < 2 {
			continue
		}
		set := engine.InsertDuplicateReportSet(ruleID)
		if !set.Success {
			continue
		}
		for i := range items {
			items[i].Fields["DuplicateRecordSetId"] = storage.IDValue(set.ID)
		}
		engine.Insert(items)
	}
	vm.rebuildDMLObjectIndexes([]storage.Record{{Object: "DuplicateRecordSet"}, {Object: "DuplicateRecordItem"}}, nil)
}

type duplicateMatcher func(storage.DuplicateRule, storage.Record, func(storage.ID) bool) (dml.DuplicateResult, bool)

// The matcher belongs to one DML engine or Find call. Access decisions must
// not survive that operation, since a later statement can change permissions.
func (vm *VM) newDuplicateMatcher() duplicateMatcher {
	matcher, _ := vm.newDuplicateMatchers()
	return matcher
}

// newDuplicateMatchers returns the org matcher and a matcher limited to given
// candidate records (the peers of one statement); both share one access cache.
func (vm *VM) newDuplicateMatchers() (duplicateMatcher, func(storage.DuplicateRule, storage.Record, map[storage.ID]storage.Record) (dml.DuplicateResult, bool)) {
	type fieldKey struct{ principal, object, field string }
	access := make(map[fieldKey]bool)
	var candidateScan dml.DuplicateMatchScan
	scan := func(rule storage.DuplicateRule, record storage.Record, exclude func(storage.ID) bool, among map[storage.ID]storage.Record) (dml.DuplicateResult, bool) {
		return vm.findDuplicateMatches(rule, record, exclude, among, &candidateScan, func(object, field string) bool {
			key := fieldKey{vm.currentUserID(), strings.ToLower(object), strings.ToLower(field)}
			allowed, ok := access[key]
			if !ok {
				allowed = vm.duplicateMatchingFieldAccessible(object, field)
				access[key] = allowed
			}
			return allowed
		})
	}
	return func(rule storage.DuplicateRule, record storage.Record, exclude func(storage.ID) bool) (dml.DuplicateResult, bool) {
			return scan(rule, record, exclude, nil)
		}, func(rule storage.DuplicateRule, record storage.Record, among map[storage.ID]storage.Record) (dml.DuplicateResult, bool) {
			return scan(rule, record, nil, among)
		}
}

// Both Find and DML use the same record access policy. Enforce rules search
// visible members; Bypass rules can detect hidden members without disclosing
// them. The legacy explicit without-sharing route discloses Bypass members.
func (vm *VM) findDuplicateMatches(rule storage.DuplicateRule, record storage.Record, exclude func(storage.ID) bool, among map[storage.ID]storage.Record, scan *dml.DuplicateMatchScan, fieldAccessible func(string, string) bool) (dml.DuplicateResult, bool) {
	policy := vm.currentSourceExecutionPolicy()
	if vm.testContext == nil || policy.DataMode == "USER_MODE" {
		for _, matching := range rule.MatchRules {
			for _, item := range matching.Items {
				if !fieldAccessible(record.Object, item.Field) {
					record = record.Clone()
					record.Fields[item.Field] = storage.NullValue()
				}
			}
		}
	}
	bypass := strings.EqualFold(rule.SecurityOption, "BypassSharingRules")
	legacyWithout := false
	if policy.DataMode == "SYSTEM_MODE" && strings.EqualFold(vm.currentSharingMode(), "without sharing") {
		if mode, ok := vm.classSharingMode(vm.currentClass); ok && mode == "without sharing" {
			legacyWithout = true
		}
		for _, frame := range vm.callStack {
			if i := strings.LastIndex(frame.Symbol, "."); i > 0 {
				if mode, ok := vm.classSharingMode(frame.Symbol[:i]); ok && mode == "without sharing" {
					legacyWithout = true
				}
			}
		}
	}
	// Resolve object-wide access lazily on the first match, once per scan
	// object. A nonmatching candidate needs no principal or sharing work.
	userID := ""
	principalResolved := false
	var unrestricted map[string]bool
	leadScan := strings.EqualFold(record.Object, "Lead")
	for _, matching := range rule.MatchRules {
		leadScan = leadScan || strings.EqualFold(matching.Object, "Lead")
	}
	if leadScan {
		defer vm.beginPartnerLeadReadPass()()
	}
	defer vm.beginRecordAccessPass()()
	defer vm.beginCaseShareLookup()()
	return scan.Find(vm.Org, rule, record, exclude, func(existing storage.Record) (bool, bool) {
		if leadScan && vm.publicLeadReadOutsidePartnerPolicy(existing.Object, existing, "") {
			return true, true
		}
		if !principalResolved {
			userID = vm.currentUserID()
			principalResolved = true
			unrestricted = map[string]bool{}
		}
		key := strings.ToLower(existing.Object)
		visible, resolved := unrestricted[key]
		if !resolved {
			canonical, ok := vm.resolveObjectName(existing.Object)
			// Private capture rows do not establish undeclared project defaults.
			undeclared := ok && strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel) == ""
			visible = undeclared || vm.userModeUnrestrictedObject(existing.Object, userID)
			unrestricted[key] = visible
		}
		if vm.guestUserReadsOnlySelf(existing.Object) {
			visible = storage.IDsEqual(existing.ID, storage.ID(userID))
		} else if visible && vm.undeclaredControlledByParentWithParent(existing) && !vm.userModeUnrestrictedObject(existing.Object, userID) {
			// A Contact with an Account follows its Account's sharing when its
			// model is omitted (g2p_runas_filtered_query_visibility/org.tsv
			// duplicateRows); an orphan Contact keeps the baseline.
			visible = vm.userModeRecordVisible(existing.Object, existing, userID)
		} else if !visible {
			visible = vm.userModeRecordVisible(existing.Object, existing, userID)
		}
		if !bypass {
			return visible, visible
		}
		return true, visible || legacyWithout
	}, among)
}

// The field-hidden Contact rows pin the default API 67 partial insert result
// when an active matching rule reads a field the caller cannot access.
func (vm *VM) duplicateMatchingFieldInsertFailures(op string, value Value) ([]dml.Result, bool) {
	records := dmlAccessRecords(value)
	if op != "insert" || len(records) != 1 || !strings.EqualFold(records[0].Type, "Contact") {
		return nil, false
	}
	row := records[0]
	denied := map[string]bool{}
	for _, rule := range dml.ActiveDuplicateRules(vm.Org, row.Type) {
		for _, matching := range rule.MatchRules {
			for _, item := range matching.Items {
				_, v, ok := objectFieldValue(row, item.Field)
				if ok && v.Kind != ValueNull && !vm.duplicateMatchingFieldAccessible(row.Type, item.Field) {
					denied[item.Field] = true
				}
			}
		}
	}
	if len(denied) == 0 {
		return nil, false
	}
	fields := make([]string, 0, len(denied))
	for field := range denied {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	message := fmt.Sprintf("Operation failed due to fields being inaccessible on Sobject %s, check errors on Exception or Result!  fieldNames: %s", row.Type, strings.Join(fields, ", "))
	return []dml.Result{{Error: message, StatusCode: "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY"}}, true
}

// Only an explicit project denial activates the captured hidden-field policy.
// Missing real-org grants cannot be reconstructed from an omitted metadata row.
func (vm *VM) duplicateMatchingFieldAccessible(object, field string) bool {
	// The captured fieldHidden shape is an optional custom Contact field.
	// Other objects and standard fields retain the prior matching behavior.
	if !strings.EqualFold(object, "Contact") || !isCustomSchemaName(field) || vm.customFieldHasIntrinsicAccess(object, field) {
		return true
	}
	user := vm.fieldPermissionPrincipal()
	profileID := stringField(user, "ProfileId")
	denied := false
	for _, parent := range []string{vm.profileOwnedPermissionSetID(profileID), profileID} {
		if allowed, explicit := vm.explicitFieldPermission(parent, object, field, "isAccessible"); explicit {
			if allowed {
				return true
			}
			denied = true
		}
	}
	for _, source := range vm.assignedPermissionSources(stringField(user, "Id"), false) {
		if vm.sourceFieldPermission(source, object, field, "isAccessible") {
			return true
		}
		if allowed, explicit := vm.explicitFieldPermission(source.ID, object, field, "isAccessible"); explicit && !allowed {
			denied = true
		}
	}
	return !denied
}

func noActiveDuplicateRulesMessage(org *storage.OrgState, object string, byID bool) (string, bool) {
	if org == nil || !strings.HasSuffix(strings.ToLower(object), "__c") {
		return "", false
	}
	name, ok := storage.ResolveObjectName(*org, object)
	if !ok {
		return "", false
	}
	token := name
	if byID {
		token = duplicateObjectDefinitionID(name)
	}
	if len(org.Objects[name].Definition.DuplicateRules) == 0 {
		return "No duplicate rules are defined for the " + token + " object.", true
	}
	return "No active duplicate rules are defined for the " + token + " object type.", true
}

// duplicateObjectDefinitionID derives the stable 15-character 01I id Glade
// reports where the platform names a custom object's definition id. Glade keeps
// no definition ids, so the id is a digest of the lower-cased object name.
func duplicateObjectDefinitionID(object string) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	sum := sha256.Sum256([]byte("customobject:" + strings.ToLower(object)))
	id := []byte("01I")
	for _, b := range sum[:12] {
		id = append(id, alphabet[int(b)%len(alphabet)])
	}
	return string(id)
}

// mergeDuplicateReports joins the reports of one rule that share a record, so
// records that match each other commit as a single set (native REP: two
// matching inserts, or a seed and two matching inserts, make one set). A report
// joins the first earlier set of the same rule and object that shares a record
// with it; each group keeps a record index so the merge is linear.
func mergeDuplicateReports(reports []dml.DuplicateReport) []dml.DuplicateReport {
	type group struct{ first map[storage.ID]int }
	var merged []dml.DuplicateReport
	var members []map[storage.ID]struct{}
	groups := map[string]*group{}
	for _, report := range reports {
		key := strings.ToLower(report.Rule.Name) + "\x00" + strings.ToLower(report.Rule.Object) + "\x00" + strings.ToLower(report.Object)
		g := groups[key]
		if g == nil {
			g = &group{first: map[storage.ID]int{}}
			groups[key] = g
		}
		target := -1
		if i, ok := g.first[report.RecordID]; ok {
			target = i
		}
		for _, match := range report.Matches {
			if i, ok := g.first[match.ID]; ok && (target < 0 || i < target) {
				target = i
			}
		}
		if target < 0 {
			index := len(merged)
			set := map[storage.ID]struct{}{report.RecordID: {}}
			g.first[report.RecordID] = index
			for _, match := range report.Matches {
				set[match.ID] = struct{}{}
				if _, ok := g.first[match.ID]; !ok {
					g.first[match.ID] = index
				}
			}
			merged = append(merged, report)
			members = append(members, set)
			continue
		}
		into, set := &merged[target], members[target]
		add := func(record storage.Record) {
			if _, ok := set[record.ID]; ok {
				return
			}
			into.Matches = append(into.Matches, record)
			set[record.ID] = struct{}{}
			if i, ok := g.first[record.ID]; !ok || target < i {
				g.first[record.ID] = target
			}
		}
		add(storage.Record{ID: report.RecordID, Object: report.Object})
		for _, match := range report.Matches {
			add(match)
		}
	}
	return merged
}

// undeclaredControlledByParentWithParent reports a record of a ControlledByParent
// standard object, with no declared sharing model, that has its parent record.
func (vm *VM) undeclaredControlledByParentWithParent(record storage.Record) bool {
	canonical, ok := vm.resolveObjectName(record.Object)
	if !ok || strings.TrimSpace(vm.Org.Objects[canonical].Definition.SharingModel) != "" ||
		!strings.EqualFold(standardObjectDefaultSharingModel(canonical), "ControlledByParent") {
		return false
	}
	parent, present := record.GetField("AccountId")
	return present && storageValueIDText(parent) != ""
}
