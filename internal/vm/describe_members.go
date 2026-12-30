package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// describeReceiver reports a describe result or a token the platform made. A
// member of one is answered by callDescribeMember, or by a member that all
// platform objects have.
func describeReceiver(receiver Value) bool {
	if receiver.Kind != ValueObject || receiver.classInstance || receiver.projectClass {
		return false
	}
	switch receiver.Type {
	case "Schema.SObjectType", "Schema.SObjectField", "Schema.DescribeFieldResult", "Schema.DescribeSObjectResult",
		"Schema.PicklistEntry", "Schema.RecordTypeInfo", "Schema.ChildRelationship":
		return true
	}
	return false
}

// callDescribeMember answers the members of describe results and of the tokens
// they come from. None of them changes its receiver for the caller.
func (vm *VM) callDescribeMember(receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	value, handled, err := vm.callDescribeMemberUnnoted(receiver, method, args, result)
	if handled && err == nil && value.Kind == ValueBool && !value.Bool && strings.HasPrefix(method, "is") {
		if typeName := strings.TrimPrefix(receiver.Type, "Schema."); typeName == "DescribeFieldResult" || typeName == "DescribeSObjectResult" {
			vm.noteDescribeRefusal(receiver, method)
		}
	}
	return value, handled, err
}

func (vm *VM) callDescribeMemberUnnoted(receiver Value, method string, args []Value, result *Result) (Value, bool, error) {
	switch receiver.Type {
	case "Schema.SObjectType":
		if method == "getDescribe" {
			value, _, _, handled, err := vm.callSObjectTypeDescribe(receiver, args, result, false)
			return value, handled, err
		}
	case "Schema.SObjectField":
		if method == "getDescribe" {
			value, _, _, handled, err := vm.callSObjectFieldDescribe(receiver, args, result, false)
			return value, handled, err
		}
		switch method {
		case "getSObjectField", "getName", "getLabel", "getType", "getSoapType", "getSObjectType", "getLength", "getByteLength", "getPrecision", "getScale", "getDigits", "getCalculatedFormula", "isHtmlFormatted", "isNillable", "isExternalId", "isUnique", "isEncrypted", "isCalculated", "isAutoNumber", "isCaseSensitive", "isNameField", "isCustom", "getReferenceTo", "getRelationshipName", "getPicklistValues", "getController", "getControllerValues", "isAccessible", "isCreateable", "isUpdateable", "isSortable":
			describe, _, _, handled, err := vm.callPlatformObjectMember(receiver, "getDescribe", nil, result)
			if err != nil || !handled {
				return describe, true, err
			}
			value, _, _, handled, err := vm.callPlatformObjectMember(describe, method, args, result)
			if err != nil || !handled {
				return value, true, err
			}
			return value, true, nil
		}
	case "Schema.DescribeFieldResult", "DescribeFieldResult":
		switch method {
		case "getName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getName expects 0 arguments")
			}
			return receiver.Fields["name"], true, nil
		case "getSObjectField":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getSObjectField expects 0 arguments")
			}
			objectName := ""
			if value, ok := receiver.Fields["sObjectName"]; ok && value.Kind == ValueString {
				objectName = value.Text
			}
			fieldName := ""
			if value, ok := receiver.Fields["name"]; ok && value.Kind == ValueString {
				fieldName = value.Text
			}
			if objectName == "" || fieldName == "" {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult token missing object or field")
			}
			if _, field, ok := vm.sObjectFieldDefinition(objectName, fieldName); ok {
				return vm.sObjectFieldTokenFromField(objectName, field), true, nil
			}
			return vm.sObjectFieldToken(objectName, fieldName), true, nil
		case "getSObjectType":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getSObjectType expects 0 arguments")
			}
			if value, ok := receiver.Fields["sObjectName"]; ok && value.Kind == ValueString {
				return sObjectTypeToken(value.Text), true, nil
			}
			return Null, true, fmt.Errorf("Schema.DescribeFieldResult token missing object")
		case "getLabel":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getLabel expects 0 arguments")
			}
			return receiver.Fields["label"], true, nil
		case "getInlineHelpText":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getInlineHelpText expects 0 arguments")
			}
			if value, ok := receiver.Fields["inlineHelpText"]; ok {
				return value, true, nil
			}
			return String(""), true, nil
		case "getLocalName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getLocalName expects 0 arguments")
			}
			if value, ok := receiver.Fields["localName"]; ok {
				return value, true, nil
			}
			if value, ok := receiver.Fields["name"]; ok && value.Kind == ValueString {
				return String(vm.localSchemaName(value.Text)), true, nil
			}
			return Null, true, nil
		case "getCompoundFieldName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getCompoundFieldName expects 0 arguments")
			}
			if value, ok := receiver.Fields["compoundFieldName"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "getType":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getType expects 0 arguments")
			}
			return receiver.Fields["type"], true, nil
		case "getSoapType":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			if name, ok := receiver.Fields["name"]; ok && name.Kind == ValueString {
				if systemField, systemOK := syntheticSObjectSystemField(name.Text); systemOK {
					return schemaSOAPTypeValue(soapTypeForStorageField(systemField)), true, nil
				}
			}
			return receiver.Fields["soapType"], true, nil
		case "isNillable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isNillable expects 0 arguments")
			}
			return receiver.Fields["nillable"], true, nil
		case "isExternalId":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isExternalId expects 0 arguments")
			}
			return receiver.Fields["externalId"], true, nil
		case "isUnique":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isUnique expects 0 arguments")
			}
			return receiver.Fields["unique"], true, nil
		case "isEncrypted":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isEncrypted expects 0 arguments")
			}
			return receiver.Fields["encrypted"], true, nil
		case "isCalculated":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isCalculated expects 0 arguments")
			}
			return receiver.Fields["calculated"], true, nil
		case "getCalculatedFormula":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getCalculatedFormula expects 0 arguments")
			}
			if value, ok := receiver.Fields["calculatedFormula"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "isAutoNumber":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isAutoNumber expects 0 arguments")
			}
			return receiver.Fields["autoNumber"], true, nil
		case "isNameField":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isNameField expects 0 arguments")
			}
			return receiver.Fields["nameField"], true, nil
		case "isCustom":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isCustom expects 0 arguments")
			}
			return receiver.Fields["custom"], true, nil
		case "getLength":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getLength expects 0 arguments")
			}
			return receiver.Fields["length"], true, nil
		case "getByteLength":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getByteLength expects 0 arguments")
			}
			return receiver.Fields["byteLength"], true, nil
		case "getPrecision":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getPrecision expects 0 arguments")
			}
			return receiver.Fields["precision"], true, nil
		case "getScale":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getScale expects 0 arguments")
			}
			return receiver.Fields["scale"], true, nil
		case "getDigits":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getDigits expects 0 arguments")
			}
			return receiver.Fields["digits"], true, nil
		case "isHtmlFormatted":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isHtmlFormatted expects 0 arguments")
			}
			return receiver.Fields["htmlFormatted"], true, nil
		case "getDataTranslationEnabled":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getDataTranslationEnabled expects 0 arguments")
			}
			if value, ok := receiver.Fields["dataTranslationEnabled"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "isSortable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isSortable expects 0 arguments")
			}
			if sortable, ok := receiver.Fields["sortable"]; ok {
				return sortable, true, nil
			}
			if fieldType, ok := receiver.Fields["type"]; ok {
				switch strings.ToUpper(typeValueText(fieldType)) {
				case "MULTIPICKLIST", "TEXTAREA", "ENCRYPTEDSTRING", "BASE64", "ADDRESS", "LOCATION":
					return Bool(false), true, nil
				}
			}
			return Bool(true), true, nil
		case "getDefaultValue":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getDefaultValue expects 0 arguments")
			}
			if value, ok := receiver.Fields["defaultValue"]; ok && value.Kind != ValueNull {
				return value, true, nil
			}
			return typedNull("Object"), true, nil
		case "getDefaultValueFormula":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getDefaultValueFormula expects 0 arguments")
			}
			if value, ok := receiver.Fields["defaultValueFormula"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "isDefaultedOnCreate":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.isDefaultedOnCreate expects 0 arguments")
			}
			if value, ok := receiver.Fields["defaultedOnCreate"]; ok {
				return value, true, nil
			}
			return Bool(false), true, nil
		case "getReferenceTo":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getReferenceTo expects 0 arguments")
			}
			return vm.describeCollection(receiver, "referenceTo"), true, nil
		case "getRelationshipName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getRelationshipName expects 0 arguments")
			}
			hasReferenceTarget := false
			if references, ok := receiver.Fields["referenceTo"]; ok && references.Kind == ValueList && len(references.Coll.GetList()) > 0 {
				hasReferenceTarget = true
			}
			fieldName, hasFieldName := receiver.Fields["name"]
			if !hasReferenceTarget && hasFieldName && fieldName.Kind == ValueString && isSObjectSystemUserReferenceField(fieldName.Text) {
				hasReferenceTarget = true
			}
			// Captured field details can name a relationship with no visible targets.
			if !hasReferenceTarget && !receiver.Fields[savedDeveloperFieldDetailField].Bool {
				return Null, true, nil
			}
			if relationshipName, ok := receiver.Fields["relationshipName"]; ok {
				// A describe payload that explicitly contains null is authoritative.
				// Do not derive a relationship from an Id suffix: Salesforce has
				// standard reference fields (for example Opportunity.ContactId)
				// whose relationship name is intentionally absent.
				if relationshipName.Kind != ValueNull {
					return relationshipName, true, nil
				}
				return Null, true, nil
			}
			if hasFieldName && fieldName.Kind == ValueString {
				if derived := lookupFieldRelationshipName(fieldName.Text); derived != "" {
					return String(derived), true, nil
				}
			}
			return Null, true, nil
		case "getReferenceTargetField":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getReferenceTargetField expects 0 arguments")
			}
			if value, ok := receiver.Fields["referenceTargetField"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "getRelationshipOrder":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getRelationshipOrder expects 0 arguments")
			}
			if value, ok := receiver.Fields["relationshipOrder"]; ok {
				return value, true, nil
			}
			return Int(0), true, nil
		case "getPicklistValues":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.getPicklistValues expects 0 arguments")
			}
			return vm.describeCollection(receiver, "picklistValues"), true, nil
		case "getController":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			if value, ok := receiver.Fields["controller"]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "getControllerValues":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			if value, ok := receiver.Fields["controllerValues"]; ok {
				return privateDescribeCollection(value), true, nil
			}
			return typedMap("Map<String,Integer>"), true, nil
		case "isAccessible", "isCreateable", "isUpdateable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			fieldFlagName := describeFieldPermissionFlagName(method)
			fieldAllowed := true
			if value, ok := receiver.Fields[fieldFlagName]; ok && value.Kind == ValueBool {
				fieldAllowed = value.Bool
			}
			objectName := ""
			if value, ok := receiver.Fields["sObjectName"]; ok && value.Kind == ValueString {
				objectName = value.Text
			}
			fieldName := ""
			if value, ok := receiver.Fields["name"]; ok && value.Kind == ValueString {
				fieldName = value.Text
			}
			if objectName == "" || fieldName == "" {
				return Bool(fieldAllowed), true, nil
			}
			// Like the object's flags, those of a custom object's field are the
			// ones of the user who took the describe (contextSplit).
			if vm.Org != nil {
				if resolved, ok := storage.ResolveObjectName(*vm.Org, objectName); ok && hasSuffixFold(resolved, "__c") && !storage.IsCustomSettingDefinition(vm.Org.Objects[resolved].Definition) {
					return Bool(fieldAllowed), true, nil
				}
			}
			return Bool(fieldAllowed && vm.currentUserDescribeFieldPermission(objectName, fieldName, method)), true, nil
		case "isAggregatable", "isFilterable", "isGroupable", "isPermissionable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			if value, ok := receiver.Fields[describeFieldBooleanFlagName(method)]; ok && value.Kind == ValueBool {
				return value, true, nil
			}
			return Bool(true), true, nil
		case "isAiPredictionField", "isCascadeDelete", "isCaseSensitive", "isDependentPicklist",
			"isDeprecatedAndHidden", "isDisplayLocationInDecimal", "isFormulaTreatNullNumberAsZero",
			"isHighScaleNumber", "isIdLookup", "isNamePointing", "isQueryByDistance",
			"isRestrictedDelete", "isRestrictedPicklist", "isSearchPrefilterable", "isWriteRequiresMasterRead":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeFieldResult.%s expects 0 arguments", method)
			}
			if value, ok := receiver.Fields[describeFieldBooleanFlagName(method)]; ok && value.Kind == ValueBool {
				return value, true, nil
			}
			return Bool(false), true, nil
		}
	case "Schema.PicklistEntry", "PicklistEntry":
		switch method {
		case "getValue":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.PicklistEntry.getValue expects 0 arguments")
			}
			return receiver.Fields["value"], true, nil
		case "getLabel":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.PicklistEntry.getLabel expects 0 arguments")
			}
			return receiver.Fields["label"], true, nil
		case "isDefaultValue":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.PicklistEntry.isDefaultValue expects 0 arguments")
			}
			return receiver.Fields["default"], true, nil
		case "isActive":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.PicklistEntry.isActive expects 0 arguments")
			}
			return receiver.Fields["active"], true, nil
		}
	case "Schema.DescribeSObjectResult", "DescribeSObjectResult":
		switch method {
		case "getName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getName expects 0 arguments")
			}
			return receiver.Fields["name"], true, nil
		case "getLocalName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getLocalName expects 0 arguments")
			}
			name := receiver.Fields["name"]
			if name.Kind != ValueString {
				return name, true, nil
			}
			return String(vm.localSchemaName(name.Text)), true, nil
		case "getLabel":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getLabel expects 0 arguments")
			}
			return receiver.Fields["label"], true, nil
		case "getLabelPlural":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getLabelPlural expects 0 arguments")
			}
			return receiver.Fields["labelPlural"], true, nil
		case "getKeyPrefix":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getKeyPrefix expects 0 arguments")
			}
			return receiver.Fields["keyPrefix"], true, nil
		case "getFields":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getFields expects 0 arguments")
			}
			return receiver.Fields["fields"], true, nil
		case "getFieldSets":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getFieldSets expects 0 arguments")
			}
			return receiver.Fields["fieldSets"], true, nil
		case "getRecordTypeInfos":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getRecordTypeInfos expects 0 arguments")
			}
			return vm.describeCollection(receiver, "recordTypeInfos"), true, nil
		case "getRecordTypeInfosByName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getRecordTypeInfosByName expects 0 arguments")
			}
			return vm.describeCollection(receiver, "recordTypeInfosByName"), true, nil
		case "getRecordTypeInfosByDeveloperName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getRecordTypeInfosByDeveloperName expects 0 arguments")
			}
			return vm.describeCollection(receiver, "recordTypeInfosByDeveloperName"), true, nil
		case "getRecordTypeInfosById":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getRecordTypeInfosById expects 0 arguments")
			}
			return vm.describeCollection(receiver, "recordTypeInfosById"), true, nil
		case "getChildRelationships":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getChildRelationships expects 0 arguments")
			}
			value, err := vm.describeChildRelationshipsForDescribe(&receiver)
			return value, true, err
		case "getSObjectType", "getSobjectType":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.%s expects 0 arguments", method)
			}
			name, ok := receiver.Fields["name"]
			if !ok || name.Kind != ValueString {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult token missing object")
			}
			token := receiver.Fields["sObjectType"]
			if marker := token.Fields[plainTestInventoryTokenField]; marker.Kind == ValueString && strings.EqualFold(marker.Text, name.Text) {
				return plainTestInventoryTypeToken(name.Text), true, nil
			}
			if marker := token.Fields[measuredGlobalInventoryField]; marker.Kind == ValueString && strings.EqualFold(marker.Text, name.Text) {
				return measuredInventoryTypeToken(name.Text), true, nil
			}
			return sObjectTypeToken(name.Text), true, nil
		case "getSObjectDescribeOption":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.getSObjectDescribeOption expects 0 arguments")
			}
			return receiver.Fields["sObjectDescribeOption"], true, nil
		case "getDataTranslationEnabled", "getHasSubtypes", "getIsInterface":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.%s expects 0 arguments", method)
			}
			field := methodDescribeBoolField(method)
			if value, ok := receiver.Fields[field]; ok {
				return value, true, nil
			}
			return Bool(false), true, nil
		case "getAssociateEntityType", "getAssociateParentEntity", "getDefaultImplementation", "getImplementedBy", "getImplementsInterfaces":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.%s expects 0 arguments", method)
			}
			field := methodDescribeStringField(method)
			if value, ok := receiver.Fields[field]; ok {
				return value, true, nil
			}
			return Null, true, nil
		case "isAccessible", "isCreateable", "isUpdateable", "isDeletable", "isQueryable", "isSearchable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.%s expects 0 arguments", method)
			}
			name, _ := receiver.Fields["name"]
			if name.Kind != ValueString {
				return Bool(true), true, nil
			}
			if receiver.Fields["sObjectType"].Fields[plainTestInventoryTokenField].Text == agentHealthAlertEvent {
				return Bool(false), true, nil
			}
			if method == "isAccessible" && hasSuffixFold(name.Text, "__mdt") {
				// Metadata DescribeSObjectResult values retain their acquisition
				// decision across saved Apex versions.
				if captured, ok := receiver.Fields["accessible"]; ok {
					return captured, true, nil
				}
			}
			if vm.Org != nil {
				// The flags are those of the user who took the describe, also
				// when another user reads them (contextSplit, contextSplitDynamic
				// object_permission_rows_taken/org.tsv:2-6 istest 50.0-68.0).
				if resolved, ok := storage.ResolveObjectName(*vm.Org, name.Text); ok && hasSuffixFold(resolved, "__c") && !storage.IsCustomSettingDefinition(vm.Org.Objects[resolved].Definition) {
					if captured, ok := receiver.Fields[methodDescribeBoolField(method)]; ok && captured.Kind == ValueBool {
						return captured, true, nil
					}
				}
			}
			if method == "isCreateable" || method == "isUpdateable" || method == "isDeletable" {
				if vm.Org != nil {
					if resolved, ok := storage.ResolveObjectName(*vm.Org, name.Text); ok && (storage.IsGeneratedHistoryObject(vm.Org.Objects[resolved].Definition) || method != "isDeletable" && storage.IsGeneratedFeedObject(vm.Org.Objects[resolved].Definition) || storage.IsCustomMetadataDefinition(vm.Org.Objects[resolved].Definition)) {
						return Bool(false), true, nil
					}
				}
				if method == "isCreateable" && vm.replayDescribeStandardEvent(name.Text) {
					// share_mdt_event_runas rows (API 62.0 and 67.0).
					return Bool(false), true, nil
				}
				return Bool(vm.describeObjectWritePermission(name.Text, method)), true, nil
			}
			if method == "isAccessible" && vm.pre54SettingDescribeAccessible(name.Text) {
				return Bool(true), true, nil
			}
			return Bool(vm.currentUserObjectPermission(name.Text, method)), true, nil
		case "isCustom":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.isCustom expects 0 arguments")
			}
			name, _ := receiver.Fields["name"]
			return Bool(name.Kind == ValueString && isCustomObjectLikeName(name.Text)), true, nil
		case "isCustomSetting":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.isCustomSetting expects 0 arguments")
			}
			return receiver.Fields["customSetting"], true, nil
		case "isDeprecatedAndHidden", "isFeedEnabled", "isMergeable", "isMruEnabled", "isUndeletable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.DescribeSObjectResult.%s expects 0 arguments", method)
			}
			if method == "isUndeletable" {
				user := vm.executionUser
				if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
					user = vm.testContext.CurrentUser
				}
				if name := receiver.Fields["name"]; name.Kind == ValueString && (vm.ordinaryCustomEvent(name.Text) ||
					dependentSalesObject(name.Text) && vm.projectPermissionsApply()) {
					return Bool(false), true, nil
				} else if name.Kind == ValueString &&
					(vm.profileHasCapturedAccountLicenseRestriction(stringField(user, "ProfileId"), name.Text) ||
						vm.undeletableFollowsDeletable(user)) {
					if !vm.currentUserObjectPermission(name.Text, "isDeletable") {
						return Bool(false), true, nil
					}
				}
			}
			field := methodDescribeBoolField(method)
			if value, ok := receiver.Fields[field]; ok && value.Kind == ValueBool {
				return value, true, nil
			}
			return Bool(false), true, nil
		}
	case "Schema.RecordTypeInfo", "RecordTypeInfo":
		switch method {
		case "getName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.getName expects 0 arguments")
			}
			return receiver.Fields["name"], true, nil
		case "getDeveloperName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.getDeveloperName expects 0 arguments")
			}
			return receiver.Fields["developerName"], true, nil
		case "getRecordTypeId":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.getRecordTypeId expects 0 arguments")
			}
			return receiver.Fields["recordTypeId"], true, nil
		case "isAvailable":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.isAvailable expects 0 arguments")
			}
			return receiver.Fields["available"], true, nil
		case "isDefaultRecordTypeMapping":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.isDefaultRecordTypeMapping expects 0 arguments")
			}
			return receiver.Fields["default"], true, nil
		case "isMaster":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.isMaster expects 0 arguments")
			}
			return receiver.Fields["master"], true, nil
		case "isActive":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.RecordTypeInfo.isActive expects 0 arguments")
			}
			return receiver.Fields["active"], true, nil
		}
	case "Schema.ChildRelationship", "ChildRelationship":
		switch method {
		case "getRelationshipName":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.getRelationshipName expects 0 arguments")
			}
			return receiver.Fields["relationshipName"], true, nil
		case "getField":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.getField expects 0 arguments")
			}
			return receiver.Fields["field"], true, nil
		case "getChildSObject":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.getChildSObject expects 0 arguments")
			}
			return receiver.Fields["childSObject"], true, nil
		case "isCascadeDelete":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.isCascadeDelete expects 0 arguments")
			}
			return receiver.Fields["cascadeDelete"], true, nil
		case "isRestrictedDelete":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.isRestrictedDelete expects 0 arguments")
			}
			return receiver.Fields["restrictedDelete"], true, nil
		case "isDeprecatedAndHidden":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.isDeprecatedAndHidden expects 0 arguments")
			}
			return receiver.Fields["deprecatedAndHidden"], true, nil
		case "getJunctionIdListNames":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.getJunctionIdListNames expects 0 arguments")
			}
			if value, ok := receiver.Fields["junctionIdListNames"]; ok {
				return privateDescribeCollection(value), true, nil
			}
			return typedList("List<String>"), true, nil
		case "getJunctionReferenceTo":
			if len(args) != 0 {
				return Null, true, fmt.Errorf("Schema.ChildRelationship.getJunctionReferenceTo expects 0 arguments")
			}
			if value, ok := receiver.Fields["junctionReferenceTo"]; ok {
				return privateDescribeCollection(value), true, nil
			}
			return typedList("List<Schema.SObjectType>"), true, nil
		}
	}
	return Null, false, nil
}
