package vm

import "strings"

// memberNames finds the spelling a handler uses for a member name written in
// any case. The first name of the list that differs only in case wins, as in
// canonicalStdlibMemberName, and a name the list does not hold stays as it is.
type memberNames struct {
	names  []string
	exact  map[string]string // a name of the list to the winner
	folded map[string]string // the same, by the name in lower case
}

func newMemberNames(names ...string) *memberNames {
	table := &memberNames{names: names, exact: make(map[string]string, len(names)), folded: make(map[string]string, len(names))}
	for _, name := range names {
		lower := asciiLower(name)
		first, known := table.folded[lower]
		if !known {
			first = name
			table.folded[lower] = name
		}
		table.exact[name] = first
	}
	return table
}

func (t *memberNames) canonical(method string) string {
	if name, ok := t.find(method); ok {
		return name
	}
	return method
}

// find reports whether the list holds method. The spelling it returns is the
// constant of the list, the same bytes the search returned.
func (t *memberNames) find(method string) (string, bool) {
	if name, ok := t.exact[method]; ok {
		return name, true
	}
	if len(method) > len(asciiLowerBuffer{}) || !isASCII(method) {
		for _, name := range t.names {
			if strings.EqualFold(method, name) {
				return name, true
			}
		}
		return "", false
	}
	var buf asciiLowerBuffer
	name, ok := t.folded[string(asciiLowerInto(buf[:0], method))]
	return name, ok
}

var (
	listMemberNames = newMemberNames("add", "addAll", "addToRelationship", "getAddedToRelationship", "getMarkedForDeletion", "markForDelete", "size", "isEmpty", "get", "contains", "indexOf", "clone", "deepClone", "iterator", "sort", "remove", "clear", "set", "getSObjectType")
	setMemberNames  = newMemberNames("add", "addAll", "size", "isEmpty", "contains", "containsAll", "remove", "clear", "removeAll", "retainAll", "clone", "deepClone", "iterator")
	mapMemberNames  = newMemberNames("put", "putAll", "get", "containsKey", "containsValue", "keySet", "values", "remove", "clear", "size", "isEmpty", "clone", "deepClone")

	integerStdlibNames = newMemberNames("format", "intValue", "longValue", "decimalValue")
	stringStdlibNames  = newMemberNames(stringStdlibMethodNames...)
	decimalStdlibNames = newMemberNames("abs", "setScale", "round", "intValue", "longValue", "doubleValue", "format", "toPlainString", "divide", "pow", "scale", "precision", "stripTrailingZeros")
	listStdlibNames    = newMemberNames("add", "addAll", "clear", "clone", "contains", "deepClone", "get", "getSObjectType", "isEmpty", "iterator", "remove", "set", "size", "sort")
	setStdlibNames     = newMemberNames("add", "addAll", "clear", "clone", "contains", "containsAll", "deepClone", "isEmpty", "iterator", "remove", "removeAll", "retainAll", "size")
	mapStdlibNames     = newMemberNames("clear", "clone", "containsKey", "containsValue", "deepClone", "get", "getSObjectType", "isEmpty", "keySet", "put", "putAll", "remove", "size", "values")

	enumMemberNames = newMemberNames("equals", "hashCode", "name", "ordinal", "toString")
)

var platformObjectMemberNames = newMemberNames(
	"get", "iterator", "getQuery", "getJobId", "getTriggerId", "getAsyncApexJobId", "getRequestId", "getResult",
	"getException", "getDuplicateSignature", "setDuplicateSignature", "getMaximumQueueableStackDepth",
	"setMaximumQueueableStackDepth", "getMinimumQueueableDelayInMinutes", "setMinimumQueueableDelayInMinutes",
	"newSObject", "getDescribe", "getRecordTypeInfosByName", "getRecordTypeInfosById", "getRecordTypeId",
	"getMap", "getName", "getLabel", "getType", "getSoapType", "isNillable", "isExternalId", "isUnique",
	"isEncrypted", "isNameField", "getLength", "getPrecision", "getScale", "isHtmlFormatted", "getReferenceTo",
	"getRelationshipName", "getPicklistValues", "getSObjectField", "getFields", "getFieldPath", "getRequired",
	"getDbRequired", "getController", "getControllerValues", "isAccessible", "isCreateable", "isUpdateable",
	"getTabs", "isSelected", "getSObjectName", "isCustom", "getIconUrl", "getIcons", "getContentType",
	"getHeight", "getTheme", "getWidth", "getColor", "getContext", "to15", "getSObjectType", "toStartOfMonth",
	"toEndOfMonth", "format", "formatGmt", "toString", "date", "dateGmt", "time", "timeGmt", "year", "month",
	"day", "getTime", "addDays", "addMonths", "addYears", "addHours", "addMinutes", "addSeconds", "daysBetween",
	"monthsBetween", "isSameDay", "dayOfYear", "daysInMonth", "isLeapYear", "equals", "hashCode", "newInstance",
	"isAssignableFrom", "getNamespace", "getPackageName", "send", "toExternalForm", "getProtocol", "getHost",
	"getAuthority", "getPath", "getQuery", "getRef", "getFile", "getPort", "getDefaultPort", "addHeader",
	"getHeader", "getHeaderKeys", "addParameter", "addParam", "getParameter", "getParam", "getParameterKeys",
	"getParamKeys", "setStaticResource", "setStatusCode", "setHeader", "getId", "getRecord", "save",
	"quickSave", "delete", "view", "edit", "cancel", "reset", "addFields", "getRecords", "getSelected",
	"setSelected", "getPageSize", "setPageSize", "getPageNumber", "first", "last", "next", "previous",
	"getHasNext", "getHasPrevious", "getCompleteResult", "getListViewOptions", "setPageNumber", "setFilterId",
	"getFilterId", "setToAddresses", "setCcAddresses", "setBccAddresses", "setFileAttachments",
	"setEntityAttachments", "setDocumentAttachments", "setTargetObjectIds", "setBody", "setContentType",
	"setFileName", "setInline", "getBody", "getContentType", "getFileName", "getId", "getInline", "setSubject",
	"setPlainTextBody", "setHtmlBody", "setReplyTo", "setSenderDisplayName", "setSaveAsActivity",
	"setTreatBodiesAsTemplate", "setTreatTargetObjectAsRecipient", "setUseSignature", "setBccSender",
	"setOneClickPost", "setUnsubscribeComment", "setUnsubscribeUrls", "getToAddresses", "getCcAddresses",
	"getBccAddresses", "getFileAttachments", "getEntityAttachments", "getDocumentAttachments",
	"getTargetObjectIds", "setWhatIds", "setTemplateId", "setDescription", "setOptOutPolicy",
	"setEmailPriority", "setOrgWideEmailAddressId", "setWhatId", "getWhatIds", "getTemplateId",
	"getDescription", "getOptOutPolicy", "getSaveAsActivity", "getEmailPriority", "getOrgWideEmailAddressId",
	"getTemplateName", "getUnsubscribeComment", "getUnsubscribeUrls", "getOneClickPost",
	"isTreatBodiesAsTemplate", "isTreatTargetObjectAsRecipient", "isUserMail", "getActionEnumOrId",
	"getActionName", "getActionType", "getContextId", "getDefaultValue", "getDefaultValueFormulas",
	"getDefaultValues", "getErrors", "getField", "getFromAddressList", "getInReplyToId", "getLayout",
	"getParameters", "getQuickActionName", "getRecord", "getSuccessMessage", "getTargetParentField",
	"getTargetRecordTypeId", "getTargetSObject", "getTargetSobjectType", "getContextSobjectType", "getIds",
	"isCreated", "isEditableForNew", "isEditableForUpdate", "isPlaceholder", "isRequired", "isStandard",
	"isSuccess", "setContextId", "setIgnoreTemplateSubject", "setInsertTemplateBody", "setQuickActionName",
	"setRecord", "setTemplateId",
)

// An exception answers these besides the names of every platform object.
var exceptionObjectMemberNames = newMemberNames(append(append([]string(nil), platformObjectMemberNames.names...),
	"getMessage", "setMessage", "getNumDml", "getDmlType", "getDmlMessage", "getDmlStatusCode", "getDmlFields",
	"getDmlId", "getDmlIndex", "getInaccessibleFields", "getCause", "initCause", "getDescription", "getIndex",
	"getPattern", "getTypeName", "getLineNumber", "getStackTraceString", "toString")...)

var limitGetterNames = newMemberNames(
	"getQueries", "getLimitQueries", "getQueryRows", "getLimitQueryRows", "getDmlStatements",
	"getLimitDmlStatements", "getDMLStatements", "getLimitDMLStatements", "getDmlRows", "getLimitDmlRows",
	"getDMLRows", "getLimitDMLRows", "getHeapSize", "getLimitHeapSize", "getCpuTime", "getLimitCpuTime",
	"getCallouts", "getLimitCallouts", "getAsyncJobs", "getLimitAsyncJobs", "getAsyncCalls",
	"getLimitAsyncCalls", "getQueueableJobs", "getLimitQueueableJobs", "getFutureCalls", "getLimitFutureCalls",
	"getBatchJobs", "getLimitBatchJobs", "getScheduledJobs", "getLimitScheduledJobs", "getEmailInvocations",
	"getLimitEmailInvocations", "getAggregateQueries", "getLimitAggregateQueries", "getFindSimilarCalls",
	"getLimitFindSimilarCalls", "getMobilePushApexCalls", "getLimitMobilePushApexCalls",
	"getPublishImmediateDML", "getLimitPublishImmediateDML", "getQueryLocatorRows", "getLimitQueryLocatorRows",
	"getSavepointRollbacks", "getLimitSavepointRollbacks", "getSoslQueries", "getLimitSoslQueries",
	"getDataCloudCursors", "getLimitDataCloudCursors", "getDataCloudCursorRows", "getLimitDataCloudCursorRows",
	"getDataCloudFlexCredits", "getLimitDataCloudFlexCredits",
)

var jsonGeneratorMemberNames = newMemberNames(
	"writeStartObject", "writeEndObject", "writeStartArray", "writeEndArray", "writeFieldName", "writeString",
	"writeStringField", "writeObject", "writeObjectField", "writeNumber", "writeNumberField", "writeBoolean",
	"writeBooleanField", "writeNull", "writeNullField", "writeRaw", "writeRawValue", "writeRawField",
	"writeDate", "writeDateField", "writeDateTime", "writeDatetime", "writeDateTimeField", "writeDatetimeField",
	"writeTime", "writeTimeField", "writeId", "writeIdField", "writeBlob", "writeBlobField", "getAsString",
	"close", "isClosed",
)

var jsonParserMemberNames = newMemberNames(
	"nextToken", "nextValue", "getCurrentToken", "hasCurrentToken", "getLastClearedToken", "getText",
	"getCurrentName", "getIntegerValue", "getLongValue", "getDecimalValue", "getDoubleValue", "getBooleanValue",
	"getDateValue", "getDatetimeValue", "getDateTimeValue", "getTimeValue", "getIdValue", "getBlobValue",
	"skipChildren", "clearCurrentToken", "readValueAs", "readValueAsStrict",
)

var sObjectMemberNames = newMemberNames(
	"addError", "hasErrors", "getErrors", "get", "put", "putSObject", "isSet", "clear",
	"getPopulatedFieldsAsMap", "getSObjectType", "getSObject", "getSObjects", "getQuickActionName", "getAll",
	"getInstance", "getOrgDefaults", "getValues", "recalculateFormulas", "setOptions", "getOptions", "clone",
	"isClone", "getCloneSourceId",
)

var sObjectCallShapeNames = newMemberNames(
	"addError", "hasErrors", "getErrors", "get", "put", "putSObject", "isSet", "clear",
	"getPopulatedFieldsAsMap", "getSObjectType", "getSObject", "getSObjects", "getQuickActionName", "getAll",
	"getInstance", "getOrgDefaults", "getValues", "recalculateFormulas",
)

var patternMemberNames = newMemberNames(
	"matches", "matcher", "pattern", "split",
)

var matcherMemberNames = newMemberNames(
	"matches", "lookingAt", "find", "group", "groupCount", "start", "end", "replaceAll", "replaceFirst",
	"reset", "region", "regionStart", "regionEnd", "usePattern", "hasAnchoringBounds", "hasTransparentBounds",
	"useAnchoringBounds", "useTransparentBounds", "hitEnd", "pattern", "requireEnd",
)

var httpRequestMemberNames = newMemberNames(
	"setEndpoint", "getEndpoint", "setMethod", "getMethod", "setBody", "setBodyAsBlob", "setBodyDocument",
	"getBodyDocument", "setClientCertificateName", "setClientCertificate", "setHeader", "getHeaderKeys",
	"getHeader", "setCompressed", "getCompressed", "setTimeout", "getTimeout", "getBody", "getBodyAsBlob",
	"toString",
)

var httpResponseMemberNames = newMemberNames(
	"setBody", "setBodyAsBlob", "getBody", "getBodyAsBlob", "getBodyDocument", "getXmlStreamReader",
	"setStatusCode", "setStatus", "getStatus", "setHeader", "getHeaderKeys", "getHeader", "getStatusCode",
	"toString",
)

var pageReferenceMemberNames = newMemberNames(
	"getContent", "getContentAsPDF", "getUrl", "getAnchor", "setAnchor", "setRedirect", "getRedirect",
	"getRedirectCode", "setRedirectCode", "getParameters", "getHeaders", "getCookies", "setCookies",
)
