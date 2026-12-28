package vm

import (
	"cmp"
	"fmt"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

// Keep target and permission identities separate so warm describe lookups do
// not allocate concatenated keys. The permission sets of the user are those of
// the rows at that moment (permissionSourcesOf).
const describeFieldResultKeyHint = 64

type describeCacheKey struct {
	ObjectName                      string
	FieldName                       string
	ProfileID                       string
	UserID                          string
	PermissionSets                  string
	TaskFieldOrder                  bool
	CustomFieldCaseOrder            bool
	DeveloperCatalogFieldOrder      bool
	OmitMetadataSystemModstamp      bool
	InsideRunAs                     bool
	RequestAccess                   bool
	CustomMetadataAccessible        bool
	AnonymousWhatProfile            string
	AnonymousWhatAPI                int
	TaskWhatReferences              taskWhatReferenceBand
	PrivacyWhatReference            bool
	ApprovalSubmissionWhatReference bool
	WhatReferenceAPI                int
	FeedParentAPI                   string
	SavedCreateDenied               bool
	UserLocaleDescribeAPI           int
	TestPicklistAPI                 int
	AnonymousRowCause               bool
	ArchivedRowCause                bool
	OmitPermissionViewAllFields     bool
	OmitFieldServiceAccess          bool
	LegacyProfileFieldCreateDenied  bool
	FeatureAPIVersion               string
	SavedFieldInventoryAPI          string
	SourceWriteAccess               storage.StandardObjectWriteAccess
	CapturedApexDescribeAPI         string
	CapturedSchemaAPI               string
	MessagingLookupSchema           bool
	FeatureNamedSource              bool
	NamedReferenceFields            bool
	API68CapturedShape              bool
	// ScratchUngrantedRecordTypes: the object has scratch-ungranted record
	// types and the active chain makes them unavailable, so RecordTypeInfo
	// differs between API versions in one transaction.
	ScratchUngrantedRecordTypes     bool
	API68NamedRoute                 bool
	API68PermissionInventory        bool
	CapturedUndeletable             bool
	CapturedNamePointing            bool
	DeveloperPermissionInventoryAPI int
	AnonymousFieldPolicy            bool
	QuoteReferenceReadDenied        bool
	PlainDeveloperNamed             bool
	PlainDeveloperProjection        bool
	LegacyOptionalFieldPolicy       bool
	AdminOptionalFieldPolicy        bool
	TestAccountTextFieldGrant       bool
	TestCaseTextFieldGrant          bool
	OmitAccountPortal               bool
	OmitIdentityPicklistFields      bool
	OmitDeveloperPicklistFields     bool
	DeveloperPicklist               bool
	OmitPrivacyRequestRecordType    bool
	DeveloperLeadDescribeGrant      bool
	EnterpriseContactDoNotCall      bool
	DeveloperContactPreferenceGrant bool
}

// childRelationshipCache memoizes parent-object -> child relationship describe
// values. The key includes the source API; org schema (object definitions and
// namespace) is immutable across test methods that share a schema, so
// the cache is shared across runtime clones produced by CloneRuntime. The
// RWMutex makes concurrent reuse by parallel test workers safe. Schema-mutating
// tests get a fresh private instance via clearMetadataCaches, preserving
// isolation.
type childRelationshipCache struct {
	mu      sync.RWMutex
	entries map[string][]Value
}

type childRelationshipLookupKey struct {
	ParentObject string
	Relationship string
	APIVersion   string
}

type childRelationshipLookup struct {
	ChildType             string
	CanonicalRelationship string
}

type childRelationshipLookupCache struct {
	mu      sync.RWMutex
	entries map[childRelationshipLookupKey]childRelationshipLookup
}

// childRelationshipFieldKey is a question to isChildRelationshipField.
type childRelationshipFieldKey struct {
	object, field, api string
	objects            int
}

type loadedChildRelationshipLookupCache struct {
	mu      sync.RWMutex
	entries map[string]loadedChildRelationshipLookup
}

type lazyChildRelationshipLookupCache struct {
	mu      sync.RWMutex
	entries map[string]lazyChildRelationshipLookup
}

func newChildRelationshipCache() *childRelationshipCache {
	return &childRelationshipCache{entries: make(map[string][]Value)}
}

func newChildRelationshipLookupCache() *childRelationshipLookupCache {
	return &childRelationshipLookupCache{entries: make(map[childRelationshipLookupKey]childRelationshipLookup)}
}

func newLoadedChildRelationshipLookupCache() *loadedChildRelationshipLookupCache {
	return &loadedChildRelationshipLookupCache{entries: make(map[string]loadedChildRelationshipLookup)}
}

func newLazyChildRelationshipLookupCache() *lazyChildRelationshipLookupCache {
	return &lazyChildRelationshipLookupCache{entries: make(map[string]lazyChildRelationshipLookup)}
}

func sObjectDescribeOptionsValue(name string) Value {
	return Value{Kind: ValueObject, Type: "Schema.SObjectDescribeOptions", Text: name}
}

// The result owns its fields. Collections stay shared until Apex uses them.
func overlaySObjectDescribe(template Value, nameOverride, optionOverride string) Value {
	out := template
	out.Ref = newValueRef()
	if template.Fields != nil {
		out.Fields = make(map[string]Value, len(template.Fields))
		for name, value := range template.Fields {
			out.Fields[name] = value
		}
	}
	if nameOverride != "" {
		out.Fields["name"] = String(nameOverride)
	}
	if optionOverride != "" {
		out.Fields["sObjectDescribeOption"] = sObjectDescribeOptionsValue(optionOverride)
	}
	return out
}

// A field result shares its fields with the cache. Only materialize a list
// when Apex asks for it. A reference field shares that list across results.
// NATIVE describe_lists_by_name/org.tsv:2-169, platform_collection_getters/org.tsv:186-209
type describeListKey struct {
	owner    uint64
	property string
}

type describeListViews struct {
	lists   map[describeListKey]describeListView
	backing map[*Value]bool
}

type describeListView struct {
	ref     uint64
	content *Coll
}

func (vm *VM) beginDescribeLists() func() {
	previous := vm.describeLists
	vm.describeLists = describeListViews{}
	return func() { vm.describeLists = previous }
}

func (vm *VM) describeCollection(result Value, property string) Value {
	source := result.Fields[property]
	key := describeListKey{result.Ref, property}
	if property == "referenceTo" && len(source.Coll.GetList()) != 0 {
		key.owner = source.Ref
	}
	views := &vm.describeLists
	if view, ok := views.lists[key]; ok {
		source.Ref, source.Coll = view.ref, view.content
		return source
	}
	if property == "referenceTo" && len(source.Coll.GetList()) == 0 && isSObjectSystemUserReferenceField(result.Fields["name"].Text) {
		source = List(sObjectTypeToken("User"))
	}
	if (source.Kind != ValueList && source.Kind != ValueMap) || key.owner == 0 {
		return privateDescribeCollection(source)
	}
	if views.lists == nil {
		views.lists = make(map[describeListKey]describeListView)
		views.backing = make(map[*Value]bool)
	}
	if source.Kind == ValueMap {
		source = privateDescribeCollection(source)
		vm.ownCollection(&source)
		views.lists[key] = describeListView{source.Ref, source.Coll}
		return source
	}
	// Keep shared slots read-only until a list writer detaches them.
	items := slices.Clip(source.Coll.GetList())
	if len(items) > 0 {
		views.backing[&items[0]] = true
	}
	source.Ref, source.Coll = newValueRef(), NewColl(Coll{List: items})
	vm.ownCollection(&source)
	views.lists[key] = describeListView{source.Ref, source.Coll}
	return source
}

// privateDescribeCollection copies collection storage without cloning
// immutable schema elements. Schema object members that expose another
// collection call this helper again, so every Apex-mutable branch becomes
// private before it can be changed.
func privateDescribeCollection(value Value) Value {
	switch value.Kind {
	case ValueList:
		out := value
		out.Ref = newValueRef()
		out.SetList(append([]Value(nil), value.Coll.GetList()...))
		out.partFrom(value)
		return out
	case ValueSet:
		out := value
		out.Ref = newValueRef()
		out.SetSet(append([]Value(nil), value.Coll.GetSet()...))
		out.partFrom(value)
		return out
	case ValueMap:
		out := value
		out.Ref = newValueRef()
		out.SetMap(make(map[string]Value, len(value.Coll.GetMap())))
		for key, item := range value.Coll.GetMap() {
			out.Coll.GetMap()[key] = item
		}
		out.SetMapKeys(make(map[string]Value, len(value.Coll.GetMapKeys())))
		for key, item := range value.Coll.GetMapKeys() {
			out.Coll.GetMapKeys()[key] = item
		}
		out.SetMapOrder(append([]string(nil), value.Coll.GetMapOrder()...))
		out.partFrom(value)
		return out
	default:
		return value
	}
}

func (c *childRelationshipCache) load(key string) ([]Value, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return shareChildRelationshipValues(value), true
}

// store keeps value as the generation's shared relationship values and returns
// the caller's own list over them. The values are read-only until a VM writes
// one: the relationship objects and their token objects carry fieldsShared, so
// a write clones that object's Fields first (privatizeSharedDescribeToken,
// setGraphFieldValue, the alias replace walkers). Only the list is copied.
func (c *childRelationshipCache) store(key string, value []Value) []Value {
	if c == nil {
		return value
	}
	markChildRelationshipValuesShared(value)
	for i := range value {
		keepInCache(value[i])
	}
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
	return shareChildRelationshipValues(value)
}

// shareChildRelationshipValues copies the list; the values keep their shared fields.
func shareChildRelationshipValues(values []Value) []Value {
	if len(values) == 0 {
		return nil
	}
	return append(make([]Value, 0, len(values)), values...)
}

// markChildRelationshipValuesShared flags freshly built values, and the token
// objects they hold, before they are published. Callers own the values.
func markChildRelationshipValuesShared(values []Value) {
	for i := range values {
		value := &values[i]
		if value.Fields == nil {
			continue
		}
		value.fieldsShared = true
		for name, field := range value.Fields {
			if field.Kind == ValueObject && field.Fields != nil && !field.fieldsShared {
				field.fieldsShared = true
				value.Fields[name] = field
			}
		}
	}
}

func (c *childRelationshipLookupCache) load(key childRelationshipLookupKey) (childRelationshipLookup, bool) {
	if c == nil {
		return childRelationshipLookup{}, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.entries[key]
	return value, ok
}

func (c *childRelationshipLookupCache) store(key childRelationshipLookupKey, value childRelationshipLookup) childRelationshipLookup {
	if c == nil {
		return value
	}
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
	return value
}

func (c *loadedChildRelationshipLookupCache) load(key string) (loadedChildRelationshipLookup, bool) {
	if c == nil {
		return loadedChildRelationshipLookup{}, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.entries[key]
	return value, ok
}

func (c *loadedChildRelationshipLookupCache) store(key string, value loadedChildRelationshipLookup) loadedChildRelationshipLookup {
	if c == nil {
		return value
	}
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
	return value
}

func (c *lazyChildRelationshipLookupCache) load(key string) (lazyChildRelationshipLookup, bool) {
	if c == nil {
		return lazyChildRelationshipLookup{}, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.entries[key]
	return value, ok
}

func (c *lazyChildRelationshipLookupCache) store(key string, value lazyChildRelationshipLookup) lazyChildRelationshipLookup {
	if c == nil {
		return value
	}
	c.mu.Lock()
	c.entries[key] = value
	c.mu.Unlock()
	return value
}

func (c *lazyChildRelationshipLookupCache) size() int {
	if c == nil {
		return 0
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// AuthProvider write flags use the default administrator when Apex runs
// without an explicit user, as in the anonymous object CRUD captures.
func (vm *VM) describeObjectWritePermission(name, method string) bool {
	if method == "isCreateable" && (vm.savedObjectCreateDenied(name) || vm.developerInputShape(name).denyCreate) {
		return false
	}
	if strings.EqualFold(name, "AuthProvider") && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" {
		return false
	}
	if vm.testContext != nil && storage.PlainDeveloperApexWriteDenied(name, vm.currentMethod.APIVersion, method) && vm.plainDeveloperApexInventoryAPI() != "" {
		return false
	}
	if method == "isDeletable" && vm.capturedDescribeUndeletable(name) {
		return false
	}
	return vm.currentUserObjectPermission(name, method)
}

func (vm *VM) savedObjectCreateDenied(name string) bool {
	return vm != nil && vm.testContext != nil &&
		(vm.loyaltyPromotionCreateDenied(name) || storage.SavedObjectCreateDenied(name, vm.currentMethod.APIVersion) && vm.plainDeveloperFieldOrderTest())
}

func (vm *VM) describeSObjectValue(name string, definition storage.ObjectDefinition) Value {
	vm.ensureMetadataCacheGeneration()
	cacheKey := vm.describeSObjectCacheKey(name)
	customMetadata := hasSuffixFold(definition.APIName, "__mdt")
	var customMetadataAccessible bool
	if customMetadata {
		customMetadataAccessible = vm.pre54SettingDescribeAccessible(name) || vm.currentUserObjectPermission(name, "isAccessible")
		if cacheKey != (describeCacheKey{}) {
			cacheKey.CustomMetadataAccessible = customMetadataAccessible
		}
	}
	cacheKey.OmitMetadataSystemModstamp = cacheKey != (describeCacheKey{}) && vm.omitCustomMetadataSystemModstamp(definition)
	cacheKey.CustomFieldCaseOrder = cacheKey != (describeCacheKey{}) && hasSuffixFold(name, "__c") && vm.plainDeveloperFieldOrderTest()
	scratchUngranted := definition.Metadata[dml.ScratchUngrantedRecordTypesKey] != "" && vm.scratchUngrantedDescribeApply()
	if scratchUngranted {
		vm.scratchUngrantedDescribed = true
	}
	cacheKey.ScratchUngrantedRecordTypes = cacheKey != (describeCacheKey{}) && scratchUngranted
	if cacheKey != (describeCacheKey{}) {
		if cached, ok := vm.describeCache[cacheKey]; ok {
			return cached
		}
	}
	share, source := vm.sharedDescribeFor(name, definition)
	definition = vm.projectStandardAPI68Fields(name, vm.describePreparedDefinition(name, definition), definition)
	desc := Object("Schema.DescribeSObjectResult")
	desc.Fields["name"] = String(vm.describeObjectName(name))
	desc.Fields["localName"] = String(vm.localSchemaName(vm.describeObjectName(name)))
	desc.Fields["label"] = String(definition.Label)
	desc.Fields["labelPlural"] = String(definition.PluralLabel)
	desc.Fields["keyPrefix"] = String(definition.KeyPrefix)
	prefix, prefixKnown := storage.StandardObjectDescribeKeyPrefix(name)
	metadataNull, _ := storage.StandardObjectMetadata(name, "keyPrefixNull")
	if (prefixKnown && prefix == nil) || metadataNull == "true" {
		desc.Fields["keyPrefix"] = Null
	}
	identity, captured := storage.StandardObjectDescribeIdentityFor(name)
	if captured {
		// A label the project renamed keeps its own text.
		own, ownPlural := storage.StandardObjectOwnLabels(name, definition.Label, definition.PluralLabel)
		if own {
			desc.Fields["label"] = String(identity.Label)
		}
		if ownPlural {
			desc.Fields["labelPlural"] = String(identity.PluralLabel)
		}
		if identity.KeyPrefix == "" {
			desc.Fields["keyPrefix"] = Null
		}
	}
	if inventoryName := definition.Metadata[plainTestInventoryTokenField]; inventoryName != "" {
		desc.Fields["sObjectType"] = plainTestInventoryTypeToken(inventoryName)
	} else if inventoryName := definition.Metadata[measuredGlobalInventoryField]; inventoryName != "" {
		desc.Fields["sObjectType"] = measuredInventoryTypeToken(inventoryName)
	} else {
		desc.Fields["sObjectType"] = sObjectTypeToken(name)
	}
	if customMetadata {
		desc.Fields["accessible"] = Bool(customMetadataAccessible)
	} else {
		desc.Fields["accessible"] = Bool(vm.currentUserObjectPermission(name, "isAccessible"))
	}
	desc.Fields["createable"] = Bool(vm.describeObjectWritePermission(name, "isCreateable"))
	desc.Fields["updateable"] = Bool(vm.describeObjectWritePermission(name, "isUpdateable"))
	desc.Fields["deletable"] = Bool(vm.describeObjectWritePermission(name, "isDeletable"))
	if frame := vm.runAsFieldReads; frame != nil && !desc.Fields["accessible"].Bool {
		if frame.denied == nil {
			frame.denied = make(map[string]bool)
		}
		frame.denied[strings.ToLower(name)] = true
	}
	desc.Fields["queryable"] = Bool(vm.currentUserObjectPermission(name, "isQueryable"))
	if storage.IsGeneratedHistoryObject(definition) {
		desc.Fields["createable"] = Bool(false)
		desc.Fields["updateable"] = Bool(false)
		desc.Fields["deletable"] = Bool(false)
	}
	if strings.EqualFold(name, "BatchApexErrorEvent") && storage.IsKnownStandardObject(name) {
		// Native rows share_mdt_event_runas (API 62.0 and 67.0): the standard
		// error event reads accessible and not createable.
		desc.Fields["createable"] = Bool(false)
	}
	if storage.IsCustomMetadataDefinition(definition) {
		// A custom metadata type is never written through DML
		// (cmdt_describe_flags).
		desc.Fields["createable"] = Bool(false)
		desc.Fields["updateable"] = Bool(false)
		desc.Fields["deletable"] = Bool(false)
	}
	desc.Fields["searchable"] = Bool(vm.currentUserObjectPermission(name, "isSearchable"))
	desc.Fields["customSetting"] = Bool(storage.IsCustomSettingDefinition(definition))
	desc.Fields["custom"] = Bool(isCustomObjectLikeName(definition.APIName))
	feedEnabled := describeMetadataBoolValue(definition.Metadata, "feedEnabled", false)
	if _, explicit := definition.Metadata["feedEnabled"]; !explicit {
		if value, ok := storage.StandardObjectMetadata(name, "feedEnabled"); ok {
			feedEnabled = describeMetadataBoolValue(map[string]string{"feedEnabled": value}, "feedEnabled", false)
		}
	}
	desc.Fields["feedEnabled"] = feedEnabled
	desc.Fields["mergeable"] = describeMetadataBoolValue(definition.Metadata, "mergeable", false)
	desc.Fields["mruEnabled"] = Bool(true)
	undeletable := !storage.IsCustomMetadataDefinition(definition)
	if strings.EqualFold(name, "AuthProvider") || strings.EqualFold(name, "PaymentGatewayProvider") || strings.EqualFold(name, "ApexClass") ||
		knowledgeArticleObject(name) {
		undeletable = desc.Fields["deletable"].Bool
	}
	desc.Fields["undeletable"] = Bool(undeletable)
	desc.Fields["deprecatedAndHidden"] = Bool(false)
	if storage.IsGeneratedFeedObject(definition) {
		// NATIVE custom_feed_object/org.tsv a_desc 50.0 62.0 68.0.
		desc.Fields["keyPrefix"] = Null
		for _, flag := range []string{"createable", "updateable", "searchable", "undeletable", "custom"} {
			desc.Fields[flag] = Bool(false)
		}
		desc.Fields["feedEnabled"] = Bool(false)
	}
	desc.Fields["associateEntityType"] = describeMetadataStringValue(definition.Metadata, "associateEntityType")
	desc.Fields["associateParentEntity"] = describeMetadataStringValue(definition.Metadata, "associateParentEntity")
	if captured {
		desc.Fields["associateEntityType"] = describeTextOrNull(identity.AssociateEntityType)
		desc.Fields["associateParentEntity"] = describeTextOrNull(identity.AssociateParentEntity)
	}
	desc.Fields["dataTranslationEnabled"] = Null
	desc.Fields["defaultImplementation"] = Null
	desc.Fields["hasSubtypes"] = Bool(false)
	desc.Fields["implementedBy"] = Null
	desc.Fields["implementsInterfaces"] = describeTextOrNull(identity.ImplementsInterfaces)
	desc.Fields["isInterface"] = Bool(false)
	desc.Fields["isSubtype"] = Bool(false)
	desc.Fields["sObjectDescribeOption"] = sObjectDescribeOptionsValue("DEFERRED")
	pending := &pendingFieldMap{vm: vm, plan: vm.planSObjectFieldMap(name, definition), make: vm.buildSObjectFieldMap}
	if share != nil && cacheKey != (describeCacheKey{}) {
		pending.share, pending.source = share, source
		pending.key = describeShareFieldMapKey{object: name, callerNamespace: strings.TrimSpace(vm.currentCallerNamespace()), describeKey: cacheKey}
	}
	fields := Object("Schema.SObjectFieldMap")
	if vm.testContext != nil && cacheKey != (describeCacheKey{}) {
		fields.Fields["map"] = pending.placeholder()
	} else {
		fields.Fields["map"] = pending.build()
	}
	desc.Fields["fields"] = fields
	desc.Fields["fieldSets"] = vm.fieldSetMapValue(name, definition)
	// Plain Developer Idea and Solution expose a describe-only Master mapping.
	if len(definition.RecordTypes) == 0 && (strings.EqualFold(name, "Idea") || strings.EqualFold(name, "Solution")) && vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		ensureMasterRecordType(&definition)
	}
	recordTypeDefinitions := vm.describeRecordTypeDefinitions(name, definition.RecordTypes)
	recordTypes := make([]Value, 0, len(recordTypeDefinitions))
	byName := Map()
	byName.Type = "Map<String,Schema.RecordTypeInfo>"
	byDeveloperName := Map()
	byDeveloperName.Type = "Map<String,Schema.RecordTypeInfo>"
	byID := Map()
	byID.Type = "Map<Id,Schema.RecordTypeInfo>"
	masterDefault := !hasNonMasterDefaultRecordType(recordTypeDefinitions)
	for _, recordType := range recordTypeDefinitions {
		value := recordTypeInfoValue(recordType)
		if masterDefault && strings.EqualFold(recordType.DeveloperName, "Master") {
			// record_type_field_presence and record_type_shape: Master is the
			// default mapping unless another record type is the profile default.
			value.Fields["default"] = Bool(true)
			value.Fields["defaultRecordTypeMapping"] = Bool(true)
		}
		recordTypes = append(recordTypes, value)
		if name := recordTypeName(recordType); name != "" {
			key := String(name)
			encodedKey := mapKey(key)
			byName.Coll.GetMap()[encodedKey] = value
			byName.Coll.GetMapKeys()[encodedKey] = key
		}
		if recordType.DeveloperName != "" {
			key := String(recordType.DeveloperName)
			encodedKey := mapKey(key)
			byDeveloperName.Coll.GetMap()[encodedKey] = value
			byDeveloperName.Coll.GetMapKeys()[encodedKey] = key
		}
		if recordType.ID != "" {
			key := platformScalar("Id", recordType.ID.String())
			encodedKey := mapKey(key)
			byID.AddMapOrder(encodedKey)
			byID.Coll.GetMap()[encodedKey] = value
			byID.Coll.GetMapKeys()[encodedKey] = key
		}
	}
	// For a local custom object the by-name map visits labels in order, then
	// Master. The record_types capture varies both label and deployment order.
	if len(byName.Coll.GetMap()) > 1 && strings.HasSuffix(name, "__c") && strings.Count(name, "__") == 1 {
		master := mapKey(String("Master"))
		if byName.Coll.GetMap()[master].Fields["master"].Bool {
			keys := sortedMapKeys(byName.Coll.GetMap())
			i := slices.Index(keys, master)
			byName.SetMapOrder(append(slices.Delete(keys, i, i+1), master))
		}
	}
	desc.Fields["recordTypeInfos"] = List(recordTypes...)
	desc.Fields["recordTypeInfosByName"] = byName
	desc.Fields["recordTypeInfosByDeveloperName"] = byDeveloperName
	desc.Fields["recordTypeInfosById"] = byID
	if cacheKey != (describeCacheKey{}) {
		vm.describeCache[cacheKey] = keepInCache(desc)
	}
	return desc
}

// Custom metadata field maps first expose SystemModstamp at source API 56.
func (vm *VM) omitCustomMetadataSystemModstamp(definition storage.ObjectDefinition) bool {
	return storage.IsCustomMetadataDefinition(definition) && apexversion.Before(vm.currentMethod.APIVersion, 56)
}

// A standard object's custom fields can carry explicit field permissions.
func (vm *VM) standardFieldMapChecksGrants(objectName string) bool {
	return vm != nil && vm.Org != nil && len(vm.Org.Objects["FieldPermissions"].Records) != 0 && storage.IsKnownStandardObject(objectName)
}

// NATIVE describe_associated_audit/org.tsv. Ordinary record defaults
// include audit fields that the associated objects do not expose.
func associatedAuditFieldAbsent(kind, field string) bool {
	switch kind {
	case "History":
		return strings.EqualFold(field, "LastModifiedById") || strings.EqualFold(field, "LastModifiedDate") || strings.EqualFold(field, "SystemModstamp")
	case "Share":
		return strings.EqualFold(field, "CreatedById") || strings.EqualFold(field, "CreatedDate") || strings.EqualFold(field, "SystemModstamp")
	case "Feed":
		return strings.EqualFold(field, "LastModifiedById")
	}
	return false
}

// buildSObjectFieldMap builds the field tokens and their aliases from a
// prepared definition. The result stays immutable while shared across clones.
func (vm *VM) buildSObjectFieldMap(plan *sObjectFieldMapPlan) Value {
	sObjectFieldMapBuilds.Add(1)
	name, definition := plan.name, plan.definition
	fieldsMap := Map()
	fieldsMap.Type = "Schema.SObjectFieldMap"
	fieldsMap.Runtime = "sobjectfieldmap:" + name
	if definition.Metadata[plainTestInventoryTokenField] == agentHealthAlertEvent {
		fieldsMap.sobjectFieldMapPolicy |= completeFieldInventory
		return fieldsMap
	}
	fieldNames := plan.fieldNames
	if fieldNames == nil {
		fieldNames = slices.Sorted(maps.Keys(definition.Fields))
	}
	omitCustomMetadataStamp := plan.omitCustomMetadataStamp
	if omitCustomMetadataStamp {
		fieldsMap.sobjectFieldMapPolicy |= omitMetadataSystemModstamp
	}
	featureVersion, capturedFields, projection := plan.featureVersion, plan.capturedFields, plan.projection
	// Execute Anonymous describes omit this reference throughout APIs 50–61.
	omitMessagingCampaign := strings.EqualFold(name, "MessagingSession") && (apexversion.Range{Since: 50, Until: 62}).Allows(featureVersion)
	var catalogMembers map[string]bool
	if len(projection.CatalogOrder) > 0 {
		catalogMembers = make(map[string]bool, len(projection.CatalogOrder))
		for _, field := range projection.CatalogOrder {
			catalogMembers[strings.ToLower(field)] = true
		}
	}
	namedOnly := storage.StandardFeatureHasNamedOnlyFields(name)
	omitPausedFlowInterview := strings.EqualFold(name, "DynamicDataCapture") && apexversion.Before(featureVersion, 62)
	// NATIVE DynamicDataCapture describe lists no CurrencyIsoCode or
	// RecordTypeId, and OwnerId only from API 64: g2p_vmcore/org.tsv:204 anonymous 62.0
	// and g2p_vmcore/org.tsv:206 anonymous 64.0 (saved describe).
	dynamicDataCapture := strings.EqualFold(name, "DynamicDataCapture")
	omitDynamicOwner := dynamicDataCapture && apexversion.Before(featureVersion, 64)
	hasNonMasterRecordType := slices.ContainsFunc(definition.RecordTypes, func(recordType storage.RecordTypeInfo) bool {
		return recordType.DeveloperName != "" && !strings.EqualFold(recordType.DeveloperName, "Master")
	})
	omitMasterOnlyLookup := plan.omitMasterLookup && !hasNonMasterRecordType
	if catalogMembers != nil && hasNonMasterRecordType {
		// Record type metadata supplies this lookup independently of the captured catalog.
		catalogMembers["recordtypeid"] = true
	}
	permissionInventory := vm.apexPermissionFields(name, plan.developerAPI)
	identity, _ := storage.StandardObjectDescribeIdentityFor(name)
	for _, fieldName := range fieldNames {
		field := definition.Fields[fieldName]
		if (strings.EqualFold(fieldName, plan.omittedQuoteField) ||
			strings.EqualFold(fieldName, plan.omittedInputField) ||
			!definition.CompleteFieldSnapshot && associatedAuditFieldAbsent(identity.AssociateEntityType, fieldName) ||
			plan.omitAccountPortal && strings.EqualFold(fieldName, "IsCustomerPortal") ||
			plan.omitIdentityPicklists && identityPicklistDescribeField(fieldName) ||
			(plan.picklistAPI != 0 && defaultTestPicklistAbsent(name, fieldName, plan.picklistAPI) ||
				plan.omitDeveloperPicklists && omittedDeveloperPicklistField(name, fieldName)) && !controlsPicklist(definition, fieldName) ||
			omitMasterOnlyLookup && strings.EqualFold(fieldName, "RecordTypeId") ||
			dynamicDataCapture && (strings.EqualFold(fieldName, "RecordTypeId") || strings.EqualFold(fieldName, "CurrencyIsoCode")) ||
			omitDynamicOwner && strings.EqualFold(fieldName, "OwnerId")) &&
			!storage.StandardFieldPolicyPreservesConfiguredField(definition, fieldName) {
			continue
		}
		apiName := field.APIName
		if strings.TrimSpace(apiName) == "" {
			apiName = fieldName
		}
		if strings.TrimSpace(apiName) == "" {
			continue
		}
		key := strings.ToLower(apiName)
		if _, member := permissionInventory[key]; permissionInventory != nil && !member {
			if _, _, versioned := vm.permissionToken(name, apiName, plan.developerAPI); versioned &&
				!configuredPermissionToken(plan.held, apiName) {
				continue
			}
		}
		if omitCustomMetadataStamp && key == "systemmodstamp" {
			continue
		}
		present, measured := projection.Presence[key]
		if (measured && !present || catalogMembers != nil && !catalogMembers[key]) &&
			!isCustomSchemaName(apiName) && !storage.StandardFieldPolicyPreservesConfiguredField(definition, apiName) {
			continue
		}
		if observed := capturedFields[strings.ToLower(apiName)]; observed.Present != nil && !*observed.Present &&
			!storage.StandardFieldPolicyPreservesConfiguredField(definition, apiName) {
			continue
		}
		if namedOnly && !plan.namedSource && storage.StandardFeatureNamedOnlyField(name, apiName) {
			continue
		}
		if omitMessagingCampaign && key == "campaignid" && !storage.StandardFieldPolicyPreservesConfiguredField(definition, apiName) {
			continue
		}
		if featureVersion != "" {
			if visible, captured := storage.StandardFeatureFieldVersion(name, apiName, featureVersion); captured && !visible {
				continue
			}
		}
		if omitPausedFlowInterview && strings.EqualFold(apiName, "PausedFlowInterviewId") {
			continue
		}
		if (strings.EqualFold(apiName, plan.omittedPermissionField) &&
			!storage.StandardFieldPolicyPreservesConfiguredField(definition, fieldName)) ||
			plan.omitViewAllFields && strings.EqualFold(apiName, "PermissionsViewAllFields") {
			continue
		}
		if plan.anonymousPolicy && vm.policyHiddenField(name, apiName) {
			continue
		}
		// Anonymous describe uses the effective grant on the compound parent
		// for its components as well (location_describe/org.tsv:135-666).
		if plan.grantUser.ID != "" {
			grantField := apiName
			if field.CompoundFieldName != "" {
				grantField = field.CompoundFieldName
			}
			if isCustomSchemaName(grantField) && vm.anyFieldPermissionGrant(name, grantField) &&
				!vm.customFieldHasIntrinsicAccess(name, grantField) && !HasAssignedFieldReadGrant(vm.Org, plan.grantUser, name, grantField) {
				continue
			}
		}
		field.APIName = apiName
		field = describeFieldWithSystemOverlay(field)
		token := vm.sObjectFieldTokenFromField(name, field)
		locationComponentsFirst := catalogMembers != nil && vm.Org.HasDeveloperOrdersShape() && field.Type == storage.FieldLocation
		if !locationComponentsFirst {
			vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, field, token)
		}
		if field.Type == storage.FieldLocation && strings.HasSuffix(strings.ToLower(apiName), "__c") {
			base := apiName[:len(apiName)-len("__c")]
			for _, suffix := range []string{"__Latitude__s", "__Longitude__s"} {
				component, ok := storage.ResolveLocationComponentField(definition, "", base+suffix)
				if !ok {
					continue
				}
				if _, exists := fieldsMap.Coll.GetMap()[mapKey(String(component.APIName))]; exists {
					continue
				}
				vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, component, vm.sObjectFieldTokenFromField(name, component))
			}
		}
		if locationComponentsFirst {
			vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, field, token)
		}
	}
	defaultFieldNames := []string{"Id", "CreatedDate", "CreatedById", "LastModifiedDate", "LastModifiedById", "SystemModstamp"}
	if plan.newObject || storage.IsGeneratedHistoryObject(definition) || storage.IsGeneratedFeedObject(definition) || storage.IsChangeEventObject(definition) {
		// A change event's captured fields are already in its definition.
		defaultFieldNames = nil
	} else if plan.namedReference || vm.outboundTemplateStockRowType(definition.APIName) {
		// The captured fields of a named-source reference object are complete.
		defaultFieldNames = nil
	} else if storage.IsCustomMetadataDefinition(definition) {
		// Metadata identity fields are already supplied by the schema overlay.
		// CMT describes have no ordinary record audit, Name or OwnerId fields.
		defaultFieldNames = []string{"Id"}
		if !omitCustomMetadataStamp {
			defaultFieldNames = append(defaultFieldNames, "SystemModstamp")
		}
	} else if isCustomObjectLikeName(definition.APIName) {
		defaultFieldNames = append(defaultFieldNames, "Name")
		if !storage.IsMasterDetailCustomObject(definition) {
			defaultFieldNames = append(defaultFieldNames, "OwnerId")
		}
	}
	if storage.IsGeneratedShareObject(definition) {
		// Native custom-object share tables have no creation audit, system
		// timestamp, Name or OwnerId field.
		defaultFieldNames = []string{"Id", "LastModifiedDate", "LastModifiedById"}
	}
	for _, fieldName := range defaultFieldNames {
		if catalogMembers != nil && !catalogMembers[strings.ToLower(fieldName)] {
			continue
		}
		if _, ok := fieldsMap.Coll.GetMap()[mapKey(String(fieldName))]; ok {
			continue
		}
		if storage.StandardObjectOmitsAuditField(definition.APIName, fieldName) || associatedAuditFieldAbsent(identity.AssociateEntityType, fieldName) {
			continue
		}
		token := vm.sObjectFieldToken(name, fieldName)
		vm.addSObjectFieldMapEntry(&fieldsMap, name, fieldName, token)
	}
	if plan.accountTier {
		if _, exists := storage.ResolveFieldName(definition, "", "Tier"); !exists {
			field := plainDeveloperTierField()
			token := vm.sObjectFieldTokenFromField(name, field)
			token.Fields["__plainDeveloperTier"] = Bool(true)
			vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, field, token)
		}
	}
	for _, fieldName := range sortedApexSchemaSupplementFields(capturedFields) {
		if _, exists := fieldsMap.Coll.GetMap()[mapKey(String(fieldName))]; exists {
			continue
		}
		if field, found := storage.StandardApexSchemaDescribeField(name, fieldName, capturedFields[fieldName]); found {
			vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, field, vm.sObjectFieldTokenFromField(name, field))
		}
	}
	if projection.HasObservations() || len(projection.CatalogOrder) != 0 {
		supplements := capturedDescribeOrderFields(projection.Order)
		for _, field := range projection.CatalogOrder {
			supplements[field] = true
		}
		for fieldName, present := range projection.Presence {
			if present {
				supplements[fieldName] = true
			}
		}
		for _, fieldName := range slices.Sorted(maps.Keys(supplements)) {
			if _, found := fieldsMap.Coll.GetMap()[mapKey(String(strings.ToLower(fieldName)))]; found {
				continue
			}
			field, found := storage.CapturedApexDescribeField(name, fieldName)
			if !found {
				field = storage.Field{APIName: fieldName}
			}
			vm.addSObjectFieldMapFieldEntry(&fieldsMap, name, definition, field, vm.sObjectFieldTokenFromField(name, field))
		}
	}
	// Apply traversal evidence after field selection, including API-specific
	// omissions and supplements. The catalog supplies only their relative order.
	if catalog := plan.orderCatalog; catalog != "" && len(projection.CatalogOrder) == 0 {
		storage.VisitStandardRESTDescribeFields(catalog, "62.0", nil, func(field string) {
			projection.CatalogOrder = append(projection.CatalogOrder, strings.ToLower(field))
		})
	}
	if len(projection.Order) != 0 || len(projection.CatalogOrder) != 0 {
		applyCapturedApexDescribeOrder(&fieldsMap, projection)
	}
	if plan.savedInventory != nil {
		vm.projectSavedTestFieldInventory(&fieldsMap, name, definition, plan.savedInventory)
	}
	return fieldsMap
}

func sortedApexSchemaSupplementFields(fields map[string]storage.ApexSchemaFieldObservation) []string {
	var names []string
	for name, observed := range fields {
		if observed.Present != nil && *observed.Present {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func isQuotesOnlyDeveloperOrg(org *storage.OrgState) bool {
	features := project.WithoutDeveloperOrdersShape(org.ResolvedFeaturesReadOnly())
	return len(features) == 2 && org.HasFeatureReadOnly(project.StandardFieldEditionDeveloper) && org.HasFeatureReadOnly("Quotes")
}

// Select saved-test evidence by the org capabilities and executing source API.
func (vm *VM) capturedApexSchemaFields(object string) map[string]storage.ApexSchemaFieldObservation {
	if vm == nil || vm.testContext == nil || vm.currentMethod.ClassName == "" || vm.currentTrigger {
		return nil
	}
	if isQuotesOnlyDeveloperOrg(vm.Org) {
		return storage.StandardApexSchemaFields(object, vm.currentMethod.APIVersion)
	}
	return vm.Org.SavedApexSchemaFields(object, vm.currentMethod.APIVersion)
}

func (vm *VM) describeChildRelationshipsForDescribe(receiver *Value) (Value, error) {
	if receiver == nil || receiver.Fields == nil {
		return Null, fmt.Errorf("Schema.DescribeSObjectResult token missing object")
	}
	api := vm.currentSourceExecutionPolicy().APIVersion
	if existing, ok := receiver.Fields["childRelationships"]; ok && existing.Kind == ValueList {
		if version, marked := receiver.Fields["__gladeChildRelationshipsAPIVersion"]; !marked || version.Text == api {
			return existing, nil
		}
	}
	name, ok := receiver.Fields["name"]
	if !ok || name.Kind != ValueString || strings.TrimSpace(name.Text) == "" {
		return Null, fmt.Errorf("Schema.DescribeSObjectResult token missing object")
	}
	childRelationships := List(vm.describeChildRelationships(name.Text)...)
	childRelationships.Type = "List<Schema.ChildRelationship>"
	vm.ownCollection(&childRelationships)
	receiver.Fields["childRelationships"] = childRelationships
	receiver.Fields["__gladeChildRelationshipsAPIVersion"] = String(api)
	vm.rememberPublishedObjectFieldRefs(*receiver, Null, childRelationships)
	return childRelationships, nil
}

func (vm *VM) describePreparedDefinition(name string, definition storage.ObjectDefinition) storage.ObjectDefinition {
	vm.ensureMetadataCacheGeneration()
	cacheKey := strings.ToLower(strings.TrimSpace(name))
	var required []string
	if vm != nil && !definition.CompleteFieldSnapshot {
		required = storage.RequiredPicklistNames(name, vm.currentMethod.APIVersion)
		if len(required) != 0 && vm.plainDeveloperApexInventoryAPI() == "" && !vm.defaultDeveloperAdministrator() {
			required = nil
		}
	}
	var savedFields []string
	var savedAPI string
	if cacheKey == "user" || cacheKey == "permissionset" {
		savedFields, savedAPI = vm.savedTestFieldInventory(name)
		if savedAPI != "" {
			cacheKey += "@savedCheckboxes/" + savedAPI
		}
	}
	if len(required) != 0 {
		cacheKey += "@inputs/" + vm.currentMethod.APIVersion
	}
	if vm != nil && cacheKey != "" {
		if vm.describeDefCache == nil {
			vm.describeDefCache = make(map[string]storage.ObjectDefinition)
		}
		if cached, ok := vm.describeDefCache[cacheKey]; ok {
			return cached
		}
	}
	if share, source := vm.sharedDescribeFor(name, definition); share != nil && cacheKey != "" {
		prepared, ok := vm.sharedPreparedDefinition(share, name, source, func() storage.ObjectDefinition {
			return vm.prepareDescribeDefinition(name, definition)
		})
		if ok {
			prepared = savedCheckboxDefinition(prepared, savedFields, savedAPI)
			prepared = withRequiredPicklists(prepared, required)
			vm.describeDefCache[cacheKey] = prepared
			vm.indexPreparedChildTargets(cacheKey, prepared)
			return prepared
		}
	}
	definition = vm.prepareDescribeDefinition(name, definition)
	definition = savedCheckboxDefinition(definition, savedFields, savedAPI)
	definition = withRequiredPicklists(definition, required)
	if vm != nil && cacheKey != "" {
		vm.describeDefCache[cacheKey] = definition
		vm.indexPreparedChildTargets(cacheKey, definition)
	}
	return definition
}

// prepareDescribeDefinition privately completes a definition for describe.
func (vm *VM) prepareDescribeDefinition(name string, definition storage.ObjectDefinition) storage.ObjectDefinition {
	definition = cloneDescribeObjectDefinition(definition)
	if definition.KeyPrefix == "" {
		prefixName := definition.APIName
		if canonical, ok := storage.ResolveKnownStandardObjectName(prefixName); ok {
			prefixName = canonical
		} else if canonical, ok := storage.ResolveKnownStandardObjectName(name); ok {
			prefixName = canonical
		}
		if prefix := storage.StandardKeyPrefix(prefixName); prefix != "" {
			definition.KeyPrefix = prefix
		} else {
			definition.KeyPrefix = storage.AssignDeterministicPrefixes([]string{prefixName}, nil)[prefixName]
		}
	}
	if !vm.isNamedApexReferenceDescribe(definition.APIName) && !vm.outboundTemplateStockRowType(definition.APIName) {
		storage.EnsureStandardObjectFields(&definition)
	}
	storage.RemoveCustomSettingUnsupportedFields(&definition)
	if !isCustomSchemaName(definition.APIName) {
		storage.NameIndustriesChildRelationships(&definition)
	}
	if storage.IsCustomMetadataDefinition(definition) {
		// Custom metadata has metadata identity fields instead of the audit
		// and ownership fields of ordinary records.
		for fieldName := range definition.Fields {
			switch strings.ToLower(fieldName) {
			case "name", "ownerid", "createddate", "createdbyid", "lastmodifieddate", "lastmodifiedbyid":
				delete(definition.Fields, fieldName)
			}
		}
		if _, exists := storage.ResolveFieldName(definition, "", "Language"); !exists {
			definition.Fields["Language"] = storage.Field{APIName: "Language", Label: "Language", Type: storage.FieldString}
		}
	}
	if isCustomSchemaName(definition.APIName) {
		ensureMasterRecordType(&definition)
	}
	vm.applyAccountDescribeDefaults(&definition)
	return definition
}

func ensureMasterRecordType(definition *storage.ObjectDefinition) {
	if definition == nil {
		return
	}
	for i, recordType := range definition.RecordTypes {
		if strings.EqualFold(recordType.DeveloperName, "Master") {
			definition.RecordTypes[i].ID = storage.ID("012000000000000AAA")
			return
		}
	}
	definition.RecordTypes = append(definition.RecordTypes, storage.RecordTypeInfo{
		ID:            storage.ID("012000000000000AAA"),
		DeveloperName: "Master",
		Name:          "Master",
		Active:        true,
		Available:     true,
	})
}

func cloneDescribeObjectDefinition(definition storage.ObjectDefinition) storage.ObjectDefinition {
	out := definition
	if definition.Fields != nil {
		out.Fields = make(map[string]storage.Field, len(definition.Fields))
		for name, field := range definition.Fields {
			copied := field
			copied.SummaryFilterItems = append([]storage.SummaryFilterItem(nil), field.SummaryFilterItems...)
			copied.FilteredLookupInfo = cloneFilteredLookupInfo(field.FilteredLookupInfo)
			copied.ReferenceTo = append([]string(nil), field.ReferenceTo...)
			copied.PicklistValueSettings = clonePicklistSettings(field.PicklistValueSettings)
			copied.PicklistValues = append([]storage.PicklistValue(nil), field.PicklistValues...)
			out.Fields[name] = copied
		}
	}
	if definition.Relations != nil {
		out.Relations = append([]storage.Relationship(nil), definition.Relations...)
		for i := range out.Relations {
			out.Relations[i].ParentObjects = append([]string(nil), definition.Relations[i].ParentObjects...)
			out.Relations[i].JunctionIDListNames = append([]string(nil), definition.Relations[i].JunctionIDListNames...)
			out.Relations[i].JunctionReferenceTo = append([]string(nil), definition.Relations[i].JunctionReferenceTo...)
		}
	}
	if definition.RecordTypes != nil {
		out.RecordTypes = append([]storage.RecordTypeInfo(nil), definition.RecordTypes...)
		for i := range out.RecordTypes {
			if definition.RecordTypes[i].PicklistDefaults == nil {
				continue
			}
			out.RecordTypes[i].PicklistDefaults = make(map[string]string, len(definition.RecordTypes[i].PicklistDefaults))
			for fieldName, value := range definition.RecordTypes[i].PicklistDefaults {
				out.RecordTypes[i].PicklistDefaults[fieldName] = value
			}
		}
	}
	if definition.Metadata != nil {
		out.Metadata = make(map[string]string, len(definition.Metadata))
		for key, value := range definition.Metadata {
			out.Metadata[key] = value
		}
	}
	return out
}

func cloneFilteredLookupInfo(value storage.FilteredLookupInfo) storage.FilteredLookupInfo {
	value.FilterItems = append([]storage.LookupFilterItem(nil), value.FilterItems...)
	value.ControllingFields = append([]string(nil), value.ControllingFields...)
	return value
}

func clonePicklistSettings(values []storage.PicklistSetting) []storage.PicklistSetting {
	out := append([]storage.PicklistSetting(nil), values...)
	for i := range out {
		out[i].ControllingFieldValues = append([]string(nil), values[i].ControllingFieldValues...)
	}
	return out
}

func (vm *VM) addSObjectFieldMapEntry(fieldsMap *Value, objectName, fieldName string, token Value) {
	for _, alias := range vm.sObjectFieldMapAliases(objectName, fieldName) {
		key := mapKey(String(alias))
		if _, exists := fieldsMap.Coll.GetMap()[key]; !exists {
			fieldsMap.AddMapOrder(key)
		}
		fieldsMap.Coll.GetMap()[key] = token
		fieldsMap.Coll.GetMapKeys()[key] = String(alias)
	}
}

func (vm *VM) addSObjectFieldMapFieldEntry(fieldsMap *Value, objectName string, definition storage.ObjectDefinition, field storage.Field, token Value) {
	vm.addSObjectFieldMapEntry(fieldsMap, objectName, field.APIName, token)
	if field.Type != storage.FieldReference {
		return
	}
	relationshipName := vm.parentRelationshipNameForReferenceField(definition, field)
	if relationshipName == "" || !isCustomFieldOrRelationshipType(relationshipName) {
		return
	}
	vm.addSObjectFieldMapEntry(fieldsMap, objectName, relationshipName, token)
}

// sObjectFieldHasLocalTwin reports whether a namespaced custom field has a
// distinct unqualified field of the same base name on the same object.
func (vm *VM) sObjectFieldHasLocalTwin(objectName, fieldName string) bool {
	if vm == nil || vm.Org == nil || objectName == "" || strings.Count(fieldName, "__") < 2 {
		return false
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return false
	}
	fields := vm.Org.Objects[canonical].Definition.Fields
	stripped := stripAnyNamespaceToken(fieldName)
	if stripped == fieldName {
		return false
	}
	_, local := fields[stripped]
	_, qualified := fields[fieldName]
	return local && qualified
}

func (vm *VM) sObjectFieldMapAliases(objectName, fieldName string) []string {
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			return
		}
		if seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
		if lowered := strings.ToLower(alias); lowered != alias && !seen[lowered] {
			seen[lowered] = true
			aliases = append(aliases, lowered)
		}
	}
	add(fieldName)
	// A packaged field with a same-named subscriber-local twin keeps only its
	// own spellings: the stripped alias belongs to the local field
	// (managed_set_options_standard native rows: getMap holds both keys).
	twin := vm.sObjectFieldHasLocalTwin(objectName, fieldName)
	if strippedField := stripAnyNamespaceToken(fieldName); strippedField != fieldName && !twin {
		add(strippedField)
	}
	if objectName != "" {
		add(objectName + "." + fieldName)
		add(localSchemaName(objectName) + "." + fieldName)
		if strippedField := stripAnyNamespaceToken(fieldName); strippedField != fieldName && !twin {
			add(objectName + "." + strippedField)
			add(localSchemaName(objectName) + "." + strippedField)
			add(stripAnyNamespaceToken(objectName) + "." + strippedField)
		}
	}
	if vm.Org != nil && vm.Org.Namespace != "" {
		add(storage.NamespaceTokenName(vm.Org.Namespace, fieldName))
		add(storage.StripNamespaceToken(vm.Org.Namespace, fieldName))
		if objectName != "" {
			add(storage.NamespaceTokenName(vm.Org.Namespace, objectName) + "." + fieldName)
			add(storage.StripNamespaceToken(vm.Org.Namespace, objectName) + "." + fieldName)
		}
	}
	if objectName != "" {
		add(stripAnyNamespaceToken(objectName) + "." + fieldName)
	}
	return aliases
}

func (vm *VM) describeChildRelationships(name string) []Value {
	var beforeSource bool
	var beforeStamp string
	var beforeGeneration uint64
	if vm != nil && vm.Org != nil && vm.Org.StandardSpreadSourceBacked() {
		beforeSource = true
		beforeStamp = vm.Org.RuntimeSchemaStamp
		beforeGeneration = vm.Org.RuntimeGenerationID()
	}
	completed := vm.materializeLazyStandardSpread()
	completeSource := beforeSource && completed && beforeStamp != "" && beforeStamp == vm.Org.RuntimeSchemaStamp && beforeGeneration != 0 && beforeGeneration == vm.Org.RuntimeGenerationID()
	vm.ensureMetadataCacheGeneration()
	if vm == nil || vm.Org == nil {
		return nil
	}
	target := strings.ToLower(strings.TrimSpace(name))
	if target == "" {
		return nil
	}
	if vm.childRelCache == nil {
		vm.childRelCache = newChildRelationshipCache()
	}
	sourceAPI := vm.currentSourceExecutionPolicy().APIVersion
	cacheKey := target + "\x00" + sourceAPI
	if cached, ok := vm.childRelCache.load(cacheKey); ok {
		return cached
	}
	platformChildren := vm.contentChildRelationships(name)
	storage.VisitVersionedPlatformChildRelationships(name, sourceAPI, func(child string, relation storage.Relationship) {
		platformChildren = append(platformChildren, contentChildRelationship{childObject: child, relationship: relation})
	})
	parent, exists := vm.Org.Objects[name]
	ordinaryLocalParent := exists && strings.HasSuffix(name, "__c") && strings.Count(name, "__") == 1 &&
		!storage.IsCustomSettingDefinition(parent.Definition)
	if ordinaryLocalParent {
		platformChildren = vm.addUnnamedCustomPlatformChildren(platformChildren, name, sourceAPI)
	}
	platformByField := make(map[string]storage.Relationship, len(platformChildren))
	childFieldKey := func(child, field string) string { return strings.ToLower(child) + "\x00" + strings.ToLower(field) }
	for _, child := range platformChildren {
		platformByField[childFieldKey(child.childObject, child.relationship.Field)] = child.relationship
	}
	seenPlatformFields := make(map[string]bool, len(platformChildren))
	childRelationships := make([]Value, 0)
	syntheticParent := hasDescribeParentTarget(syntheticSystemParentRelationsForDefinition(storage.ObjectDefinition{}), name)
	childObjects := vm.describeChildCandidateNames(name, completeSource, syntheticParent)
	for _, childName := range childObjects {
		if eventDefinition := vm.Org.Objects[childName].Definition; storage.IsChangeEventObject(eventDefinition) {
			childRelationships = append(childRelationships, vm.standardChangeEventChildRelationships(name, childName, eventDefinition)...)
			continue
		}
		childDefinition := vm.describePreparedDefinition(childName, vm.Org.Objects[childName].Definition)
		// A definition can only omit synthetic edges from the empty-definition
		// set. Avoid copying and sorting edges when none can reach this parent.
		if !syntheticParent && !hasDescribeParentTarget(childDefinition.Relations, name) {
			continue
		}
		relationships := append([]storage.Relationship(nil), childDefinition.Relations...)
		for _, synthetic := range syntheticSystemParentRelationsForDefinition(childDefinition) {
			// Synthetic audit lookups must not add fields missing from a
			// complete inventory of the child.
			if names, _ := storage.PlainDeveloperApexFieldInventory(childName, sourceAPI); names != nil && !slices.Contains(names, synthetic.Field) {
				continue
			}
			if !standardObjectWithoutOwner(childDefinition, synthetic.Field) {
				relationships = append(relationships, synthetic)
			}
		}
		sort.Slice(relationships, func(i, j int) bool {
			if relationships[i].Field == relationships[j].Field {
				return relationships[i].ChildRelationship < relationships[j].ChildRelationship
			}
			return relationships[i].Field < relationships[j].Field
		})
		for _, relationship := range relationships {
			if !storage.PlatformChildRelationshipAvailableAtVersion(name, childName, relationship.Field, sourceAPI) {
				continue
			}
			// A208/A217: inherited Activity lookups are not separate Task/Event
			// entries in the referenced object's child relationship describe.
			if relationship.InheritedFrom != "" {
				continue
			}
			if relationshipTargetsObject(relationship, name) {
				key := childFieldKey(childName, relationship.Field)
				if platform, ok := platformByField[key]; ok {
					if platform.ChildRelationship != "" {
						relationship = platform
						seenPlatformFields[key] = true
					} else if relationship.ChildRelationship == "" {
						// The supplement supplies the unnamed edge, alongside any
						// explicitly named relationship on the same field.
						continue
					}
				}
				if relationship.ChildRelationship == "" && !vm.capturedTaskAccountChildRelationship(childName, relationship) && canDeriveChildRelationshipName(name, childName, relationship) {
					relationship.ChildRelationship = derivedVMChildRelationshipName(childDefinition, relationship.Field, false)
				}
				if !vm.childDescribeRelationshipVisible(name, childName, relationship, sourceAPI) {
					continue
				}
				childRelationships = append(childRelationships, vm.childRelationshipValue(childName, relationship))
			}
		}
	}
	for _, child := range platformChildren {
		if !seenPlatformFields[childFieldKey(child.childObject, child.relationship.Field)] &&
			vm.childDescribeRelationshipVisible(name, child.childObject, child.relationship, sourceAPI) {
			value := vm.childRelationshipValue(child.childObject, child.relationship)
			if child.relationship.ChildRelationship == "" {
				value.Fields["relationshipName"] = Null
			}
			if child.describeOnly {
				value.Fields["childSObject"].Fields[platformChildDescribeToken] = Bool(true)
				value.Fields["field"].Fields[platformChildDescribeToken] = Bool(true)
			}
			childRelationships = append(childRelationships, value)
		}
	}
	// A catalog event can appear in a field map without an installed
	// change trigger. Its lookups are unnamed children of their targets.
	storage.VisitStandardChildRelationships(name, func(child string, rel storage.Relationship) {
		if rel.ChildRelationship != "" || storage.IsChangeEventObject(vm.Org.Objects[child].Definition) {
			return
		}
		if fields, _ := changeEventInventory(child, sourceAPI); slices.Contains(fields, rel.Field) {
			childRelationships = append(childRelationships, vm.childRelationshipValue(child, rel))
		}
	})
	// The platform supplements above can interleave with project lookups.
	// Custom parent and leaf describe rows visit child type, then field.
	if len(platformChildren) > 0 && ordinaryLocalParent {
		sort.SliceStable(childRelationships, func(i, j int) bool {
			left := childRelationships[i].Fields["field"].Fields
			right := childRelationships[j].Fields["field"].Fields
			if left["object"].Text != right["object"].Text {
				return left["object"].Text < right["object"].Text
			}
			return left["field"].Text < right["field"].Text
		})
	}
	return vm.childRelCache.store(cacheKey, childRelationships)
}

// standardChangeEventChildRelationships lists an installed standard change
// event under parent as the standard describe catalog does, with a null
// relationship name (change_event_describe rows: Account lists
// AccountChangeEvent.ParentId:null). Custom change events are never listed.
func (vm *VM) standardChangeEventChildRelationships(parent, event string, definition storage.ObjectDefinition) []Value {
	if isCustomObjectLikeName(definition.Metadata["parentObject"]) {
		return nil
	}
	var out []Value
	storage.VisitStandardChildRelationships(parent, func(child string, relationship storage.Relationship) {
		if !strings.EqualFold(child, event) {
			return
		}
		field, ok := storage.ResolveFieldName(definition, "", relationship.Field)
		if !ok {
			return
		}
		relationship.Field = definition.Fields[field].APIName
		relationship.ChildRelationship = ""
		value := vm.childRelationshipValue(event, relationship)
		value.Fields["relationshipName"] = Null
		out = append(out, value)
	})
	return out
}

// globalDescribeMapType marks the global describe map. Runtime keeps the mark
// when the map is assigned to a Map<String, Schema.SObjectType> variable, so
// containsKey/get stay case-insensitive and keySet exposes lower-case keys.
const globalDescribeMapType = "Schema.GlobalDescribeMap"

const globalDescribeOmittedObjectPrefix = "__global_describe_omitted_"

func (vm *VM) globalDescribeMapValue() Value {
	raw := vm.schemaGlobalDescribe()
	value := vm.projectStandardAPI68Global(raw)
	value.Runtime = globalDescribeMapType
	value, extended := vm.withNamedApexReferenceGlobalEntries(value)
	value, changeEvents := vm.withChangeEventGlobalEntries(value)
	extended = extended || changeEvents
	if vm.Org == nil || vm.Org.Namespace == "" {
		if projected, applied := vm.withPlainDeveloperTestInventory(value, raw); applied {
			return projected
		}
		value, measured := vm.withPlainGlobalInventory(raw, value)
		if extended || measured {
			vm.fillGlobalDescribeProjectionKeys(&value, vm.currentCallerNamespace())
		}
		if measured {
			return value
		}
		return vm.projectPlainDeveloperGlobalInventory(vm.projectGlobalDescribeObjectAvailability(value))
	}
	// What a caller's namespace changes is another layer over the map, as named
	// references and change events are. VMs of one schema generation share it
	// and detach it before a write. A VM with a map of its own, after a write to
	// the raw app/module map or outside a frozen generation, builds the layer
	// for each call: that map and its tokens stay writable.
	caller := vm.currentCallerNamespace()
	source := value
	build := func() map[string]Value {
		entries := maps.Clone(source.Coll.GetMap())
		for key, token := range source.Coll.GetMap() {
			objectName := token.Fields["object"].Text
			if vm.ownedGlobalDescribeLocalKeyForCaller(mapStoredKey(source, key).Text, objectName, caller) {
				delete(entries, key)
			}
		}
		for name := range vm.Org.Objects {
			if vm.ownedNamespacedCustomGlobalDescribeForCaller(name, caller) {
				event := name[:len(name)-len("__c")] + "__ChangeEvent"
				entries[mapKey(String(strings.ToLower(event)))] = sObjectTypeToken(event)
			}
		}
		return entries
	}
	layer, shared := vm.sharedGlobalDescribeExtension(source.Coll.GetMap(), "namespace", caller, build)
	if !shared {
		layer = build()
	} else if verifyKeptDescribes && !maps.EqualFunc(layer, build(), sameDescribeValue) {
		panic(verificationFault("shared global describe for the namespace " + caller + " differs"))
	}
	value.SetMap(layer)
	value.mapEntriesShared = shared
	value.mapBackingShared = shared
	if !shared || !vm.sharedLayerKeys(&value) {
		vm.fillGlobalDescribeProjectionKeys(&value, caller)
	}
	value.mapBackingShared = true
	return value
}

// An omission projects the final source map, after any version and change
// event extensions. Raw writes and token privatization invalidate the view.
type globalDescribeOmission struct {
	source  map[string]Value
	omitted []string
	entries map[string]Value
	keys    map[string]Value
	order   []string
}

func (vm *VM) globalDescribeDeploymentOrdinals() map[string]int {
	if vm.Org == nil {
		return nil
	}
	return vm.Org.RuntimeGenerationCacheValue("vm:global-describe-deployment-ordinals", func() any {
		ordinals := make(map[string]int)
		for name, object := range vm.Org.Objects {
			key := strings.ToLower(name)
			if schema.TracksCustomObjectDeploymentOrder(key) ||
				(strings.Count(key, "__") == 1 && strings.HasSuffix(key, "__mdt")) {
				ordinals[key] = object.Definition.DeploymentOrdinal
			}
		}
		return ordinals
	}).(map[string]int)
}

// orderGlobalDescribeKeys arranges the local custom keys for keySet().
// Keep other catalog keys in their existing positions.
func orderGlobalDescribeKeys(value Value, keys []string, ordinals map[string]int) {
	if ordinals == nil {
		return
	}
	type deployedKey struct {
		key     string
		ordinal int
	}
	var positions []int
	var objects []deployedKey
	var metadata []string
	for i, key := range keys {
		alias := strings.ToLower(mapStoredKey(value, key).Text)
		ordinal, deployed := ordinals[alias]
		if !deployed {
			continue
		}
		switch {
		case strings.HasSuffix(alias, "__c"):
			positions = append(positions, i)
			objects = append(objects, deployedKey{key, ordinal})
		case strings.HasSuffix(alias, "__mdt"):
			positions = append(positions, i)
			metadata = append(metadata, key)
		}
	}
	sort.SliceStable(objects, func(i, j int) bool {
		return objects[i].ordinal < objects[j].ordinal
	})
	for i, object := range objects {
		keys[positions[i]] = object.key
	}
	for i, key := range metadata {
		keys[positions[len(objects)+i]] = key
	}
}

// projectGlobalDescribeObjectAvailability preserves the raw app/module map
// while applying the observed availability of individual entries.
func (vm *VM) projectGlobalDescribeObjectAvailability(value Value) Value {
	omitted := vm.globalDescribeOmittedObjects()
	if len(omitted) == 0 {
		return value
	}
	memo := vm.globalDescribeOmission
	if memo == nil || !slices.Equal(memo.omitted, omitted) || !sameMapBacking(memo.source, value.Coll.GetMap()) {
		source := value.Coll.GetMap()
		value.SetMap(maps.Clone(source))
		for _, name := range omitted {
			for _, alias := range vm.schemaDescribeMapAliases(name) {
				delete(value.Coll.GetMap(), mapKey(String(alias)))
			}
		}
		fillDescribeMapStoredKeys(&value)
		vm.globalDescribeOmission = &globalDescribeOmission{
			source: source, omitted: omitted, entries: value.Coll.GetMap(),
			keys: value.Coll.GetMapKeys(), order: value.Coll.GetMapOrder(),
		}
	} else {
		value.SetMap(memo.entries)
		value.SetMapKeys(memo.keys)
		value.SetMapOrder(memo.order)
	}
	value.Ref = newValueRef()
	value.mapBackingShared = true
	// The memo owns these entries within this VM. A token edit must reach
	// every alias through this map, including the backing of a retained key set.
	value.mapEntriesShared = false
	value.Fields = make(map[string]Value, len(omitted))
	for _, name := range omitted {
		value.Fields[globalDescribeOmittedObjectPrefix+strings.ToLower(name)] = Bool(true)
	}
	return value
}

func (vm *VM) globalDescribeOmittedObjects() []string {
	var omitted []string
	major, _ := apexversion.Major(vm.featureDescribeVersion("DynamicDataCapture"))
	if major >= 50 && major < 62 && vm.currentCallerNamespace() == "" && vm.Org != nil && vm.dynamicDataCaptureAbsent() {
		// NATIVE g2p_vmcore/org.tsv:desc_anon anonymous 50.0: the global
		// describe of a default org has no DynamicDataCapture before API 62.
		omitted = append(omitted, "DynamicDataCapture")
	}
	if (apexversion.Range{Since: 12, Until: 26}).Allows(vm.capturedHistoricalNetworkAPI()) {
		omitted = append(omitted, "Network")
	}
	if vm.Org.HasFeatureReadOnly("KnowledgeEnabled") {
		// Apex reads articles through the concrete types. Static references
		// have a separate catalog.
		// NATIVE internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbUnDml, N1K13Un 50.0-68.0
		omitted = append(omitted, "KnowledgeArticle", "KnowledgeArticleVersion",
			"KnowledgeArticleVersionHistory", "KnowledgeArticleViewStat", "KnowledgeArticleVoteStat")
	}
	major, _ = apexversion.Major(vm.currentMethod.APIVersion)
	if vm.Org.HasFeatureReadOnly(project.OrdersDisabled) {
		omitted = append(omitted, "Order")
	}
	if major >= 50 && major < 53 && vm.inTopLevelAnonymousSource() &&
		vm.currentCallerNamespace() == "" &&
		vm.isolatedCommerceDescribeEdition() == project.StandardFieldEditionDeveloper && vm.describeAsEnglishUSAdministrator() {
		// b5b9_probe first observes Customer in the Commerce map at API 53.
		omitted = append(omitted, "Customer")
	}
	if major < 50 || major > 68 || vm.testContext == nil || vm.currentClass == "" ||
		vm.currentTrigger || vm.currentCallerNamespace() != "" || vm.Org == nil {
		return omitted
	}
	// The int6 privacyFields and Event.WhatId probes use the default
	// Developer definition and first see this object at API 59.
	if major < 59 && vm.Org.HasFeature(project.PlainDeveloperObjectShape) &&
		!vm.Org.HasFeature("EnableSetPasswordInApi") && !vm.Org.HasFeature("LightningExperience") {
		return append(omitted, "PrivacyRTBFRequest")
	}
	return omitted
}

// typedGlobalDescribeViewType reports whether typeName is the declared type of
// a global describe view, Map<String, Schema.SObjectType>, whose entries a
// typed assignment leaves unchanged.
func typedGlobalDescribeViewType(typeName string) bool {
	keyType, valueType, ok := mapTypeArgs(typeName)
	if !ok || !strings.EqualFold(strings.TrimSpace(keyType), "String") {
		return false
	}
	valueType = strings.TrimPrefix(canonicalRuntimePlatformType(valueType), "Schema.")
	return strings.EqualFold(valueType, "SObjectType")
}

// sharedGlobalDescribeView gives a pristine global result a typed private
// identity without copying its entries. Typed aliases keep their existing
// identity via coerceAssignable; raw app/module maps never use this shortcut.
func (vm *VM) sharedGlobalDescribeView(value Value, typeName string) (Value, bool) {
	if vm == nil || !isGlobalDescribeMap(value) || !strings.EqualFold(value.Type, globalDescribeMapType) || value.Ref == 0 || !value.globalDescribeEntriesCanonical || len(value.Coll.GetMapKeys()) != len(value.Coll.GetMap()) {
		return Value{}, false
	}
	if !value.mapBackingShared {
		entry, ok := vm.globalDescribeCacheEntry(value.Ref)
		if !ok || !sameMapBacking(entry.Coll.GetMap(), value.Coll.GetMap()) {
			return Value{}, false
		}
		entry.mapBackingShared = true
		vm.storeGlobalDescribeCacheEntry(*entry)
	}
	view := value
	view.Ref = newValueRef()
	view.Type = typeName
	view.mapBackingShared = true
	return view, true
}

// globalDescribeCacheEntry finds the raw app/module describe cache by identity.
func (vm *VM) globalDescribeCacheEntry(ref uint64) (*Value, bool) {
	if vm.globalDescribeCache != nil && vm.globalDescribeCache.Ref == ref {
		return vm.globalDescribeCache, true
	}
	for _, entry := range vm.globalDescribeVersionCaches {
		if entry != nil && entry.Ref == ref {
			return entry, true
		}
	}
	return nil, false
}

func (vm *VM) storeGlobalDescribeCacheEntry(entry Value) {
	// A namespaced global result is a per-call projection, even though the
	// baseline retains the raw map's identity. Only raw app/module writes may
	// update that cache. Typed holders already have private identities.
	if isGlobalDescribeMap(entry) && vm.Org != nil && vm.Org.Namespace != "" {
		return
	}
	// A write to a global describe view never reaches a fresh
	// getGlobalDescribe(): chained clear leaves it whole (review_round11
	// gw_chained_clear), as do key-set writes (review_round10 g_gd_remove).
	if isGlobalDescribeMap(entry) {
		return
	}
	if cached, ok := vm.globalDescribeCacheEntry(entry.Ref); ok {
		if cached.globalDescribeEntriesCanonical && !entry.globalDescribeEntriesCanonical &&
			vm.Org != nil && vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
			if vm.plainTestGlobalRawBases == nil {
				vm.plainTestGlobalRawBases = make(map[uint64]map[string]Value)
			}
			vm.plainTestGlobalRawBases[entry.Ref] = cached.Coll.GetMap()
		}
		// The base cache also backs app/module describe. The global-only
		// lookup marker belongs to the returned view, never to that base.
		entry.Runtime = ""
		vm.refreshGlobalDescribeExtensions(cached.Coll.GetMap(), entry.Coll.GetMap())
		vm.globalDescribeOmission = nil

		if !entry.globalDescribeEntriesCanonical {
			if len(entry.Coll.GetMap()) == 0 || cached.Fields[rawGlobalDescribeClearedField].Bool {
				// A later put into this cleared raw map starts from the empty catalog.
				entry.Fields = map[string]Value{rawGlobalDescribeClearedField: Bool(true)}
			}
			vm.plainGlobalProjection = nil
		}
		// The written map and the one that is kept are two: the next write finds
		// what the extensions were made from.
		entry.forkIndex().from = nil
		*cached = keepMapInCache(entry)
		return
	}
}

// Match each extension against the pre-write backing, then refresh it from
// the written map. The first app/module write can detach the raw backing.
func (vm *VM) refreshGlobalDescribeExtensions(previous, source map[string]Value) {
	events := vm.changeEventGlobal
	if named := vm.namedGlobalDescribe; named != nil && sameMapIdentity(named.base, previous) {
		oldExtended := named.extended
		named.base = source
		named.extended = refreshDescribeEntries(source, named.extended, named.baseLen)
		named.shared = false
		if named.extended == nil {
			vm.namedGlobalDescribe = nil
		}
		// The event layer can derive from either the raw or the named map.
		if events != nil && sameMapIdentity(events.base, oldExtended) {
			previous, source = oldExtended, named.extended
		}
	}
	if events != nil && sameMapIdentity(events.base, previous) {
		events.base = source
		events.extended = refreshDescribeEntries(source, events.extended, events.baseLen)
		events.shared = false
		if events.extended == nil {
			vm.changeEventGlobal = nil
		}
	}
}

func refreshDescribeEntries(source, extended map[string]Value, baseLen int) map[string]Value {
	// An insertion or removal requires the layer to recompute its key set.
	if source == nil || len(source) != baseLen {
		return nil
	}
	next := maps.Clone(extended)
	for key, value := range source {
		// Historical change-event projections can omit raw entries.
		if _, present := next[key]; present {
			next[key] = value
		}
	}
	return next
}

// prepareSharedMapMutation detaches shared entries before publishing a map
// write. Reference identity stays unchanged so ordinary alias writeback still
// reaches every alias of this holder. Other typed holders have distinct refs.
func (vm *VM) prepareSharedMapMutation(receiver *Value) {
	if receiver == nil || receiver.Kind != ValueMap {
		return
	}
	_, cached := vm.globalDescribeCacheEntry(receiver.Ref)
	if !receiver.mapBackingShared && !receiver.mapEntriesShared && !cached {
		return
	}
	receiver.SetMap(maps.Clone(receiver.Coll.GetMap()))
	receiver.mapEntriesShared = false
	receiver.SetMapKeys(maps.Clone(receiver.Coll.GetMapKeys()))
	receiver.SetMapOrder(slices.Clone(receiver.Coll.GetMapOrder()))
	receiver.mapBackingShared = false
	receiver.globalDescribeEntriesCanonical = false
	recordFieldMapHolderDetach(*receiver)
}

func mapMutatingMemberName(method string) bool {
	switch canonicalCollectionMemberName("Map", method) {
	case "put", "putAll", "remove", "clear":
		return true
	default:
		return false
	}
}

func isGlobalDescribeMap(value Value) bool {
	return strings.EqualFold(value.Runtime, globalDescribeMapType)
}

// Keep the base alias entries for size(), values() and app/module describes.
func (vm *VM) schemaDescribeMapAliases(name string) []string {
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
		if lowered := strings.ToLower(alias); lowered != alias && !seen[lowered] {
			seen[lowered] = true
			aliases = append(aliases, lowered)
		}
	}
	add(name)
	if vm.ownedNamespacedCustomGlobalDescribe(name) && strings.EqualFold(vm.currentCallerNamespace(), vm.Org.Namespace) {
		return aliases
	}
	if vm.Org != nil && vm.Org.Namespace != "" {
		add(storage.NamespaceTokenName(vm.Org.Namespace, name))
		add(storage.StripNamespaceToken(vm.Org.Namespace, name))
	}
	if !vm.subscriberNamespacedCustomMetadataDescribe(name) {
		add(stripAnyNamespaceToken(name))
	}
	return aliases
}

// In an unmanaged subscriber the global describe key of an installed package's
// object retains the package namespace, for custom metadata types and for
// custom objects alike (global_describe_subscriber_bare_alias). Other describe
// aliases are unchanged.
func (vm *VM) subscriberNamespacedCustomMetadataDescribe(name string) bool {
	if vm.Org == nil || vm.Org.Namespace != "" || vm.currentCallerNamespace() != "" {
		return false
	}
	if _, namespaced := namespaceTokenPrefix(name); !namespaced {
		return false
	}
	_, exists := vm.Org.Objects[name]
	return exists
}

// schemaDescribeLookupAliases are the keys a containsKey/get key may match.
// Native NS360A/NS361A: a key with another namespace prefix names no object,
// so the lookup never strips a foreign prefix.
func (vm *VM) schemaDescribeLookupAliases(key string) []string {
	if vm.ownedGlobalDescribeLocalKey(key, key) {
		return nil
	}
	return vm.schemaDescribeAliases(key)
}

func (vm *VM) schemaDescribeAliases(name string) []string {
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.ToLower(strings.TrimSpace(alias))
		if alias == "" || seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
	}
	add(name)
	if vm.Org != nil && vm.Org.Namespace != "" {
		add(storage.NamespaceTokenName(vm.Org.Namespace, name))
		add(storage.StripNamespaceToken(vm.Org.Namespace, name))
	}
	return aliases
}

// A bare key never names an installed package's object in an unmanaged subscriber:
// containsKey and get both answer false/null (global_describe_subscriber_bare_alias).
func (vm *VM) globalDescribeContainsKeyNamesObject(key, resolved string) bool {
	if _, prefixed := namespaceTokenPrefix(strings.TrimSpace(key)); !prefixed && vm.subscriberNamespacedCustomMetadataDescribe(resolved) {
		return false
	}
	return vm.globalDescribeKeyNamesObject(key, resolved)
}

// globalDescribeKeyNamesObject reports whether a global describe key names the
// resolved object. Object resolution ignores namespaces; native NS360A/NS361A
// do not: zzns3__<name> is not a key of <name>. An unprefixed key and the
// project or caller namespace keep their existing resolution.
func (vm *VM) globalDescribeKeyNamesObject(key, resolved string) bool {
	if vm.ownedGlobalDescribeLocalKey(key, resolved) {
		return false
	}
	keyNamespace, prefixed := namespaceTokenPrefix(strings.TrimSpace(key))
	if !prefixed {
		return true
	}
	if resolvedNamespace, ok := namespaceTokenPrefix(resolved); ok && strings.EqualFold(resolvedNamespace, keyNamespace) {
		return true
	}
	namespaces := []string{vm.currentCallerNamespace()}
	if vm.Org != nil {
		namespaces = append(namespaces, vm.Org.Namespace)
	}
	for _, namespace := range namespaces {
		if strings.EqualFold(strings.TrimSpace(namespace), keyNamespace) {
			return true
		}
	}
	return false
}

// describeAPI68ObjectDefinition adds captured API68 objects only to describe
// entry points. Shared resolution used by DML, SOQL and JSON keeps its existing
// catalog semantics until those routes have their own native evidence.
func (vm *VM) describeAPI68ObjectDefinition(objectName string) (string, storage.ObjectDefinition, bool) {
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return canonical, vm.Org.Objects[canonical].Definition, true
		}
	}
	if strings.EqualFold(objectName, anomalyEvent) && vm.hasSavedAnomalyEvent() {
		definition := storage.ObjectDefinition{
			APIName: anomalyEvent, Label: "Universal Anomaly Event", PluralLabel: "Universal Anomaly Events",
			KeyPrefix: "1f1", Fields: map[string]storage.Field{},
		}
		storage.VisitStandardRESTDescribeFields(anomalyEvent, "67.0", nil, func(name string) {
			if field, found := storage.CapturedApexDescribeField(anomalyEvent, name); found {
				definition.Fields[name] = field
			}
		})
		return anomalyEvent, definition, true
	}
	if definition, ok := vm.standardAPI68ObjectDefinition(objectName); ok {
		return definition.APIName, definition, true
	}
	return vm.describeObjectDefinition(objectName)
}

func (vm *VM) describeObjectDefinition(objectName string) (string, storage.ObjectDefinition, bool) {
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return canonical, vm.Org.Objects[canonical].Definition, true
		}
	}
	if definition, ok := storage.StandardObjectDefinition(objectName); ok {
		return definition.APIName, definition, true
	}
	if vm.hasCapturedAnalyticsTaskStatusEvent(objectName) {
		return analyticsTaskStatusEvent, storage.ObjectDefinition{
			APIName:   analyticsTaskStatusEvent,
			KeyPrefix: "1JX",
			Fields: map[string]storage.Field{
				"EventUuid": {APIName: "EventUuid", Type: storage.FieldString},
			},
		}, true
	}
	if vm.outboundTemplateStockRowType(objectName) {
		return storage.OutboundTemplateViewName, storage.OutboundTemplateViewDefinition(), true
	}
	if canonical, ok := vm.namedApexReferenceObjectName(objectName); ok {
		definition, _ := storage.NamedApexReferenceObjectDefinition(canonical)
		return canonical, definition, true
	}
	if event, ok := standardChangeEventName(objectName); ok {
		return event, storage.ObjectDefinition{APIName: event, Label: changeEventLabel(event[:len(event)-len("ChangeEvent")], false)}, true
	}
	if event, label, ok := vm.listedChangeEventDefinition(objectName); ok {
		return event, storage.ObjectDefinition{APIName: event, Label: label}, true
	}
	if vm.Org != nil && hasSuffixFold(objectName, "__ChangeEvent") {
		base := objectName[:len(objectName)-len("__ChangeEvent")] + "__c"
		if canonical, ok := vm.resolveObjectName(base); ok && vm.ownedNamespacedCustomGlobalDescribe(canonical) {
			event := canonical[:len(canonical)-len("__c")] + "__ChangeEvent"
			if strings.EqualFold(event, objectName) {
				return event, storage.ObjectDefinition{APIName: event, Label: changeEventLabel(vm.Org.Objects[canonical].Definition.Label, true)}, true
			}
		}
	}
	switch {
	case strings.EqualFold(objectName, "SObject"):
		return "SObject", storage.ObjectDefinition{APIName: "SObject", Label: "SObject", PluralLabel: "SObjects"}, true
	case strings.EqualFold(objectName, "AggregateResult"):
		return "AggregateResult", storage.ObjectDefinition{APIName: "AggregateResult", Label: "Aggregate Result", PluralLabel: "Aggregate Result"}, true
	case isCustomObjectLikeName(objectName):
		if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" {
			if namespaced := storage.NamespaceTokenName(namespace, objectName); namespaced != objectName {
				return namespaced, storage.ObjectDefinition{
					APIName:     namespaced,
					Label:       namespaced,
					PluralLabel: namespaced,
					Fields:      map[string]storage.Field{},
				}, true
			}
		}
		return objectName, storage.ObjectDefinition{
			APIName:     objectName,
			Label:       objectName,
			PluralLabel: objectName,
			Fields:      map[string]storage.Field{},
		}, true
	default:
		return "", storage.ObjectDefinition{}, false
	}
}

func appendMissingRecordTypes(recordTypes []storage.RecordTypeInfo, extra []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	for _, candidate := range extra {
		found := false
		for _, existing := range recordTypes {
			if candidate.ID != "" && existing.ID == candidate.ID {
				found = true
				break
			}
			if candidate.DeveloperName != "" && strings.EqualFold(existing.DeveloperName, candidate.DeveloperName) {
				found = true
				break
			}
			if recordTypeName(candidate) != "" && strings.EqualFold(recordTypeName(existing), recordTypeName(candidate)) {
				found = true
				break
			}
		}
		if !found {
			recordTypes = append(recordTypes, candidate)
		}
	}
	return recordTypes
}

func recordTypeName(recordType storage.RecordTypeInfo) string {
	if recordType.Name != "" {
		return recordType.Name
	}
	return recordType.DeveloperName
}

func defaultRecordTypeID(definition storage.ObjectDefinition) storage.ID {
	for _, recordType := range definition.RecordTypes {
		if recordType.Default && (recordType.Available || recordType.Active) && recordType.ID != "" {
			return recordType.ID
		}
	}
	var fallback storage.ID
	for _, recordType := range definition.RecordTypes {
		if recordType.Available || recordType.Active {
			if recordType.ID != "" {
				if fallback != "" {
					return ""
				}
				fallback = recordType.ID
			}
		}
	}
	if fallback != "" {
		return fallback
	}
	for _, recordType := range definition.RecordTypes {
		if recordType.ID == "" {
			continue
		}
		if fallback != "" {
			return ""
		}
		fallback = recordType.ID
	}
	return ""
}

func (vm *VM) defaultValueForNewSObjectField(definition storage.ObjectDefinition, record Value, field storage.Field, loadDefaults bool) (storage.Value, bool) {
	if vm != nil {
		if value, ok := storage.CurrencyDefaultForField(vm.Org, storage.ID(vm.currentUserID()), field); ok {
			return value, true
		}
	}
	if vm == nil || vm.Org == nil {
		return storage.DefaultValueForField(field)
	}
	if loadDefaults {
		if value, ok := dml.EvaluateFieldDefaultGlobal(vm.Org, field, vm.currentUserID); ok {
			return value, true
		}
	}
	if !defaultValueReadsRecord(definition, field) {
		return storage.DefaultValueForField(field)
	}
	return vm.defaultValueFromRecord(definition, record, field, loadDefaults)
}

// defaultValueReadsRecord reports a default that can depend on the record: a
// formula, the name of a record type, or a picklist default of a record type.
// Any other is the text of the field. The record is converted only for the
// first kind, since a new record asks for the default of every field it has.
func defaultValueReadsRecord(definition storage.ObjectDefinition, field storage.Field) bool {
	if len(definition.RecordTypes) != 0 && (field.Type == storage.FieldPicklist || field.Type == storage.FieldMultiPicklist) {
		return true
	}
	return strings.ContainsAny(field.DefaultValue, "$()+-*/&<>=")
}

func (vm *VM) defaultValueFromRecord(definition storage.ObjectDefinition, record Value, field storage.Field, loadDefaults bool) (storage.Value, bool) {
	stored, err := vm.recordFromValue(&record)
	if err != nil {
		return storage.DefaultValueForField(field)
	}
	rawDefault := strings.TrimSpace(field.DefaultValue)
	if rawDefault != "" && (strings.Contains(rawDefault, "$RecordType") || strings.ContainsAny(rawDefault, "()+-*/&<>=")) {
		defaultOptions := vm.formulaEvaluationOptions()
		defaultOptions.LineFeedBR = true
		defaultOptions.DefaultValueFormula = loadDefaults
		if value, _, ok := dml.EvaluateRecordFormulaValueInOrgWithOptions(rawDefault, field, vm.Org, definition, stored, defaultOptions); ok {
			if rawRecordTypeDefaultStorageValue(value, field) {
				return storage.Value{}, false
			}
			if loadDefaults && field.Type == storage.FieldDecimal && field.Scale > 0 && (value.Kind == storage.ValueDecimal || value.Kind == storage.ValueInteger) {
				// A loaded numeric formula default carries the field's declared scale.
				text := value.Decimal
				if value.Kind == storage.ValueInteger {
					text = strconv.FormatInt(value.Integer, 10)
				}
				if number, ok := new(big.Rat).SetString(text); ok {
					value = storage.DecimalValue(number.FloatString(field.Scale))
				}
			}
			return value, true
		}
	}
	if value, ok := storage.DefaultValueForRecordField(definition, stored, field); ok {
		if rawRecordTypeDefaultStorageValue(value, field) {
			return storage.Value{}, false
		}
		return value, true
	}
	value, ok := storage.DefaultValueForField(field)
	if ok && rawRecordTypeDefaultStorageValue(value, field) {
		return storage.Value{}, false
	}
	return value, ok
}

func isNameFieldDescribe(field storage.Field) bool {
	if strings.EqualFold(field.APIName, "Name") {
		return true
	}
	// Salesforce activities use Subject as their name field. Event.Subject and
	// Task.Subject are the standard COMBOBOX fields; Case.Subject and other
	// ordinary text fields with the same API name are not name fields.
	return strings.EqualFold(field.APIName, "Subject") && strings.EqualFold(field.DisplayType, "COMBOBOX")
}

// isCustomAddressComponent reports a generated component of a custom Address
// field; native describe marks those components custom.
func isCustomAddressComponent(definition storage.ObjectDefinition, field storage.Field) bool {
	if _, ok := storage.CustomAddressComponentKey(field.CompoundFieldName, field.APIName); !ok {
		return false
	}
	compound, ok := definition.Fields[field.CompoundFieldName]
	return ok && compound.Type == storage.FieldAddress
}

func isCustomSchemaName(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, "__c") || strings.HasSuffix(name, "__pc") || strings.HasSuffix(name, "__pr")
}

func compoundFieldNameValue(fieldName string) Value {
	fieldName = strings.TrimSpace(fieldName)
	for _, suffix := range []string{"GeocodeAccuracy", "PostalCode", "CountryCode", "StateCode", "Longitude", "Latitude", "Street", "Country", "State", "City"} {
		if !strings.HasSuffix(fieldName, suffix) || len(fieldName) == len(suffix) {
			continue
		}
		return String(strings.TrimSuffix(fieldName, suffix) + "Address")
	}
	return Null
}

func describeCompoundFieldNameValue(field storage.Field) Value {
	if field.CompoundFieldName != "" {
		return String(field.CompoundFieldName)
	}
	return compoundFieldNameValue(field.APIName)
}

func localSchemaName(name string) string {
	parts := strings.Split(name, "__")
	if len(parts) > 2 {
		return strings.Join(parts[1:], "__")
	}
	return name
}

func (vm *VM) localSchemaName(name string) string {
	namespace := ""
	if vm != nil {
		namespace = strings.TrimSpace(vm.currentExecutionNamespace())
		if namespace == "" {
			namespace = strings.TrimSpace(vm.OrgNamespace())
		}
	}
	return storage.StripNamespaceToken(namespace, name)
}

func methodDescribeBoolField(method string) string {
	if strings.HasPrefix(method, "is") && len(method) > 2 {
		name := method[2:]
		return strings.ToLower(name[:1]) + name[1:]
	}
	if strings.HasPrefix(method, "get") && len(method) > 3 {
		name := method[3:]
		return strings.ToLower(name[:1]) + name[1:]
	}
	return method
}

func methodDescribeStringField(method string) string {
	return methodDescribeBoolField(method)
}

func describeTextOrNull(text string) Value {
	if text == "" {
		return Null
	}
	return String(text)
}

func describeMetadataStringValue(metadata map[string]string, key string) Value {
	if value := strings.TrimSpace(metadata[key]); value != "" {
		return String(value)
	}
	return Null
}

func describeMetadataBoolValue(metadata map[string]string, key string, fallback bool) Value {
	value := strings.TrimSpace(metadata[key])
	if value == "" {
		return Bool(fallback)
	}
	if parsed, err := strconv.ParseBool(value); err == nil {
		return Bool(parsed)
	}
	return Bool(fallback)
}

func describeFieldLength(field storage.Field) int {
	// A declared auto number describes 30 characters, also a record name whose
	// metadata says 80. Only a captured standard column is longer.
	if field.AutoNumber && field.Length <= 80 {
		return 30
	}
	if field.Length > 0 {
		return field.Length
	}
	if strings.TrimSpace(field.Formula) != "" && strings.EqualFold(field.DisplayType, "STRING") {
		return 1300
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "EMAIL":
		return 80
	case "URL":
		return 255
	case "TEXTAREA", "LONGTEXTAREA", "RICHTEXTAREA":
		return 255
	}
	switch field.Type {
	case storage.FieldString, storage.FieldPicklist:
		return 255
	case storage.FieldMultiPicklist:
		return 4099
	case storage.FieldReference, storage.FieldID:
		return 18
	default:
		return 0
	}
}

func describeFieldPrecision(field storage.Field) int {
	if field.Precision > 0 {
		return field.Precision
	}
	switch field.Type {
	case storage.FieldDecimal:
		return 18
	default:
		return 0
	}
}

func describeFieldDigits(field storage.Field) int {
	if field.Type == storage.FieldInteger {
		if field.Digits > 0 {
			return field.Digits
		}
		return describeFieldPrecision(field)
	}
	return 0
}

// A FieldSet's member list is mutable through repeated getFields calls (R220).
// Copy it when exposing a field set, so a cached describe remains immutable.
func privateDescribeFieldSet(value Value) Value {
	if value.Kind != ValueObject || value.Type != "Schema.FieldSet" {
		return value
	}
	out := value
	out.Ref = newValueRef()
	out.Fields = make(map[string]Value, len(value.Fields))
	for name, field := range value.Fields {
		out.Fields[name] = field
	}
	out.Fields["fields"] = privateDescribeCollection(value.Fields["fields"])
	return out
}

func privateDescribeFieldSetMap(value Value) Value {
	out := privateDescribeCollection(value)
	out.Fields = make(map[string]Value, len(value.Fields)+1)
	for name, field := range value.Fields {
		out.Fields[name] = field
	}
	out.Fields["__caseInsensitiveStringKeys"] = Bool(true)
	out.Fields["__collection_readonly"] = Bool(true)
	byRef := map[uint64]Value{}
	for key, fieldSet := range out.Coll.GetMap() {
		name, ok := fieldSetMapQualifiedName(fieldSet)
		if !ok {
			delete(out.Coll.GetMap(), key)
			delete(out.Coll.GetMapKeys(), key)
			continue
		}
		storedKey := mapStoredKey(out, key)
		if storedKey.Kind != ValueString || !strings.EqualFold(storedKey.Text, name) {
			delete(out.Coll.GetMap(), key)
			delete(out.Coll.GetMapKeys(), key)
			continue
		}
		private, ok := byRef[fieldSet.Ref]
		if !ok {
			private = privateDescribeFieldSet(fieldSet)
			byRef[fieldSet.Ref] = private
		}
		out.Coll.GetMap()[key] = private
	}
	return out
}

func describeFieldByteLength(field storage.Field) int {
	length := describeFieldLength(field)
	if length == 0 {
		return 0
	}
	switch field.Type {
	case storage.FieldReference, storage.FieldID, storage.FieldMultiPicklist:
		return length
	default:
		return length * 3
	}
}

func describeFieldScale(field storage.Field) int {
	if field.Scale > 0 || field.Precision > 0 {
		return field.Scale
	}
	if field.Type != storage.FieldDecimal {
		return 0
	}
	switch strings.ToUpper(field.DisplayType) {
	case "CURRENCY", "PERCENT":
		return 2
	default:
		return 0
	}
}

func describeFieldIsHTMLFormatted(field storage.Field) bool {
	return strings.EqualFold(field.DisplayType, "RICHTEXTAREA") || strings.EqualFold(string(field.Type), "RICHTEXTAREA") ||
		dml.FormulaHasHTMLFunction(field.Formula)
}

func describeFieldCalculated(field storage.Field) bool {
	return field.Type == storage.FieldCalculated || strings.TrimSpace(field.Formula) != ""
}

func describeFieldNillable(field storage.Field) bool {
	return !field.Required && !field.AutoNumber && field.Type != storage.FieldBoolean
}

func describeFieldDefaultedOnCreate(field storage.Field) bool {
	return field.AutoNumber || field.DefaultValue != ""
}

func describeFieldIsLongText(field storage.Field) bool {
	displayType := strings.ToUpper(strings.TrimSpace(field.DisplayType))
	return (displayType == "TEXTAREA" || displayType == "LONGTEXTAREA" || displayType == "RICHTEXTAREA") && describeFieldLength(field) > 255
}

func describeFieldFilterable(field storage.Field) bool {
	return !describeFieldIsLongText(field)
}

func describeFieldGroupable(field storage.Field) bool {
	if field.AutoNumber || describeFieldCalculated(field) || describeFieldIsLongText(field) {
		return false
	}
	switch field.Type {
	case storage.FieldDecimal, storage.FieldDateTime, storage.FieldMultiPicklist:
		return false
	default:
		return true
	}
}

func describeFieldAggregatable(field storage.Field) bool {
	if field.Type == storage.FieldBoolean || field.Type == storage.FieldMultiPicklist || field.Type == storage.FieldTime || describeFieldIsLongText(field) {
		return false
	}
	return true
}

func describeFieldSortable(field storage.Field) bool {
	displayType := field.DisplayType
	if displayType == "" {
		displayType = string(field.Type)
	}
	switch strings.ToUpper(displayType) {
	case "MULTIPICKLIST", "ENCRYPTEDSTRING", "BASE64", "BLOB", "ADDRESS", "LOCATION":
		return false
	case "TEXTAREA", "LONGTEXTAREA", "RICHTEXTAREA":
		return describeFieldLength(field) <= 255
	default:
		return true
	}
}

func (vm *VM) filteredLookupInfoValue(definition storage.ObjectDefinition, lookupField storage.Field, info storage.FilteredLookupInfo) Value {
	controllingFields := make([]string, 0, len(info.ControllingFields))
	for _, field := range info.ControllingFields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		_, fieldExists := storage.ResolveFieldName(definition, "", field)
		if !fieldExists && strings.Contains(field, ".") && vm.lookupFilterTargetAvailable(lookupField) {
			_, _, fieldExists = vm.resolveRelationshipFieldPath(definition, field)
		}
		if fieldExists {
			controllingFields = append(controllingFields, field)
		}
	}
	if len(controllingFields) == 0 && !info.OptionalFilter {
		return Null
	}
	value := Object("Schema.FilteredLookupInfo")
	fields := typedList("List<String>")
	fields.SetList(make([]Value, 0, len(controllingFields)))
	for _, field := range controllingFields {
		fields.SetList(append(fields.Coll.GetList(), String(field)))
	}
	value.Fields["controllingFields"] = fields
	value.Fields["dependent"] = Bool(info.Dependent && len(controllingFields) > 0)
	value.Fields["optionalFilter"] = Bool(info.OptionalFilter)
	return value
}

func (vm *VM) lookupFilterTargetAvailable(field storage.Field) bool {
	if vm == nil || vm.Org == nil || len(field.ReferenceTo) == 0 {
		return false
	}
	for _, target := range field.ReferenceTo {
		if _, ok := vm.resolveObjectName(target); ok {
			return true
		}
	}
	return false
}

func isCustomObjectLikeName(name string) bool {
	return hasLowerSuffix(name, "__b") || hasLowerSuffix(name, "__c") || hasLowerSuffix(name, "__e") || hasLowerSuffix(name, "__mdt") || hasLowerSuffix(name, "__share")
}

func isCustomFieldOrRelationshipType(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, "__c") || strings.HasSuffix(name, "__r")
}

func hasDescribeParentTarget(edges []storage.Relationship, parent string) bool {
	for i := range edges {
		if relationshipTargetsObject(edges[i], parent) {
			return true
		}
	}
	return false
}

func relationshipTargetsObject(relationship storage.Relationship, objectName string) bool {
	if match, prepared := relationship.PreparedParentObjectMatch(objectName); prepared {
		return match
	}
	objectName = strings.TrimSpace(objectName)
	if objectName == "" {
		return false
	}
	objectHasNamespaceToken := strings.Contains(objectName, "__")
	var objectAnyNamespace string
	var objectStandardNamespace string
	for _, parent := range relationship.ParentObjects {
		parent = strings.TrimSpace(parent)
		if parent == "" {
			continue
		}
		if strings.EqualFold(parent, objectName) {
			return true
		}
		if !objectHasNamespaceToken && !strings.Contains(parent, "__") {
			continue
		}
		if objectAnyNamespace == "" {
			objectAnyNamespace = stripAnyNamespaceToken(objectName)
		}
		if strings.EqualFold(stripAnyNamespaceToken(parent), objectAnyNamespace) {
			return true
		}
		if objectStandardNamespace == "" {
			objectStandardNamespace = stripStandardObjectNamespaceToken(objectName)
		}
		if strings.EqualFold(stripStandardObjectNamespaceToken(parent), objectStandardNamespace) {
			return true
		}
	}
	return false
}

func stripStandardObjectNamespaceToken(name string) string {
	first := strings.Index(name, "__")
	if first <= 0 || first+2 >= len(name) {
		return name
	}
	rest := name[first+2:]
	if strings.Contains(rest, "__") {
		return stripAnyNamespaceToken(name)
	}
	if isCustomAPISuffix(rest) {
		return name
	}
	return rest
}

func isCustomAPISuffix(name string) bool {
	switch strings.ToLower(name) {
	case "c", "r", "mdt", "e", "b", "x", "kav", "ka":
		return true
	default:
		return false
	}
}

func (vm *VM) childRelationshipValue(childObject string, relationship storage.Relationship) Value {
	value := Object("Schema.ChildRelationship")
	relationshipName := relationship.ChildRelationship
	if vm != nil && vm.Org != nil {
		relationshipName = describeChildRelationshipName(vm.Org.Namespace, childObject, relationshipName)
	}
	value.Fields["relationshipName"] = String(relationshipName)
	if relationshipName == "" || vm.capturedTaskAccountChildRelationship(childObject, relationship) {
		value.Fields["relationshipName"] = Null
	}
	value.Fields["field"] = sObjectFieldToken(childObject, relationship.Field)
	value.Fields["childSObject"] = sObjectTypeToken(childObject)
	value.Fields["cascadeDelete"] = Bool(relationship.CascadeDelete)
	value.Fields["restrictedDelete"] = Bool(relationship.RestrictedDelete)
	value.Fields["deprecatedAndHidden"] = Bool(relationship.DeprecatedAndHidden)
	junctionNames := make([]Value, 0, len(relationship.JunctionIDListNames))
	for _, name := range relationship.JunctionIDListNames {
		if strings.TrimSpace(name) != "" {
			junctionNames = append(junctionNames, String(name))
		}
	}
	junctionNameList := typedList("List<String>")
	junctionNameList.SetList(junctionNames)
	value.Fields["junctionIdListNames"] = junctionNameList
	junctionTargets := make([]Value, 0, len(relationship.JunctionReferenceTo))
	for _, target := range relationship.JunctionReferenceTo {
		if strings.TrimSpace(target) != "" {
			junctionTargets = append(junctionTargets, sObjectTypeToken(target))
		}
	}
	junctionTargetList := typedList("List<Schema.SObjectType>")
	junctionTargetList.SetList(junctionTargets)
	value.Fields["junctionReferenceTo"] = junctionTargetList
	return value
}

func describeChildRelationshipName(namespace, childObject, relationshipName string) string {
	name := strings.TrimSpace(relationshipName)
	if name == "" {
		return name
	}
	if strings.EqualFold(name, "Shares") && hasSuffixFold(childObject, "__Share") {
		return "Shares"
	}
	if isCustomObjectLikeName(storage.StripNamespaceToken(namespace, childObject)) && !hasSuffixFold(name, "__r") {
		name += "__r"
	}
	return storage.NamespaceTokenName(namespace, name)
}

func syntheticSystemParentRelationsForDefinition(definition storage.ObjectDefinition) []storage.Relationship {
	fields := []string{"CreatedById", "LastModifiedById", "OwnerId"}
	relations := make([]storage.Relationship, 0, len(fields))
	for _, fieldName := range fields {
		if hasRelationForField(definition.Relations, fieldName) {
			continue
		}
		field, ok := syntheticSObjectSystemField(fieldName)
		if !ok || len(field.ReferenceTo) == 0 {
			continue
		}
		relations = append(relations, storage.Relationship{
			Field:              field.APIName,
			ParentObjects:      append([]string(nil), field.ReferenceTo...),
			ParentRelationship: field.RelationshipName,
		})
	}
	return relations
}

func canDeriveChildRelationshipName(parentObject, childObject string, relationship storage.Relationship) bool {
	if sameSObjectName(parentObject, childObject) {
		return false
	}
	return !strings.EqualFold(relationship.Field, "CreatedById") &&
		!strings.EqualFold(relationship.Field, "LastModifiedById") &&
		!strings.EqualFold(relationship.Field, "OwnerId")
}

func sameSObjectName(a, b string) bool {
	return strings.EqualFold(a, b) ||
		strings.EqualFold(stripAnyNamespaceToken(a), stripAnyNamespaceToken(b)) ||
		strings.EqualFold(stripStandardObjectNamespaceToken(a), stripStandardObjectNamespaceToken(b))
}

// standardObjectWithoutOwner reports an owner lookup that a standard object,
// such as User, does not have.
// NATIVE internal/apextest/testdata/conformance/unnamed_child_relationship/org.tsv UchNamedUserTest.listed
func standardObjectWithoutOwner(definition storage.ObjectDefinition, field string) bool {
	if field != "OwnerId" || storage.IsOwnerBackedObject(definition.APIName) {
		return false
	}
	if _, standard := storage.ResolveKnownStandardObjectName(definition.APIName); !standard {
		return false
	}
	_, declared := definition.Fields["OwnerId"]
	return !declared
}

func hasRelationForField(relations []storage.Relationship, fieldName string) bool {
	for _, relation := range relations {
		if strings.EqualFold(relation.Field, fieldName) {
			return true
		}
	}
	return false
}

func (vm *VM) fieldSetMapValue(objectName string, definition storage.ObjectDefinition) Value {
	fieldSets := Object("Schema.SObjectTypeFieldSets")
	m := Map()
	m.Type = "Map<String,Schema.FieldSet>"
	m.Runtime = fieldSetMapRuntime
	if vm.Org == nil {
		fieldSets.Fields["map"] = m
		return fieldSets
	}
	for _, fieldSet := range vm.Org.Metadata.FieldSets {
		namespace := fieldSetNamespace(vm.Org.Namespace, fieldSet)
		if !metadataObjectNameMatches(namespace, objectName, fieldSet.ObjectName) {
			continue
		}
		value := vm.fieldSetValue(objectName, definition, fieldSet)
		for _, alias := range fieldSetMapAliases(namespace, fieldSet.Name) {
			m.Coll.GetMap()[mapKey(String(alias))] = value
		}
	}
	fieldSets.Fields["map"] = m
	return fieldSets
}

func fieldSetMapAliases(namespace, name string) []string {
	seen := map[string]bool{}
	var aliases []string
	add := func(alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || seen[alias] {
			return
		}
		seen[alias] = true
		aliases = append(aliases, alias)
		if lower := strings.ToLower(alias); lower != alias && !seen[lower] {
			seen[lower] = true
			aliases = append(aliases, lower)
		}
	}
	add(name)
	if namespace != "" && !hasPrefixFold(name, namespace+"__") {
		add(namespace + "__" + name)
	}
	if namespace != "" {
		add(storage.StripNamespaceToken(namespace, name))
	}
	add(stripAnyNamespaceToken(name))
	return aliases
}

func (vm *VM) fieldSetValue(objectName string, definition storage.ObjectDefinition, fieldSet storage.FieldSetMetadata) Value {
	value := Object("Schema.FieldSet")
	defaultNamespace := ""
	if vm != nil && vm.Org != nil {
		defaultNamespace = vm.Org.Namespace
	}
	namespace, localName := fieldSetNamespaceAndLocalName(fieldSetNamespace(defaultNamespace, fieldSet), fieldSet.Name)
	value.Fields["name"] = String(localName)
	if namespace == "" {
		value.Fields["namespace"] = Null
	} else {
		value.Fields["namespace"] = String(namespace)
	}
	if description := strings.TrimSpace(fieldSet.Description); description == "" {
		value.Fields["description"] = Null
	} else {
		value.Fields["description"] = String(description)
	}
	value.Fields["sObjectType"] = sObjectTypeToken(objectName)
	label := fieldSet.Label
	if label == "" {
		label = localName
	}
	value.Fields["label"] = String(label)
	members := make([]Value, 0, len(fieldSet.Fields))
	for _, member := range fieldSet.Fields {
		members = append(members, vm.fieldSetMemberValue(objectName, definition, member))
	}
	value.Fields["fields"] = List(members...)
	return value
}

func fieldSetNamespace(defaultNamespace string, fieldSet storage.FieldSetMetadata) string {
	if namespace := strings.TrimSpace(fieldSet.Namespace); namespace != "" {
		return namespace
	}
	return strings.TrimSpace(defaultNamespace)
}

func fieldSetNamespaceAndLocalName(defaultNamespace, name string) (string, string) {
	name = strings.TrimSpace(name)
	namespace := strings.TrimSpace(defaultNamespace)
	if namespace != "" {
		prefix := namespace + "__"
		if len(name) > len(prefix) && strings.EqualFold(name[:len(prefix)], prefix) {
			return namespace, name[len(prefix):]
		}
		return namespace, name
	}
	if idx := strings.Index(name, "__"); idx > 0 && idx+2 < len(name) {
		return name[:idx], name[idx+2:]
	}
	return namespace, name
}

func (vm *VM) fieldSetMemberValue(objectName string, definition storage.ObjectDefinition, member storage.FieldSetMemberMetadata) Value {
	value := Object("Schema.FieldSetMember")
	value.Fields["fieldPath"] = String(member.Field)
	value.Fields["required"] = Bool(member.Required)
	value.Fields["dbRequired"] = Bool(member.Required)
	label := member.Field
	displayType := String("STRING")
	if fieldName, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, member.Field); ok {
		field := definition.Fields[fieldName]
		value.Fields["fieldPath"] = String(vm.describeFieldName(field.APIName))
		if field.Label != "" {
			label = field.Label
		} else if field.APIName != "" {
			label = field.APIName
		}
		display := field.DisplayType
		if display == "" {
			display = string(field.Type)
		}
		displayType = schemaDisplayTypeValue(display)
		value.Fields["dbRequired"] = Bool(field.Required)
		if fieldSetMemberDBRequired(objectName, field.APIName) {
			value.Fields["dbRequired"] = Bool(true)
		}
		value.Fields["sObjectField"] = vm.sObjectFieldTokenFromField(objectName, field)
	} else if relatedObjectName, field, path, ok := vm.resolveQualifiedRelationshipFieldPath(definition, member.Field); ok {
		value.Fields["fieldPath"] = String(path)
		if field.Label != "" {
			label = field.Label
		} else if field.APIName != "" {
			label = field.APIName
		}
		display := field.DisplayType
		if display == "" {
			display = string(field.Type)
		}
		displayType = schemaDisplayTypeValue(display)
		value.Fields["dbRequired"] = Bool(field.Required)
		if fieldSetMemberDBRequired(relatedObjectName, field.APIName) {
			value.Fields["dbRequired"] = Bool(true)
		}
		value.Fields["sObjectField"] = vm.sObjectFieldTokenFromField(relatedObjectName, field)
	} else {
		value.Fields["sObjectField"] = Value{Kind: ValueNull, Type: "Schema.SObjectField"}
	}
	value.Fields["label"] = String(label)
	value.Fields["type"] = displayType
	return value
}

func (vm *VM) resolveRelationshipFieldPath(definition storage.ObjectDefinition, fieldPath string) (string, storage.Field, bool) {
	objectName, field, _, ok := vm.resolveQualifiedRelationshipFieldPath(definition, fieldPath)
	return objectName, field, ok
}

func (vm *VM) resolveQualifiedRelationshipFieldPath(definition storage.ObjectDefinition, fieldPath string) (string, storage.Field, string, bool) {
	parts := strings.Split(strings.TrimSpace(fieldPath), ".")
	if len(parts) < 2 {
		return "", storage.Field{}, "", false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	currentDefinition := definition
	currentObjectName := definition.APIName
	for i, part := range parts[:len(parts)-1] {
		fieldName, ok := resolveRelationshipFieldName(currentDefinition, namespace, part)
		if !ok {
			return "", storage.Field{}, "", false
		}
		field := currentDefinition.Fields[fieldName]
		parts[i] = field.RelationshipName
		if name := vm.describeFieldName(field.APIName); hasSuffixFold(name, "__c") {
			parts[i] = name[:len(name)-len("__c")] + "__r"
		}
		if len(field.ReferenceTo) == 0 {
			return "", storage.Field{}, "", false
		}
		currentObjectName = field.ReferenceTo[0]
		resolvedObjectName, resolvedDefinition, ok := vm.describeObjectDefinition(currentObjectName)
		if !ok {
			return "", storage.Field{}, "", false
		}
		currentObjectName = resolvedObjectName
		currentDefinition = resolvedDefinition
		if i == len(parts)-2 {
			break
		}
	}
	leafName, ok := storage.ResolveFieldName(currentDefinition, namespace, parts[len(parts)-1])
	if !ok {
		return "", storage.Field{}, "", false
	}
	field := currentDefinition.Fields[leafName]
	parts[len(parts)-1] = vm.describeFieldName(field.APIName)
	return currentObjectName, field, strings.Join(parts, "."), true
}

func resolveRelationshipFieldName(definition storage.ObjectDefinition, namespace, relationshipName string) (string, bool) {
	for fieldName, field := range definition.Fields {
		if field.RelationshipName == "" {
			continue
		}
		if metadataObjectNameMatches(namespace, field.RelationshipName, relationshipName) {
			return fieldName, true
		}
	}
	return "", false
}

func metadataObjectNameMatches(namespace, canonical, candidate string) bool {
	if candidate == "" {
		return false
	}
	if strings.EqualFold(canonical, candidate) {
		return true
	}
	if namespace == "" {
		return false
	}
	strippedCanonical := storage.StripNamespaceToken(namespace, canonical)
	strippedCandidate := storage.StripNamespaceToken(namespace, candidate)
	return strings.EqualFold(strippedCanonical, strippedCandidate)
}

func (vm *VM) describeRecordTypeDefinitions(object string, recordTypes []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	return vm.recordTypesForCurrentUser(object, describeRecordTypesWithMaster(recordTypes))
}

func (vm *VM) recordTypesForCurrentUser(object string, recordTypes []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	if vm.Org != nil && !vm.scratchUngrantedDescribeApply() {
		if name, ok := vm.resolveObjectName(object); ok {
			recordTypes = dml.WithoutScratchUngrantedRecordTypeInfos(vm.Org.Objects[name].Definition.Metadata[dml.ScratchUngrantedRecordTypesKey], recordTypes)
		}
	}
	recordTypes = vm.recordTypesForProfile(object, recordTypes)
	if vm.Org == nil || !slices.ContainsFunc(recordTypes, func(rt storage.RecordTypeInfo) bool { return rt.Active && rt.Unavailable }) {
		return recordTypes
	}
	copied := false
	metadata := vm.Org.Objects["PermissionSet"].Definition.Metadata
	for _, set := range vm.CurrentUserActivePermissionSetIDs() {
		grants := strings.Fields(metadata[storage.PermissionSetRecordTypeGrantKey(storage.ID(set))])
		if len(grants) == 0 {
			continue
		}
		for i, rt := range recordTypes {
			if rt.Active && rt.Unavailable && slices.Contains(grants, string(storage.IDIdentityKey(rt.ID))) {
				if !copied {
					recordTypes = slices.Clone(recordTypes)
					copied = true
				}
				recordTypes[i].Available = true
				recordTypes[i].Unavailable = false
			}
		}
	}
	return recordTypes
}

func (vm *VM) recordTypesForProfile(object string, recordTypes []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	if vm.Org == nil {
		return recordTypes
	}
	scope, ok := vm.Org.Metadata.RecordTypeDescribeProfiles[strings.ToLower(object)]
	if !ok {
		return recordTypes
	}
	profile := strings.ToLower(vm.currentUserProfileName(vm.fieldPermissionPrincipal()))
	if profile == "" || profile == "system administrator" {
		return recordTypes
	}
	mappings, explicitProfile := scope.Profiles[profile]
	if !explicitProfile {
		mappings = scope.Baseline
	}
	recordTypes = slices.Clone(recordTypes)
	for i := range recordTypes {
		recordType := &recordTypes[i]
		if strings.EqualFold(recordType.DeveloperName, "Master") {
			recordType.Default = false
			continue
		}
		mapping, known := mappings[strings.ToLower(recordType.DeveloperName)]
		if !known && !explicitProfile {
			continue
		}
		recordType.Available = mapping.Available
		recordType.Unavailable = !mapping.Available
		recordType.Default = mapping.Default
	}
	return recordTypes
}

// describeRecordTypesWithMaster lists Master beside an object's record types
// (record_type_shape account_rt and profile rows: Account lists LgAcct and
// Master). Only the describe view gains it.
func describeRecordTypesWithMaster(recordTypes []storage.RecordTypeInfo) []storage.RecordTypeInfo {
	if len(recordTypes) == 0 {
		return recordTypes
	}
	for _, recordType := range recordTypes {
		if strings.EqualFold(recordType.DeveloperName, "Master") {
			return recordTypes
		}
	}
	out := make([]storage.RecordTypeInfo, 0, len(recordTypes)+1)
	out = append(out, recordTypes...)
	return append(out, storage.RecordTypeInfo{ID: storage.ID("012000000000000AAA"), DeveloperName: "Master", Name: "Master", Active: true, Available: true})
}

func hasNonMasterDefaultRecordType(recordTypes []storage.RecordTypeInfo) bool {
	for _, recordType := range recordTypes {
		if recordType.Default && !strings.EqualFold(recordType.DeveloperName, "Master") {
			return true
		}
	}
	return false
}

func recordTypeInfoValue(recordType storage.RecordTypeInfo) Value {
	value := Object("Schema.RecordTypeInfo")
	value.Fields["recordTypeId"] = platformScalar("Id", recordType.ID.String())
	value.Fields["developerName"] = String(recordType.DeveloperName)
	value.Fields["name"] = String(recordTypeName(recordType))
	value.Fields["active"] = Bool(recordType.Active)
	value.Fields["available"] = Bool((recordType.Available || recordType.Active) && !recordType.Unavailable)
	value.Fields["default"] = Bool(recordType.Default)
	value.Fields["defaultRecordTypeMapping"] = Bool(recordType.Default)
	value.Fields["master"] = Bool(strings.EqualFold(recordType.DeveloperName, "Master"))
	return value
}

// A token passed from a newer class can describe fields omitted from the
// consuming class's own field map. Keep those facets out of the ordinary
// field cache, which also serves direct lookups.
func (vm *VM) describeFieldTokenValue(objectName, fieldName string) (Value, error) {
	if vm.Org == nil || vm.Org.Namespace != "" || vm.currentCallerNamespace() != "" ||
		vm.currentMethod.ClassName == "" || vm.currentTrigger || hasNamespaceTokenInSchemaName(objectName) {
		return vm.describeFieldValue(objectName, fieldName)
	}
	// The saved API 55 consumer rejects the stock token supplied by newer code.
	if api, _ := apexversion.Major(vm.currentMethod.APIVersion); api == 55 && strings.EqualFold(fieldName, "SystemModstamp") {
		if name, definition, found := vm.describeAPI68ObjectDefinition(objectName); found && storage.IsCustomMetadataDefinition(definition) {
			_, field, defined := storage.ResolveFieldDefinition(definition, "", fieldName)
			stock, _ := syntheticSObjectSystemField(fieldName)
			stock.Createable, stock.Updateable = storage.BoolFlag(false), storage.BoolFlag(false)
			if !defined || reflect.DeepEqual(field, stock) {
				return Null, newExceptionError("SObjectException", "Field "+name+".SystemModstamp is inaccessible in this context")
			}
		}
	}
	if strings.EqualFold(objectName, "Network") {
		projection := storage.CapturedApexDescribeOrder(objectName, vm.capturedApexDescribeAPI(objectName))
		if allowed, captured := projection.TokenDescribe[strings.ToLower(fieldName)]; captured {
			if _, _, defined := vm.sObjectFieldDefinition(objectName, fieldName); defined {
				return vm.describeFieldValue(objectName, fieldName)
			}
			if !allowed {
				return Null, newExceptionError("SObjectException", "Field "+objectName+"."+fieldName+" is inaccessible in this context")
			}
			if field, ok := storage.CapturedApexDescribeField(objectName, fieldName); ok {
				return vm.buildSyntheticFieldValue(objectName, field.APIName, field)
			}
		}
	}
	return vm.describeFieldValue(objectName, fieldName)
}

func (vm *VM) describeFieldValue(objectName, fieldName string) (Value, error) {
	vm.ensureMetadataCacheGeneration()
	requestedObject := objectName
	objectName, definition, ok := vm.describeAPI68ObjectDefinition(objectName)
	if !ok {
		// The field map of an object known only by its global describe token
		// lists fields; each of them answers as the object does.
		objectName, definition, ok = vm.describeInventoryTokenDefinition(plainTestInventoryTypeToken(requestedObject), requestedObject)
	}
	if !ok {
		return Null, fmt.Errorf("Schema field describe unknown object %s", requestedObject)
	}
	if omitted := vm.standardPermissionDescribeOmission(objectName); omitted != "" && strings.EqualFold(omitted, fieldName) {
		prepared := vm.describePreparedDefinition(objectName, definition)
		if !storage.StandardFieldPolicyPreservesConfiguredField(prepared, fieldName) {
			return Null, fmt.Errorf("Schema field describe unknown field %s.%s", objectName, fieldName)
		}
	}
	ordinary, err := vm.describeFieldFromDefinition(objectName, fieldName, definition)
	if vm.Org != nil {
		if profile, known := vm.permissionProfile(); known {
			api, _ := apexversion.Major(vm.currentMethod.APIVersion)
			if field, present, observed := storage.PermissionToken(profile, objectName, fieldName, api); observed && present &&
				!configuredPermissionToken(definition, fieldName) {
				if err != nil {
					// A captured direct token can exist outside the ordinary field inventory.
					return vm.buildSyntheticFieldValue(objectName, field.APIName, field)
				}
				ordinary.Fields = maps.Clone(ordinary.Fields)
				ordinary.Fields["type"] = schemaDisplayTypeValue(field.DisplayType)
				ordinary.Fields["nillable"] = Bool(*field.Nillable)
				if !*field.Accessible {
					ordinary.Fields["accessible"], ordinary.Fields["createable"], ordinary.Fields["updateable"] = Bool(false), Bool(false), Bool(false)
				}
			}
		}
	}
	return ordinary, err
}

func (vm *VM) describeFieldFromDefinition(objectName, fieldName string, definition storage.ObjectDefinition) (Value, error) {
	requestedFieldName := fieldName
	if cached, ok := vm.lookupFieldDescribeCache(objectName, requestedFieldName); ok {
		return cached, nil
	}
	orgDefinition := definition
	definition = vm.projectStandardAPI68Fields(objectName, vm.describePreparedDefinition(objectName, definition), definition)
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	catalogObject := objectName
	if !definition.CompleteFieldSnapshot {
		if source, parent, ok := changeEventSourceField(objectName, fieldName, vm.currentMethod.APIVersion); ok {
			if _, installed := storage.ResolveFieldName(definition, namespace, fieldName); !installed {
				definition.Fields = maps.Clone(definition.Fields)
				if definition.Fields == nil {
					definition.Fields = make(map[string]storage.Field)
				}
				definition.Fields[source.APIName] = source
				catalogObject = parent
			}
		}
	}
	fieldName, ok := storage.ResolveFieldName(definition, namespace, fieldName)
	if !ok {
		fieldName = requestedFieldName
		names, api := vm.describeFieldInventory(objectName)
		if api != "" {
			if field, measured := storage.SavedDeveloperFieldDetail(objectName, fieldName, api); measured {
				desc, err := vm.describeSyntheticFieldValue(objectName, field.APIName, field)
				if err == nil {
					desc.Fields[savedDeveloperFieldDetailField] = Bool(true)
					desc.Fields["length"] = Int(int64(field.Length))
					desc.Fields["precision"] = Int(int64(field.Precision))
					desc.Fields["scale"] = Int(int64(field.Scale))
					if field.DefaultedOnCreate != nil {
						desc.Fields["defaultedOnCreate"] = Bool(*field.DefaultedOnCreate)
					}
					if field.Createable != nil {
						desc.Fields["createable"] = Bool(*field.Createable)
					}
					if field.Updateable != nil {
						desc.Fields["updateable"] = Bool(*field.Updateable)
					}
				}
				return desc, err
			}
		}
		if strings.EqualFold(objectName, "Account") && strings.EqualFold(fieldName, "Tier") && vm.namedAccountTier() {
			return vm.describePlainDeveloperTier(objectName)
		}
		if projection := vm.apexFieldMapProjection(objectName); projection.HasObservations() || len(projection.CatalogOrder) != 0 {
			key := strings.ToLower(fieldName)
			inCatalog := slices.ContainsFunc(projection.CatalogOrder, func(name string) bool { return strings.EqualFold(name, key) })
			if projection.Presence[key] || inCatalog || capturedDescribeOrderFields(projection.Order)[key] {
				if field, found := storage.CapturedApexDescribeField(objectName, fieldName); found {
					return vm.describeSyntheticFieldValue(objectName, field.APIName, field)
				}
				// Neighbor rows establish a name even when there is no
				// captured type or other facet in the standard catalog.
				return vm.describeSyntheticFieldValue(objectName, fieldName, storage.Field{APIName: fieldName})
			}
		}
		captured := vm.capturedApexSchemaFields(objectName)
		if field, found := storage.StandardApexSchemaDescribeField(objectName, fieldName, captured[strings.ToLower(fieldName)]); found {
			return vm.describeSyntheticFieldValue(objectName, field.APIName, field)
		}
		if systemField, systemOK := syntheticSObjectSystemField(fieldName); systemOK {
			fieldName = systemField.APIName
			field := fieldKeyIdDescribeFacets(definition, systemField)
			return vm.describeSyntheticFieldValue(objectName, fieldName, field)
		}
		if vm.canSynthesizeSchemaField(objectName) {
			if field := vm.syntheticSchemaFieldForObject(objectName, fieldName); field.APIName != "" {
				return vm.describeSyntheticFieldValue(objectName, field.APIName, field)
			}
		}
		for _, canonical := range names {
			if strings.EqualFold(canonical, fieldName) {
				if field, found := storage.CapturedApexDescribeField(objectName, canonical); found {
					return vm.describeSyntheticFieldValue(objectName, canonical, field)
				}
				break
			}
		}
		if strings.TrimSpace(fieldName) == "" {
			return emptySObjectFieldDescribe(objectName), nil
		}
		return Null, fmt.Errorf("Schema field describe unknown field %s.%s", objectName, fieldName)
	}
	if strings.TrimSpace(fieldName) == "" {
		fieldName = requestedFieldName
	}
	cacheKey := vm.fieldDescribeCacheKey(objectName, fieldName)
	if cached, ok := vm.fieldDescribeCache[cacheKey]; ok {
		vm.storeFieldDescribeCacheAliases(objectName, requestedFieldName, fieldName, cached)
		return cached, nil
	}
	field := definition.Fields[fieldName]
	if strings.TrimSpace(field.APIName) == "" {
		if component, ok := storage.ResolveLocationComponentField(definition, namespace, fieldName); ok {
			field = component
		}
	}
	if strings.TrimSpace(field.APIName) == "" {
		if strings.EqualFold(fieldName, "Id") {
			field = storage.Field{APIName: "Id", Label: "Record ID", Type: storage.FieldID}
		} else if strings.TrimSpace(requestedFieldName) != "" {
			field.APIName = requestedFieldName
		} else {
			field.APIName = fieldName
		}
	}
	if cacheKey.SavedFieldInventoryAPI != "" && objectName == "EmailMessage" && field.APIName == "RelatedToId" &&
		field.RelationshipName == "" && !storage.SavedDescribePreservesConfiguredField(orgDefinition, field.APIName) {
		field.RelationshipName = "RelatedTo"
	}
	// A generated stub can omit the nillability of a required input.
	// Saved Developer describes report the catalog facet for those fields.
	if cacheKey.SavedFieldInventoryAPI != "" && field.Nillable == nil &&
		!isCustomSchemaName(objectName) && !isCustomSchemaName(field.APIName) &&
		!storage.SavedDescribePreservesConfiguredField(orgDefinition, field.APIName) {
		if captured, ok := storage.CapturedApexDescribeField(objectName, field.APIName); ok && captured.Required {
			field.Nillable = captured.Nillable
		}
	}
	// The saved DandBCompany lookup controls measure these input flags even
	// when the generated standard fields omit them.
	if cacheKey.SavedFieldInventoryAPI != "" && strings.EqualFold(objectName, "DandBCompany") &&
		!storage.SavedDescribePreservesConfiguredField(orgDefinition, field.APIName) {
		switch strings.ToLower(field.APIName) {
		case "name", "dunsnumber", "isdeleted":
			writable := !strings.EqualFold(field.APIName, "IsDeleted")
			field.Createable = cmp.Or(field.Createable, storage.BoolFlag(writable))
			field.Updateable = cmp.Or(field.Updateable, storage.BoolFlag(writable))
			field.Nillable = cmp.Or(field.Nillable, storage.BoolFlag(false))
			field.DefaultedOnCreate = cmp.Or(field.DefaultedOnCreate, storage.BoolFlag(!writable))
		}
	}
	if cacheKey.SavedFieldInventoryAPI != "" && !storage.SavedDescribePreservesConfiguredField(orgDefinition, field.APIName) {
		storage.ApplyRequiredPicklist(objectName, cacheKey.SavedFieldInventoryAPI, &field)
	}
	field = describeFieldWithSystemOverlay(field)
	field = fieldKeyIdDescribeFacets(definition, field)
	field = storage.FeatureDefaultedPicklist(vm.Org, objectName, field)
	if status, captured := storage.CapturedLeadStatusField(vm.Org, objectName, field); captured {
		field = status
	}
	var observed storage.ApexSchemaFieldObservation
	if captured := vm.capturedApexSchemaFields(objectName); len(captured) != 0 &&
		!storage.StandardFieldPolicyPreservesConfiguredField(orgDefinition, field.APIName) {
		observed = captured[strings.ToLower(field.APIName)]
		observed.Input.Apply(&field)
		if observed.Accessible != nil {
			field.Accessible = observed.Accessible
		}
		if observed.Createable != nil {
			field.Createable = observed.Createable
		}
	}
	if length, known := storage.StandardFieldRichTextLength(objectName, field.APIName); known {
		field.DisplayType = "RICHTEXTAREA"
		if field.Length <= 0 {
			field.Length = length
		}
	}
	rights := vm.fieldDescribeRightsNow(&cacheKey, objectName, definition, field)
	shared, found, publish := vm.sharedFieldDescribe(describeShareFieldKey{key: cacheKey, object: objectName, field: fieldName, requested: requestedFieldName, rights: rights}, orgDefinition)
	if found && !verifyKeptDescribes {
		shared = ownDescribeCollections(shared)
		vm.fieldDescribeCache[cacheKey] = keepInCache(shared)
		vm.storeFieldDescribeCacheAliases(objectName, requestedFieldName, fieldName, shared)
		return shared, nil
	}
	fieldDescribeBuilds.Add(1)
	desc := Object("Schema.DescribeFieldResult")
	// A field describe ends with about 60 keys; size once so the map does not
	// grow and rehash while it is built.
	desc.Fields = make(map[string]Value, describeFieldResultKeyHint)
	describeName := vm.describeFieldNameOn(objectName, field.APIName)
	desc.Fields["name"] = String(describeName)
	desc.Fields["sObjectName"] = String(objectName)
	label := field.Label
	if label == "" {
		label = field.APIName
	}
	desc.Fields["label"] = String(label)
	if strings.TrimSpace(field.InlineHelpText) == "" {
		desc.Fields["inlineHelpText"] = Null
	} else {
		desc.Fields["inlineHelpText"] = String(field.InlineHelpText)
	}
	desc.Fields["compoundFieldName"] = describeCompoundFieldNameValue(field)
	desc.Fields["localName"] = String(vm.localSchemaName(describeName))
	displayType := field.DisplayType
	if displayType == "" {
		displayType = string(field.Type)
	}
	// A MetadataRelationship to EntityDefinition or FieldDefinition describes as
	// a plain STRING with no reference target or relationship name
	// (cmdt_metadata_relationship_assignment). Queries still traverse it.
	namedMetadata := fieldReferencesNamedMetadata(field)
	if namedMetadata {
		displayType = "STRING"
	}
	desc.Fields["type"] = schemaDisplayTypeValue(displayType)
	desc.Fields["soapType"] = schemaSOAPTypeValue(soapTypeForStorageField(field))
	desc.Fields["nillable"] = Bool(storage.FieldFlagValue(field.Nillable, describeFieldNillable(field)))
	desc.Fields["externalId"] = Bool(field.ExternalID)
	desc.Fields["unique"] = Bool(field.Unique)
	desc.Fields["encrypted"] = Bool(field.Encrypted)
	calculated := describeFieldCalculated(field)
	desc.Fields["calculated"] = Bool(calculated)
	if strings.TrimSpace(field.Formula) == "" {
		desc.Fields["calculatedFormula"] = Null
	} else {
		desc.Fields["calculatedFormula"] = String(field.Formula)
	}
	desc.Fields["autoNumber"] = Bool(field.AutoNumber)
	desc.Fields["caseSensitive"] = Bool(storage.FieldFlagValue(field.DescribeCaseSensitive, field.CaseSensitive))
	desc.Fields["nameField"] = Bool(isNameFieldDescribe(field))
	if nameField, known := storage.StandardFieldNameFlag(orgDefinition, field.APIName); known {
		desc.Fields["nameField"] = Bool(nameField)
	}
	desc.Fields["custom"] = Bool(isCustomSchemaName(field.APIName) || isCustomAddressComponent(orgDefinition, field))
	desc.Fields["length"] = Int(int64(describeFieldLength(field)))
	desc.Fields["precision"] = Int(int64(describeFieldPrecision(field)))
	desc.Fields["scale"] = Int(int64(describeFieldScale(field)))
	desc.Fields["digits"] = Int(int64(describeFieldDigits(field)))
	desc.Fields["byteLength"] = Int(int64(describeFieldByteLength(field)))
	desc.Fields["htmlFormatted"] = Bool(describeFieldIsHTMLFormatted(field))
	desc.Fields["dataTranslationEnabled"] = Null
	desc.Fields["filteredLookupInfo"] = vm.filteredLookupInfoValue(definition, field, field.FilteredLookupInfo)
	if defaultValue, ok := storage.CurrencyDefaultForField(vm.Org, storage.ID(vm.currentUserID()), field); ok {
		desc.Fields["defaultValue"] = vmValueFromStorage(defaultValue)
		desc.Fields["defaultedOnCreate"] = Bool(true)
	} else if defaultValue, ok := storage.DefaultValueForField(field); ok {
		desc.Fields["defaultValue"] = vmValueFromStorage(defaultValue)
		// Describe returns null for observed text, number and currency metadata
		// default formulas, while preserving their formula text separately.
		if field.DefaultValueFromMetadata {
			textDefault := field.Type == storage.FieldString && strings.EqualFold(displayType, "STRING")
			numberDefault := field.Type == storage.FieldDecimal && (strings.EqualFold(displayType, "DOUBLE") || strings.EqualFold(displayType, "CURRENCY"))
			if textDefault || numberDefault {
				desc.Fields["defaultValue"] = Null
			}
		}
		desc.Fields["defaultedOnCreate"] = Bool(storage.FieldFlagValue(field.DefaultedOnCreate, describeFieldDefaultedOnCreate(field)))
	} else {
		desc.Fields["defaultValue"] = Null
		desc.Fields["defaultedOnCreate"] = Bool(storage.FieldFlagValue(field.DefaultedOnCreate, field.AutoNumber))
	}
	if strings.TrimSpace(field.DefaultValue) == "" || field.Type == storage.FieldBoolean ||
		storage.StandardFieldLiteralDefault(catalogObject, field) {
		desc.Fields["defaultValueFormula"] = Null
	} else {
		desc.Fields["defaultValueFormula"] = String(field.DefaultValue)
	}
	relationshipName := field.RelationshipName
	if field.Type == storage.FieldReference {
		// Custom lookup fields expose the namespace-qualified __r name derived
		// from the field API name. Standard references retain their metadata
		// relationship name; deriving those would turn invalid paths into valid
		// ones.
		if hasSuffixFold(describeName, "__c") {
			relationshipName = strings.TrimSuffix(describeName, "__c") + "__r"
		} else if relationshipName != "" && vm != nil && vm.Org != nil {
			relationshipName = storage.NamespaceTokenName(vm.Org.Namespace, relationshipName)
		}
	}
	if relationshipName == "" || namedMetadata {
		desc.Fields["relationshipName"] = Null
	} else {
		desc.Fields["relationshipName"] = String(relationshipName)
	}
	desc.Fields["referenceTargetField"] = Null
	if field.RelationshipOrder == nil {
		desc.Fields["relationshipOrder"] = Null
	} else {
		desc.Fields["relationshipOrder"] = Int(int64(*field.RelationshipOrder))
	}
	applyCapturedRelationshipOrder(&desc, observed)
	referenceTo := describeFieldReferenceTargets(definition, field)
	whatReferenceAPI := vm.whatReferenceAPI(objectName, field.APIName)
	if activityWhatIDField(objectName, field.APIName) {
		referenceTo = vm.availableReferenceTargets(referenceTo, cacheKey.TaskWhatReferences, whatReferenceAPI)
		if targets := storage.PlainActivityReferenceTargets(cacheKey.AnonymousWhatProfile, cacheKey.AnonymousWhatAPI, referenceTo); targets != nil {
			referenceTo = targets
		}
	}
	if whatReferenceAPI != 0 && strings.EqualFold(objectName, "ContactRequest") && !vm.allowsStandardObject("VoiceCall") {
		referenceTo = slices.DeleteFunc(slices.Clone(referenceTo), func(name string) bool { return strings.EqualFold(name, "VoiceCall") })
	}
	if whatReferenceAPI == 68 && strings.EqualFold(objectName, "Event") {
		const target = "ShiftAllocationRequest"
		if _, _, available := vm.describeAPI68ObjectDefinition(target); available {
			referenceTo = appendUniqueStringFold(referenceTo, target)
			slices.Sort(referenceTo)
		}
	}
	if whatReferenceAPI != 0 && strings.EqualFold(objectName, "ContactRequest") {
		// The named describe includes deployed custom objects, even list settings
		// and objects with activities disabled.
		referenceTo = slices.Clone(referenceTo)
		for name := range vm.Org.Objects {
			if hasSuffixFold(name, "__c") && !storage.IsKnownStandardObject(name) {
				referenceTo = appendUniqueStringFold(referenceTo, name)
			}
		}
		slices.Sort(referenceTo)
	}
	referenceTo = capturedReferenceTargets(referenceTo, observed.ReferenceTo)
	if cacheKey.FeedParentAPI != "" {
		captured := storage.SavedFeedParentTargets(cacheKey.FeedParentAPI)
		if len(captured) != 0 {
			// Retain custom targets supplied by project metadata.
			for _, name := range referenceTo {
				if hasSuffixFold(name, "__c") && !slices.Contains(captured, name) {
					captured = slices.Clone(captured)
					captured = append(captured, name)
				}
			}
			referenceTo = captured
		}
	}
	if strings.EqualFold(objectName, "Task") && strings.EqualFold(field.APIName, "WhatId") {
		referenceTo = vm.taskActivityReferenceTargets(referenceTo)
	}
	if cacheKey.SavedFieldInventoryAPI != "" && cacheKey.FeedParentAPI == "" {
		referenceTo = vm.globalReferenceTargets(referenceTo, cacheKey.SavedFieldInventoryAPI)
	}
	// A group of a territory holds the territory. Only the describe names it:
	// the territory gets no child relationship from this.
	// NATIVE internal/apextest/testdata/conformance/semi_join_territory/org.tsv aDesc
	if strings.EqualFold(objectName, "Group") && strings.EqualFold(field.APIName, "RelatedId") &&
		vm != nil && vm.Org != nil && vm.Org.HasFeature("Territory2") && !slices.Contains(referenceTo, "Territory2") {
		referenceTo = append([]string{"Territory2"}, referenceTo...)
	}
	if namedMetadata {
		referenceTo = nil
	}
	desc.Fields["referenceTo"] = describeReferenceTokens(referenceTo, cacheKey.SavedFieldInventoryAPI != "")
	desc.Fields["accessible"], desc.Fields["createable"], desc.Fields["updateable"] = Bool(rights.accessible), Bool(rights.createable), Bool(rights.updateable)
	desc.Fields["filterable"] = Bool(storage.FieldFlagValue(field.Filterable, describeFieldFilterable(field)))
	desc.Fields["groupable"] = Bool(storage.FieldFlagValue(field.Groupable, describeFieldGroupable(field)))
	desc.Fields["sortable"] = Bool(storage.FieldFlagValue(field.Sortable, describeFieldSortable(field)))
	desc.Fields["aggregatable"] = Bool(storage.FieldFlagValue(field.Aggregatable, describeFieldAggregatable(field)))
	desc.Fields["permissionable"] = Bool(storage.FieldFlagValue(field.Permissionable, !vm.customFieldHasIntrinsicAccess(objectName, field.APIName)) && (!knowledgeArticleObject(objectName) || isCustomSchemaName(field.APIName)))
	desc.Fields["deprecatedAndHidden"] = Bool(storage.FieldFlagValue(field.DeprecatedAndHidden, false))
	desc.Fields["restrictedPicklist"] = Bool(field.RestrictedPicklist)
	desc.Fields["idLookup"] = Bool(field.IDLookup || field.ExternalID)
	if observed.SearchPrefilterable != nil {
		desc.Fields["searchPrefilterable"] = Bool(*observed.SearchPrefilterable)
	} else if field.Type == storage.FieldReference && catalogObject == objectName &&
		!storage.SavedDescribePreservesConfiguredField(orgDefinition, field.APIName) && storage.StandardFieldSearchPrefilterable(objectName, field.APIName) {
		desc.Fields["searchPrefilterable"] = Bool(true)
	}
	desc.Fields["namePointing"] = Bool(storage.FieldFlagValue(observed.NamePointing, field.NamePointing || len(field.ReferenceTo) > 1))
	if observed.NamePointing == nil {
		if namePointing, captured := vm.capturedNamePointing(objectName, field.APIName); captured {
			desc.Fields["namePointing"] = Bool(namePointing)
		}
	}
	if catalogObject != objectName {
		desc.Fields["namePointing"] = Bool(false)
	}
	controllerField, hasController := describeFieldController(definition, field)
	if hasController {
		desc.Fields["controller"] = vm.sObjectFieldTokenFromField(objectName, controllerField)
		desc.Fields["dependentPicklist"] = Bool(true)
	} else {
		desc.Fields["controller"] = Null
		desc.Fields["dependentPicklist"] = Bool(false)
	}
	desc.Fields["controllerValues"] = describeFieldControllerValues(definition, controllerField, hasController)
	vm.completeDescribeFieldResult(&desc, objectName, field)
	customMetadataFieldDescribeFlags(&desc, definition, field, namedMetadata)
	if vm.isNamedApexReferenceDescribe(objectName) {
		namedApexReferenceFieldDescribe(&desc, field.APIName)
	}
	field.PicklistValues = storage.StandardDescribePicklistValues(objectName, field)
	field.PicklistValues = vm.userLocaleDescribeValues(objectName, field)
	values := field.PicklistValues
	defaultPicklist := cacheKey.TestPicklistAPI != 0 || cacheKey.AnonymousRowCause
	picklist, defaultMeasured := defaultTestPicklistValues(objectName, fieldName, cacheKey.ArchivedRowCause)
	if cacheKey.DeveloperPicklist || defaultPicklist && defaultMeasured {
		if !storage.StandardFieldPolicyPreservesConfiguredField(definition, fieldName) && !controlsPicklist(definition, fieldName) {
			if usesDeveloperCatalogPicklist(objectName, field) {
				if defaultPicklist && defaultMeasured {
					values = picklist.entries
					if !field.RestrictedPicklist || field.RestrictedPicklistFromCatalog {
						desc.Fields["restrictedPicklist"] = Bool(picklist.restricted)
					}
				} else if entries, ok := developerPicklists[cacheKey.ObjectName][cacheKey.FieldName]; ok {
					values = entries
				} else {
					values = savedDeveloperPicklists[cacheKey.ObjectName][cacheKey.FieldName]
				}
			}
			if cacheKey.DeveloperPicklist && cacheKey.ObjectName == "contact" && cacheKey.FieldName == "buyerattributes" && field.RestrictedPicklistFromCatalog {
				desc.Fields["restrictedPicklist"] = Bool(false)
			}
		}
	} else if vm.plainDeveloperDescribe(objectName) && desc.Fields["accessible"].Bool {
		if captured, ok := plainDeveloperPicklist(objectName, field); ok {
			values = captured
		}
	}
	knowledgeRoute := vm.knowledgePicklistRoute()
	omitNameKnowledgeTypes := false
	switch knowledgeRoute {
	case "knowledge-anonymous":
		values = storage.StandardFeaturePicklistDescribeValues(definition, field, values)
		omitNameKnowledgeTypes, _ = storage.StandardNameTypeKnowledgePicklist(definition, field)
	case "knowledge-test":
		values = storage.StandardFeaturePicklistTestDescribeValues(definition, field, values)
	}
	if rights.missesExplicitRead {
		// The added picklist was observed only after an explicit field grant.
		values = nil
	}
	picklistValues := make([]Value, 0, len(values))
	for _, value := range values {
		// Only the catalog's own entries are omitted; an entry the org
		// stores keeps its place whatever its label.
		if omitNameKnowledgeTypes && storage.CatalogKnowledgeArticleTypeEntry(value) {
			continue
		}
		entry := Object("Schema.PicklistEntry")
		entry.Fields["value"] = String(value.Value)
		label := value.Label
		if label == "" {
			label = value.Value
		}
		if (knowledgeRoute == "knowledge-anonymous" || knowledgeRoute == "knowledge-test" && storage.StandardFeaturePicklistTestValueCaptured(definition, field, value.Value)) && value.Label == "" && storage.StandardPicklistLabelIsNull(definition, field, value.Value) {
			entry.Fields["label"] = Null
		} else {
			entry.Fields["label"] = String(label)
		}
		entry.Fields["default"] = Bool(value.Default)
		entry.Fields["defaultValue"] = Bool(value.Default)
		entry.Fields["active"] = Bool(value.Active)
		if validFor, known := picklistJSONValidFor(controllerField, field, value, hasController); known {
			entry.Fields[picklistJSONValidForField] = validFor
		}
		picklistValues = append(picklistValues, entry)
	}
	desc.Fields["picklistValues"] = List(picklistValues...)
	// Marked before another test can get it: what Apex changes takes a content of
	// its own, and no test writes to what the others read.
	shareDescribeFields(keepInCache(desc))
	if found {
		verifySharedFieldDescribe(objectName, fieldName, shared, desc)
		desc = ownDescribeCollections(shared)
	} else if publish != nil {
		publish(desc)
		desc = ownDescribeCollections(desc)
	}
	vm.fieldDescribeCache[cacheKey] = keepInCache(desc)
	vm.storeFieldDescribeCacheAliases(objectName, requestedFieldName, fieldName, desc)
	return desc, nil
}

func describeFieldController(definition storage.ObjectDefinition, field storage.Field) (storage.Field, bool) {
	controllerName := strings.TrimSpace(field.PicklistController)
	if controllerName == "" {
		return storage.Field{}, false
	}
	resolved, ok := storage.ResolveFieldName(definition, "", controllerName)
	if !ok {
		return storage.Field{APIName: controllerName}, true
	}
	controller := definition.Fields[resolved]
	if strings.TrimSpace(controller.APIName) == "" {
		controller.APIName = resolved
	}
	return controller, true
}

func describeFieldControllerValues(definition storage.ObjectDefinition, controller storage.Field, hasController bool) Value {
	out := typedMap("Map<String,Integer>")
	out.Fields = map[string]Value{"__caseInsensitiveStringKeys": Bool(true)}
	if !hasController {
		return out
	}
	values := controller.PicklistValues
	if len(values) == 0 {
		if resolved, ok := storage.ResolveFieldName(definition, "", controller.APIName); ok {
			values = definition.Fields[resolved].PicklistValues
		}
	}
	for i, value := range values {
		name := strings.TrimSpace(value.Value)
		if name == "" {
			continue
		}
		keyValue := String(name)
		key := mapKey(keyValue)
		out.Coll.GetMap()[key] = Int(int64(i))
		out.Coll.GetMapKeys()[key] = keyValue
	}
	return out
}

func (vm *VM) lookupFieldDescribeCache(objectName, fieldName string) (Value, bool) {
	if strings.TrimSpace(fieldName) == "" {
		return Null, false
	}
	// The requested spelling is the first alias. Most reads already have it;
	// build the remaining alias keys only when that direct lookup misses.
	if cached, ok := vm.fieldDescribeCache[vm.fieldDescribeCacheKey(objectName, fieldName)]; ok {
		return cached, true
	}
	for _, key := range vm.fieldDescribeCacheKeys(objectName, fieldName) {
		if cached, ok := vm.fieldDescribeCache[key]; ok {
			return cached, true
		}
	}
	return Null, false
}

func (vm *VM) storeFieldDescribeCacheAliases(objectName, requestedFieldName, resolvedFieldName string, value Value) {
	keys := vm.fieldDescribeCacheKeys(objectName, requestedFieldName)
	keys = append(keys, vm.fieldDescribeCacheKeys(objectName, resolvedFieldName)...)
	seen := make(map[describeCacheKey]struct{}, len(keys))
	for _, key := range keys {
		if key == (describeCacheKey{}) {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if held, ok := vm.fieldDescribeCache[key]; ok && heapMapAddr(held.Fields) != heapMapAddr(value.Fields) {
			vm.dropKeptDescribes()
		}
		vm.fieldDescribeCache[key] = keepInCache(value)
	}
}

func (vm *VM) fieldDescribeCacheKeys(objectName, fieldName string) []describeCacheKey {
	fieldName = strings.TrimSpace(fieldName)
	if fieldName == "" {
		return nil
	}
	aliases := []string{fieldName}
	if dot := strings.LastIndexByte(fieldName, '.'); dot >= 0 && dot+1 < len(fieldName) {
		aliases = append(aliases, fieldName[dot+1:])
	}
	if vm != nil && vm.Org != nil && vm.Org.Namespace != "" {
		aliases = append(aliases,
			storage.NamespaceTokenName(vm.Org.Namespace, fieldName),
			storage.StripNamespaceToken(vm.Org.Namespace, fieldName),
		)
	}
	keys := make([]describeCacheKey, 0, len(aliases))
	seen := map[describeCacheKey]struct{}{}
	base := strings.ToLower(strings.TrimSpace(objectName))
	for _, alias := range aliases {
		alias = strings.ToLower(strings.TrimSpace(alias))
		if alias == "" {
			continue
		}
		key := vm.fieldDescribeCacheKey(base, alias)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	return keys
}

func (vm *VM) describeSObjectCacheKey(objectName string) describeCacheKey {
	key := vm.describePermissionCacheKey(strings.ToLower(strings.TrimSpace(objectName)), "")
	input := vm.developerInputShape(objectName)
	key.SavedCreateDenied = vm.savedObjectCreateDenied(objectName) || input.denyCreate
	_, key.SavedFieldInventoryAPI = vm.describeFieldInventory(key.ObjectName)
	// A versioned input does not grant the saved test's complete field map.
	if input.field != "" || len(storage.RequiredPicklistNames(objectName, vm.currentMethod.APIVersion)) != 0 && vm.defaultDeveloperAdministrator() {
		key.CapturedSchemaAPI = vm.currentMethod.APIVersion
	}
	// Supplemental parent captures measured createability without a full field map.
	if key.SavedFieldInventoryAPI == "" && vm.testContext != nil && storage.PlainDeveloperApexWriteDenied(key.ObjectName, vm.currentMethod.APIVersion, "isCreateable") {
		key.SavedFieldInventoryAPI = vm.plainDeveloperApexInventoryAPI()
	}
	key.TaskFieldOrder = vm.usesCapturedTaskDescribeFieldOrder(objectName)
	key.DeveloperCatalogFieldOrder = vm.developerFieldOrderCatalog(objectName) != ""
	key.OmitPermissionViewAllFields = vm.omitPermissionViewAllFields(objectName, 50)
	key.OmitFieldServiceAccess = vm.standardPermissionDescribeOmission(objectName) != ""
	key.FeatureAPIVersion = vm.featureDescribeVersion(objectName)
	key.CapturedUndeletable = vm.capturedDescribeUndeletable(objectName)
	// These ceilings depend on the active source API. Key on their outcome so
	// callers with equivalent write permissions can reuse the same describe.
	switch key.ObjectName {
	case "approvalsubmission", "webstorenetwork":
		key.SourceWriteAccess = storage.StandardObjectWriteAccess{
			Createable: !vm.objectWritePermissionDenied(key.ObjectName, "isCreateable"),
			Updateable: !vm.objectWritePermissionDenied(key.ObjectName, "isUpdateable"),
			Deletable:  !vm.objectWritePermissionDenied(key.ObjectName, "isDeletable"),
		}
	}
	if len(vm.capturedApexSchemaFields(objectName)) != 0 {
		key.CapturedSchemaAPI = vm.currentMethod.APIVersion
		key.MessagingLookupSchema = !vm.Org.HasFeature(project.PlainDeveloperObjectShape)
	}
	key.FeatureNamedSource = vm.featureNamedSource(objectName)
	key.NamedReferenceFields = vm.isNamedApexReferenceDescribe(objectName) && vm.namedApexReferenceReflectionAvailable()
	if api := vm.capturedFieldMapAPI(objectName); api != "" {
		if projection := storage.CapturedApexDescribeOrder(objectName, api); projection.HasObservations() {
			key.CapturedApexDescribeAPI = api
		}
	}
	key.PlainDeveloperProjection = vm.plainDeveloperDescribe(objectName)
	key.TestPicklistAPI = vm.defaultTestPicklistAPI(objectName)
	if strings.EqualFold(objectName, "Account") {
		key.PlainDeveloperNamed = vm.namedAccountTier()
		key.OmitAccountPortal = vm.omitAccountPortalDescribeField(objectName)
	}
	key.OmitIdentityPicklistFields = vm.omitIdentityPicklistFields(objectName) ||
		key.DeveloperCatalogFieldOrder && strings.EqualFold(objectName, "Lead") && apexversion.Before(vm.currentMethod.APIVersion, 57)
	key.OmitDeveloperPicklistFields = vm.omitsDeveloperPicklistFields(objectName)
	key.OmitPrivacyRequestRecordType = vm.omitPrivacyRequestRecordType(objectName)
	vm.applyStandardAPI68DescribeCacheContext(&key, objectName)
	// The field-map builder applies anonymous FLS to ordinary custom objects
	// and to standard objects with captured administrator field grants.
	key.AnonymousFieldPolicy = (strings.HasSuffix(key.ObjectName, "__c") || vm.hasAnonymousGrantStandardFields(key.ObjectName) ||
		vm.standardFieldMapChecksGrants(key.ObjectName)) && vm.anonymousFieldPolicyScope()
	key.LegacyOptionalFieldPolicy = key.AnonymousFieldPolicy && apexversion.Before(vm.currentMethod.APIVersion, 62)
	key.DeveloperContactPreferenceGrant = key.AnonymousFieldPolicy && vm.anonymousContactRequiresAssignedGrant(objectName, "DoNotCall")
	if vm.inTopLevelAnonymousSource() {
		key.QuoteReferenceReadDenied = vm.orderQuoteReferenceReadDenied(objectName, orderQuoteReference(objectName))
	}
	return key
}

// NATIVE custom_setting_access and restricted_user_routes/more.tsv.
// Before API 54 a setting can describe as accessible without a read grant.
// Custom metadata retains its separate test-context rule.
func (vm *VM) pre54SettingDescribeAccessible(objectName string) bool {
	api := vm.currentSourceAPIVersion()
	if !(apexversion.Range{Since: 50, Until: 54}).Allows(api) {
		return false
	}
	_, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return false
	}
	setting := storage.IsCustomSettingDefinition(definition)
	if setting && vm.projectPermissionsApply() {
		return true
	}
	if vm.testContext == nil || api != "53.0" && vm.testContext.RunAsDepth == 0 {
		return false
	}
	return storage.IsCustomMetadataDefinition(definition) || setting &&
		(api == "53.0" || vm.grantRuleCaptured(objectName) || vm.currentUserProfileName(vm.testContext.CurrentUser) == "Standard User")
}

func orderQuoteReference(objectName string) string {
	switch {
	case strings.EqualFold(objectName, "Order"):
		return "QuoteId"
	case strings.EqualFold(objectName, "OrderItem"):
		return "QuoteLineItemId"
	default:
		return ""
	}
}

// P5 and PU named-fields.tsv retain the token without the read grant;
// P5 anonymous apex-fields.tsv omits it. The cached value depends on the
// resolved grant, so changes to the principal or its assignments are visible.
func (vm *VM) orderQuoteReferenceReadDenied(objectName, fieldName string) bool {
	if fieldName == "" || !strings.EqualFold(fieldName, orderQuoteReference(objectName)) ||
		!vm.Org.HasFeatureReadOnly("Quotes") || !vm.Org.HasFeatureReadOnly("OrdersEnabled") {
		return false
	}
	user := vm.fieldPermissionPrincipal()
	return !vm.adminExplicitFieldGrant(user, stringField(user, "ProfileId"), objectName, fieldName, "isAccessible")
}

func (vm *VM) featureDescribeVersion(objectName string) string {
	// Captured DynamicDataCapture field maps change at API 62.
	if vm == nil || (!strings.EqualFold(objectName, "DynamicDataCapture") &&
		!storage.StandardFeatureHasVersionedFields(objectName) && !storage.StandardFeatureHasNamedOnlyFields(objectName)) {
		return ""
	}
	version := vm.currentMethod.APIVersion
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	return version
}

// The captured named-only field set follows the currently executing source
// frame. Include it in describe cache identity so anonymous and named callers
// sharing one VM do not reuse one another's field maps.
func (vm *VM) featureNamedSource(objectName string) bool {
	if vm == nil || !storage.StandardFeatureHasNamedOnlyFields(objectName) || vm.currentClass == "" || vm.currentTrigger {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && !class.PlatformType && !methodHasModifier(class.Modifiers, AnonymousClassModifier)
}

func (vm *VM) featureFieldHiddenForAccess(receiver *Value, field string) bool {
	objectName := receiver.Type
	if !receiver.classInstance && storage.StandardIdentityFieldUnavailable(objectName, field, vm.currentMethod.APIVersion) {
		return true
	}
	captured := vm.capturedApexSchemaFields(objectName)
	if allowed := captured[strings.ToLower(field)].Access; allowed != nil {
		return !*allowed
	}
	return vm.featureFieldHiddenForSource(objectName, field)
}

func (vm *VM) featureFieldHiddenForSource(objectName, field string) bool {
	if storage.StandardFeatureNamedOnlyField(objectName, field) {
		return !vm.featureNamedSource(objectName)
	}
	if vm.savedBandFieldAccessible(objectName, field) {
		return false
	}
	version := vm.featureDescribeVersion(objectName)
	// Direct access was independently captured for every supported API version.
	visible, captured := storage.StandardFeatureFieldVersion(objectName, field, version)
	return captured && !visible
}

// savedBandFieldAccessible reports a field the saved plain Developer describe
// band lists at the executing API. Saved tests read, write and query such a
// field even where the documented introduction is later. Today only
// WorkCapacityLimit.ServiceTerritoryId differs (band from 55, introduction
// 59). Anonymous Apex on the same org reaches it too: in the anonymous body
// from 55, and in a saved class the body calls at the body's own API, 55-58
// (no row shows a class at another API). Below 55 the object
// is absent; from 59 the field is documented.
// NATIVE work-capacity-multirow-context work_capacity_insert_contexts/org.tsv:7-8 istest 55.0,58.0
// NATIVE work-capacity-multirow-steps work_capacity_multirow_fault/steps.tsv:2-4 istest 55.0,57.0,58.0
// NATIVE work-capacity-anonymous-field work_capacity_insert_contexts/org.tsv:12-15 anonymous 55.0-58.0
// NATIVE work-capacity-multirow-anonymous work_capacity_insert_contexts/org.tsv:17 anonymous 58.0
// NATIVE work-capacity-anonymous-limit-absent work_capacity_anonymous_floors/org.tsv:35-39 anonymous 50.0-54.0
// NATIVE work-capacity-anonymous-limit-fault work_capacity_anonymous_floors/org.tsv:40-44 anonymous 55.0-59.0
// NATIVE work-capacity-called-class-absent work_capacity_called_class_fields/org.tsv:6 anonymous 54.0
// NATIVE work-capacity-called-class-field work_capacity_called_class_fields/org.tsv:7-11 anonymous 55.0-59.0
func (vm *VM) savedBandFieldAccessible(objectName, field string) bool {
	_, api := vm.savedTestFieldInventory(objectName)
	if api == "" && vm.testContext != nil && vm.testContext.RunAsDepth == 1 && vm.runAsTestRunner() {
		// The inventory route excludes runAs. One block for the user who
		// runs the test still writes the field (org.tsv:7-8).
		if _, captured := vm.plainDeveloperSavedDescribeAPI(); captured && vm.currentClass != "" && !vm.testContext.SeeAllData {
			if fields, _ := storage.PlainDeveloperApexFieldInventory(objectName, vm.currentMethod.APIVersion); fields != nil {
				api = vm.currentMethod.APIVersion
			}
		}
	}
	if api == "" {
		api = vm.anonymousBandFieldAPI()
	}
	if api == "" {
		return false
	}
	_, measured := storage.SavedDeveloperFieldDetail(objectName, field, api)
	return measured
}

// anonymousBandFieldAPI returns the source API of an anonymous frame with a
// native row for a saved-band field.
func (vm *VM) anonymousBandFieldAPI() string {
	if vm == nil || vm.testContext != nil || !vm.anonymousEntry || vm.currentTrigger || vm.Org == nil ||
		vm.Org.Namespace != "" || vm.currentAsyncKind != "" || !vm.defaultDeveloperFieldOrg() {
		return ""
	}
	api := vm.currentMethod.APIVersion
	if api == "" {
		api = vm.Org.APIVersion
	}
	if vm.inTopLevelAnonymousSource() {
		return api
	}
	// Captures show only chains where the anonymous block and every class
	// frame share one source API (class_api == api); a mixed-API chain
	// keeps merge-base visibility.
	if anonymousCalledClassBandAPIs.Allows(api) && vm.singleSourceAPIChain(api) {
		return api
	}
	return ""
}

// anonymousCalledClassBandAPIs are the source APIs at which captures show a
// saved class, called from anonymous Apex at the same API, writing a
// saved-band field.
// NATIVE work-capacity-called-pair-field work_capacity_called_class_pair/org.tsv:7-10 anonymous 55.0-58.0
var anonymousCalledClassBandAPIs = apexversion.Range{Since: 55, Until: 59}

func (vm *VM) featureFieldHiddenForQuery(objectName, field string) bool {
	version := vm.featureDescribeVersion(objectName)
	// The AuthProvider query capture rejects both flow default fields at
	// APIs 50, 59 and 61, before the standard feature table starts at 62.
	if (apexversion.Range{Since: 50, Until: 62}).Allows(version) &&
		strings.EqualFold(objectName, "AuthProvider") &&
		(strings.EqualFold(field, "FlowDefaultAccountId") || strings.EqualFold(field, "FlowDefaultProfileId")) {
		return true
	}
	if storage.StandardFeatureNamedOnlyField(objectName, field) {
		if !vm.featureNamedSource(objectName) {
			return true
		}
		allowed, captured := storage.StandardFeatureNamedQueryVersion(objectName, field, version)
		return captured && !allowed
	}
	// Captured dynamic-query rows can succeed where direct access is hidden;
	// unmeasured fields keep their source-access visibility.
	allowed, captured := storage.StandardFeatureQueryVersion(objectName, field, version)
	if captured {
		return !allowed
	}
	return vm.featureFieldHiddenForSource(objectName, field)
}

// Field maps omit the member at APIs 50–62 (object_permissions_grid).
// Direct access and dynamic queries use their separately measured boundary.
func (vm *VM) omitPermissionViewAllFields(objectName string, since int) bool {
	if vm == nil || !strings.EqualFold(objectName, "ObjectPermissions") {
		return false
	}
	version := vm.currentMethod.APIVersion
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	return apexversion.AtLeast(version, since) && apexversion.Before(version, 63)
}

func isObjectPermissionsViewAllFields(objectName, field string) bool {
	return strings.EqualFold(objectName, "ObjectPermissions") && strings.EqualFold(strings.TrimSpace(field), "PermissionsViewAllFields")
}

// In saved Apex, OPV1–OPV3 and OPV6 reject string field access and dynamic
// queries at APIs 56–62 from either entry point (case289_followups/org.tsv).
func (vm *VM) omitPermissionViewAllFieldsForAccess(objectName string, dynamic bool) bool {
	since := 62
	if dynamic && vm.currentMethod.ClassName != "" {
		since = 56
	}
	return vm.omitPermissionViewAllFields(objectName, since)
}

func (vm *VM) permissionViewAllFieldsHidden(objectName, field string, arg Value) bool {
	return isObjectPermissionsViewAllFields(objectName, field) && vm.omitPermissionViewAllFieldsForAccess(objectName, arg.Kind == ValueString)
}

func (vm *VM) knowledgePicklistCapturedVersion() bool {
	version := strings.TrimSpace(vm.currentMethod.APIVersion)
	if version == "" && vm.Org != nil {
		version = vm.Org.APIVersion
	}
	if len(version) != 4 || version[2:] != ".0" {
		return false
	}
	return (version[0] == '5' && version[1] >= '0' && version[1] <= '9') ||
		(version[0] == '6' && version[1] >= '0' && version[1] <= '8')
}

// knowledgePicklistRoute selects only the captured anonymous and direct test
// entry routes. Named helpers and versions outside the capture retain the catalog.
func (vm *VM) knowledgePicklistRoute() string {
	if !vm.knowledgePicklistCapturedVersion() {
		return ""
	}
	if entry := vm.testExecutionEntry; entry != nil {
		if !vm.currentTrigger && strings.EqualFold(vm.currentClass, entry.className) && len(vm.callStack) <= entry.depth {
			return "knowledge-test"
		}
		return ""
	}
	if vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger {
		return "knowledge-anonymous"
	}
	return ""
}

// Captured Enterprise describe inventories cover anonymous and named Apex.
func (vm *VM) standardPermissionDescribeOmission(objectName string) string {
	if vm.currentTrigger || (!strings.EqualFold(objectName, "Profile") && !strings.EqualFold(objectName, "PermissionSet")) {
		return ""
	}
	profile, api, _, _ := vm.standardAPI68Context()
	return storage.StandardPermissionDescribeOmission(profile, objectName, api)
}

// The P11 default administrator can read and write Contact.DoNotCall without
// an explicit grant in the captured anonymous and named Apex routes.
func (vm *VM) enterpriseContactDoNotCallDefaultAccess(objectName, fieldName string) bool {
	if vm.Org == nil || vm.currentTrigger || !strings.EqualFold(objectName, "Contact") || !strings.EqualFold(fieldName, "DoNotCall") {
		return false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	api, ok := apexversion.Major(version)
	if !ok || api < 50 || api > 68 {
		return false
	}
	profile, known := vm.standardAPI68Profile()
	return known && profile == "P11" && (api == 62 || api == 67 ||
		storage.IDsEqual(storage.ID(stringField(vm.fieldPermissionPrincipal(), "Id")), storage.DefaultUserID))
}

func (vm *VM) fieldDescribeCacheKey(objectName, fieldName string) describeCacheKey {
	objectKey, fieldKey, exactFeature := storage.StandardFeaturePicklistCanonicalKey(objectName, fieldName)
	if !exactFeature {
		objectKey = strings.ToLower(strings.TrimSpace(objectName))
		fieldKey = strings.ToLower(strings.TrimSpace(fieldName))
	}
	key := vm.describePermissionCacheKey(objectKey, fieldKey)
	// Same-user runAs can change legacy administrator field permissions.
	if strings.HasSuffix(objectKey, "__c") && isCustomSchemaName(fieldKey) {
		api := vm.currentSourceAPIVersion()
		key.LegacyOptionalFieldPolicy = vm.legacyTestOptionalFieldPolicy(api)
		key.AdminOptionalFieldPolicy = adminOptionalFieldPolicyAPI(api)
	}
	// On a custom object an administrator's grant rule differs inside
	// System.runAs (testDescribeNeedsGrant).
	key.InsideRunAs = isCustomSchemaName(fieldKey) && vm.testContext != nil && vm.testContext.RunAsDepth > 0
	featureField := fieldName
	if !exactFeature {
		featureField = strings.TrimSpace(fieldName)
		if dot := strings.LastIndexByte(featureField, '.'); dot >= 0 {
			featureField = featureField[dot+1:]
		}
		if vm.Org != nil && vm.Org.Namespace != "" {
			featureField = storage.StripNamespaceToken(vm.Org.Namespace, featureField)
		}
	}
	key.SavedFieldInventoryAPI = vm.plainDeveloperApexInventoryAPI()
	if key.SavedFieldInventoryAPI == "" && vm.testContext == nil && vm.defaultDeveloperAdministrator() &&
		(vm.developerInputShape(objectName).denyCreate || slices.ContainsFunc(storage.RequiredPicklistNames(objectName, vm.currentMethod.APIVersion), func(name string) bool { return strings.EqualFold(name, fieldName) })) {
		key.SavedFieldInventoryAPI = vm.currentMethod.APIVersion
	}
	if activityWhatIDField(objectName, featureField) && vm.inTopLevelAnonymousSource() && vm.Org != nil {
		profile, _ := vm.standardAPI68Profile()
		key.AnonymousWhatProfile = vm.Org.PlainDescribeProfile(profile)
		api := vm.currentMethod.APIVersion
		if api == "" {
			api = vm.Org.APIVersion
		}
		key.AnonymousWhatAPI, _ = apexversion.Major(api)
	}
	key.TaskWhatReferences = vm.taskWhatReferenceBand(objectName, featureField)
	// The caller's object inventory can hide these WhatId targets even when
	// the captured saved-test reference bands do not apply.
	if activityWhatIDField(objectName, featureField) {
		key.PrivacyWhatReference = vm.allowsStandardObject("PrivacyRTBFRequest")
		key.ApprovalSubmissionWhatReference = vm.allowsStandardObject("ApprovalSubmission")
	}
	key.WhatReferenceAPI = vm.whatReferenceAPI(objectName, featureField)
	if objectKey == "feeditem" && strings.EqualFold(featureField, "ParentId") && vm.plainDeveloperFieldOrderTest() {
		key.FeedParentAPI = vm.currentMethod.APIVersion
	}
	if objectKey == "user" && strings.EqualFold(featureField, "LocaleSidKey") {
		// Pin here so a view cached by an earlier transaction also fixes the
		// source API for the rest of this one.
		key.UserLocaleDescribeAPI = vm.userLocaleDescribeAPI()
		vm.userLocaleDescribePinned, vm.userLocaleDescribePinnedAPI = true, key.UserLocaleDescribeAPI
	}
	if fields := vm.capturedApexSchemaFields(objectKey); len(fields) != 0 {
		if _, captured := fields[strings.ToLower(featureField)]; captured {
			key.CapturedSchemaAPI = vm.currentMethod.APIVersion
			key.MessagingLookupSchema = !vm.Org.HasFeature(project.PlainDeveloperObjectShape)
		}
	}
	if api := vm.capturedApexDescribeAPI(objectName); api != "" {
		if projection := storage.CapturedApexDescribeOrder(objectName, api); projection.HasObservations() {
			key.CapturedApexDescribeAPI = api
		}
	}
	key.LegacyProfileFieldCreateDenied = vm.legacyProfileFieldCreateDenied(objectName, featureField)
	key.CapturedNamePointing, _ = vm.capturedNamePointing(objectName, featureField)
	key.SavedCreateDenied = strings.EqualFold(featureField, "Name") && vm.loyaltyPromotionCreateDenied(objectName)
	key.TestAccountTextFieldGrant = vm.testAccountTextDescribeNeedsGrant(objectName, featureField)
	key.TestCaseTextFieldGrant = vm.testCaseTextDescribeNeedsGrant(objectName, featureField)
	if exactFeature || storage.StandardFeaturePicklistField(objectName, featureField) ||
		objectKey == "name" && strings.EqualFold(featureField, "Type") {
		key.FeatureAPIVersion = vm.knowledgePicklistRoute()
	} else if activityWhatIDField(objectName, featureField) && vm.Org.HasFeature("OrderManagement") && !vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) {
		key.FeatureAPIVersion = vm.globalDescribeAvailabilityKey()
	}
	key.PlainDeveloperProjection = vm.plainDeveloperDescribe(objectName)
	key.TestPicklistAPI = vm.defaultTestPicklistAPI(objectName)
	if strings.EqualFold(featureField, "RowCause") && (objectKey == "accountshare" || objectKey == "consumptionscheduleshare") {
		key.AnonymousRowCause = vm.plainDeveloperAnonymousRowCause()
		key.ArchivedRowCause = key.TestPicklistAPI != 0 && vm.archivedTestRowCause()
	}
	if strings.EqualFold(objectName, "Account") && strings.EqualFold(fieldName, "Tier") {
		key.PlainDeveloperNamed = vm.namedAccountTier()
	}
	if _, measured := developerPicklists[objectKey][fieldKey]; measured {
		key.DeveloperPicklist = vm.defaultDeveloperFieldPrincipal() && vm.Org.Namespace == "" && vm.currentMethod.Namespace == ""
	} else if _, measured := savedDeveloperPicklists[objectKey][fieldKey]; measured {
		key.DeveloperPicklist = vm.plainDeveloperFieldOrderTest()
	}
	key.QuoteReferenceReadDenied = vm.orderQuoteReferenceReadDenied(objectName, featureField)
	key.DeveloperLeadDescribeGrant = vm.developerLeadDescribeRequiresGrant(objectName, featureField)
	key.EnterpriseContactDoNotCall = vm.enterpriseContactDoNotCallDefaultAccess(objectName, featureField)
	key.DeveloperContactPreferenceGrant = vm.developerContactPreferenceField(objectName, featureField) &&
		adminOptionalFieldPolicyAPI(vm.currentMethod.APIVersion)
	key.AnonymousFieldPolicy = key.DeveloperContactPreferenceGrant && vm.anonymousContactRequiresAssignedGrant(objectName, featureField)
	vm.applyStandardAPI68DescribeCacheContext(&key, objectName)
	return key
}

// Saved Apex describe reports these four Profile fields as non-createable
// at APIs 50–52. At 53, the regular field and principal flags apply.
func (vm *VM) legacyProfileFieldCreateDenied(objectName, fieldName string) bool {
	if !strings.EqualFold(objectName, "Profile") ||
		!(apexversion.Range{Since: 50, Until: 53}).Allows(vm.currentSourceExecutionPolicy().APIVersion) {
		return false
	}
	switch strings.ToLower(fieldName) {
	case "userlicenseid", "name", "description", "permissionsapienabled":
		return true
	}
	return false
}

func (vm *VM) describePermissionCacheKey(objectName, fieldName string) describeCacheKey {
	key := describeCacheKey{ObjectName: strings.TrimSpace(objectName), FieldName: strings.TrimSpace(fieldName)}
	if key == (describeCacheKey{}) {
		return key
	}
	if vm == nil || vm.Org == nil {
		return key
	}
	// Ordinary saved callers also use the source API for change event
	// maps and field tokens. NATIVE qualified_members/org.tsv:14-25,30-41.
	if names, _ := changeEventInventory(key.ObjectName, vm.currentMethod.APIVersion); names != nil {
		key.CapturedSchemaAPI = vm.currentMethod.APIVersion
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	if fieldName == "" && (user.Kind == "" || user.Kind == ValueNull) &&
		vm.standardFieldMapChecksGrants(objectName) && vm.anonymousFieldPolicyScope() {
		user = vm.fieldPermissionPrincipal()
	}
	userID := strings.TrimSpace(stringField(user, "Id"))
	profileID := strings.ToLower(strings.TrimSpace(stringField(user, "ProfileId")))
	key.ProfileID = profileID
	key.UserID = strings.ToLower(userID)
	key.PermissionSets = vm.assignedPermissionSetNames(userID)
	// One VM runs a request and the work it queued, which can differ in access.
	key.RequestAccess = vm.restrictedRequestUser()
	return key
}

// Native saved lookup captures describe standard targets in source-version
// order. A project can contribute additional custom targets to the same field.
func capturedReferenceTargets(current, captured []string) []string {
	if captured == nil {
		return current
	}
	targets := slices.Clip(captured)
	for _, name := range current {
		if strings.Contains(name, "__") && !storage.IsKnownStandardObject(name) {
			targets = appendUniqueStringFold(targets, name)
		}
	}
	return targets
}

func describeFieldReferenceTargets(definition storage.ObjectDefinition, field storage.Field) []string {
	referenceTo := append([]string(nil), field.ReferenceTo...)
	if field.Type == storage.FieldReference &&
		hasSuffixFold(definition.APIName, "__c") &&
		describeProviderIDAllowsUserTarget(definition, field) {
		referenceTo = appendUniqueStringFold(referenceTo, "User")
	}
	return referenceTo
}

// activityWhatIDField limits the target filter to the captured fields. Native
// Task.WhatId and Event.WhatId list only global describe objects; other
// polymorphic fields (ContentDocumentLink.LinkedEntityId, FeedItem.ParentId)
// list targets outside it (record_type_shape reference_targets rows).
func activityWhatIDField(objectName, fieldName string) bool {
	return strings.EqualFold(fieldName, "WhatId") && (strings.EqualFold(objectName, "Task") || strings.EqualFold(objectName, "Event"))
}

// Plain Developer anonymous Task.WhatId and Event.WhatId share the
// legacy source-version projection captured for Event.WhatId in saved tests.
// ContactRequest.WhatId's VoiceCall exclusion also applies to ordinary
// transactions, triggers, and anonymous execution in the same Developer org.
func (vm *VM) whatReferenceAPI(objectName, fieldName string) int {
	if !strings.EqualFold(fieldName, "WhatId") || vm.Org == nil || vm.currentAsyncKind != "" ||
		(vm.testContext != nil && vm.testContext.Draining) {
		return 0
	}
	event := strings.EqualFold(objectName, "Event")
	anonymousActivity := activityWhatIDField(objectName, fieldName) && vm.testContext == nil &&
		vm.currentMethod.ClassName == "" && vm.currentClass == "" && !vm.currentTrigger
	if !event && !strings.EqualFold(objectName, "ContactRequest") && !anonymousActivity {
		return 0
	}
	if event && !anonymousActivity && (vm.currentMethod.ClassName == "" || vm.currentTrigger || vm.testContext == nil) {
		return 0
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	major, ok := apexversion.Major(version)
	if !ok || major < 50 || major > 68 {
		return 0
	}
	if anonymousActivity {
		if major < 62 && vm.Org.HasFeature(project.PlainDeveloperObjectShape) && vm.describeAsEnglishUSAdministrator() {
			return major
		}
		return 0
	}
	if !vm.whatReferenceDeveloper() {
		// The full record_type_shape capture also covers the plain Developer
		// settings variant for Event's legacy reference targets.
		if !event || major >= 62 || !vm.Org.HasFeature(project.PlainDeveloperObjectShape) ||
			!vm.describeAsEnglishUSAdministrator() {
			return 0
		}
	}
	return major
}

// Match the Developer signup, org settings and administrator on the captured
// WhatId routes. Identity field maps have a separate set of captured shapes.
func (vm *VM) whatReferenceDeveloper() bool {
	features := vm.Org.Features
	if !developerFieldDescribeFeatures(features, "LightningExperience", "EnableSetPasswordInApi") ||
		vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return false
	}
	password := slices.Contains(features, "EnableSetPasswordInApi")
	locale := vm.currentUserInfoField("LocaleSidKey", "en_US")
	language := vm.currentUserInfoField("LanguageLocaleKey", "en_US")
	switch {
	case strings.EqualFold(locale, "en_US") && strings.EqualFold(language, "en_US"):
		return !password || (strings.EqualFold(vm.firstOrgRecordString("Organization", "Country", "US"), "US") &&
			strings.EqualFold(vm.firstOrgRecordString("Organization", "LanguageLocaleKey", "en_US"), "en_US"))
	case password:
		return false
	case strings.EqualFold(locale, "en_US") && strings.EqualFold(language, "fr"):
		for _, org := range vm.Org.Objects["Organization"].Records {
			if strings.EqualFold(org.Fields["LanguageLocaleKey"].String, "fr") {
				return true
			}
		}
	case strings.EqualFold(locale, "en_CA") && strings.EqualFold(language, "en_US"):
		return !slices.Contains(features, "LightningExperience") &&
			strings.EqualFold(vm.firstOrgRecordString("Organization", "Country", ""), "CA") &&
			strings.EqualFold(vm.firstOrgRecordString("Organization", "LanguageLocaleKey", "en_US"), "en_US")
	}
	return false
}

// availableReferenceTargets drops standard targets the org shape lacks:
// every native Task.WhatId target is in the global describe
// (record_type_shape whatRefInGlobal). Custom targets are kept.
func (vm *VM) availableReferenceTargets(targets []string, taskWhatBand taskWhatReferenceBand, activityWhatAPI int) []string {
	if vm == nil || vm.Org == nil {
		return targets
	}
	out := targets[:0]
	for _, target := range targets {
		if taskWhatBand.omits(target) || (activityWhatAPI > 0 && activityWhatAPI < 62 && storage.ActivityTargetBeforeAPI62(target, activityWhatAPI)) {
			continue
		}
		if hasSuffixFold(target, "__c") || vm.allowsStandardObject(target) {
			out = append(out, target)
		}
	}
	if taskWhatBand == activityWhatReferencesAPI68 && !slices.Contains(out, api68ActivityWhatTarget) {
		if index := slices.Index(out, "Shift"); index >= 0 {
			out = slices.Insert(out, index+1, api68ActivityWhatTarget)
		}
	}
	return out
}

// globalReferenceTargets keeps the reference targets of a saved test's field
// describe in step with that caller's global describe: a standard object the
// global describe lacks is not a target, and a field that refers to feed posts
// lists every feed object the global describe has.
//
// NATIVE describe_reference_targets/org.tsv:2-20 istest 50.0-68.0: every target
// of every field in the global describe is itself a key of the global describe,
// and FeedComment.FeedItemId lists FeedItem and each global *Feed object.
// NATIVE standard_describe_profiles/{P0,PU}/api67: the other FeedItemId and
// FeedEntityId fields list the same feeds. At 50.0 the direct message and email
// content feeds are not targets yet (org.tsv:2).
func (vm *VM) globalReferenceTargets(targets []string, api string) []string {
	if len(targets) == 0 {
		return targets
	}
	globals := vm.globalDescribeMapValue().Coll.GetMap()
	out := make([]string, 0, len(targets))
	post, feed := false, false
	for _, target := range targets {
		if _, listed := globals[mapKey(String(strings.ToLower(target)))]; !listed && storage.IsKnownStandardObject(target) {
			continue
		}
		post = post || target == "FeedItem"
		feed = feed || strings.HasSuffix(target, "Feed")
		out = append(out, target)
	}
	if !post || !feed {
		return out
	}
	for _, token := range globals {
		name := token.Fields["object"].Text
		if !strings.HasSuffix(name, "Feed") || api == "50.0" && (name == "DirectMessageFeed" || name == "EmailContentFeed") {
			continue
		}
		out = append(out, name)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Activity-enabled custom objects appear among the standard Task.WhatId
// targets in API-name order.
func (vm *VM) taskActivityReferenceTargets(targets []string) []string {
	if vm == nil || vm.Org == nil {
		return targets
	}
	for name, state := range vm.Org.Objects {
		if !hasSuffixFold(name, "__c") || !strings.EqualFold(state.Definition.Metadata["enableActivities"], "true") {
			continue
		}
		if slices.ContainsFunc(targets, func(target string) bool { return strings.EqualFold(target, name) }) {
			continue
		}
		lowerName := strings.ToLower(name)
		index := slices.IndexFunc(targets, func(target string) bool { return strings.ToLower(target) > lowerName })
		if index < 0 {
			index = len(targets)
		}
		targets = slices.Insert(targets, index, name)
	}
	return targets
}

type taskWhatReferenceBand uint8

const (
	taskWhatReferencesCurrent   taskWhatReferenceBand = 0
	activityWhatReferencesAPI68 taskWhatReferenceBand = 68
)

// Saved Task.WhatId tests observe different target vectors across APIs 50–62.
// The same band keys the field cache so a describe cannot leak across callers.
func (vm *VM) taskWhatReferenceBand(objectName, fieldName string) taskWhatReferenceBand {
	if activityWhatIDField(objectName, fieldName) && vm.hasPlainDeveloperAPI68ActivityTarget() {
		return activityWhatReferencesAPI68
	}
	if !strings.EqualFold(objectName, "Task") || !strings.EqualFold(fieldName, "WhatId") ||
		vm.Org == nil || !vm.Org.HasFeature(project.PlainDeveloperObjectShape) ||
		vm.testContext == nil || vm.currentMethod.ClassName == "" || vm.currentTrigger {
		return taskWhatReferencesCurrent
	}
	major, _ := apexversion.Major(vm.currentMethod.APIVersion)
	switch {
	case major >= 57 && major <= 58:
		return 57
	case major >= 55 && major <= 56:
		return 55
	case major >= 51 && major <= 54:
		return 51
	case major == 50 || major >= 59 && major < 62:
		return taskWhatReferenceBand(major)
	default:
		return taskWhatReferencesCurrent
	}
}

func (band taskWhatReferenceBand) omits(target string) bool {
	if band == taskWhatReferencesCurrent || band == activityWhatReferencesAPI68 {
		return false
	}
	return storage.ActivityTargetBeforeAPI62(target, int(band))
}

func describeProviderIDAllowsUserTarget(definition storage.ObjectDefinition, field storage.Field) bool {
	if describeProviderIDStem(field.APIName) != "" {
		return true
	}
	fieldStem := normalizedCustomReferenceStem(field.APIName)
	if fieldStem == "" {
		return false
	}
	for name, candidate := range definition.Fields {
		candidateName := candidate.APIName
		if strings.TrimSpace(candidateName) == "" {
			candidateName = name
		}
		candidateStem := describeProviderIDStem(candidateName)
		if candidateStem != "" && candidateStem == fieldStem+"id" {
			return true
		}
	}
	return false
}

func describeProviderIDStem(name string) string {
	stem := normalizedCustomReferenceStem(name)
	if strings.Contains(stem, "providerid") {
		return stem
	}
	return ""
}

func normalizedCustomReferenceStem(name string) string {
	base := storage.StripAnyNamespaceToken(strings.TrimSpace(name))
	base = strings.TrimSuffix(base, "__c")
	base = strings.TrimSuffix(base, "__C")
	base = strings.ToLower(base)
	base = strings.ReplaceAll(base, "_", "")
	return base
}

func appendUniqueStringFold(values []string, value string) []string {
	for _, existing := range values {
		if strings.EqualFold(existing, value) {
			return values
		}
	}
	return append(values, value)
}

// describePlainDeveloperTier preserves the captured descriptor on tokens that
// cross the named helper boundary, without modifying shared cache templates.
func (vm *VM) describePlainDeveloperTier(objectName string) (Value, error) {
	desc, err := vm.buildSyntheticFieldValue(objectName, "Tier", plainDeveloperTierField())
	if err != nil {
		return desc, err
	}
	fields := make(map[string]Value, len(desc.Fields))
	for k, v := range desc.Fields {
		fields[k] = v
	}
	desc.Fields = fields
	desc.Fields["byteLength"] = Int(6)
	desc.Fields["digits"] = Int(0)
	desc.Fields["inlineHelpText"] = Null
	desc.Fields["localName"] = String("Tier")
	desc.Fields["relationshipOrder"] = Null
	token := vm.sObjectFieldTokenFromField(objectName, plainDeveloperTierField())
	token.Fields["__plainDeveloperTier"] = Bool(true)
	desc.Fields["sObjectField"] = token
	return desc, nil
}

// A reference token in a saved test can describe an inventory-only target
// through the same versioned membership check as a global-describe token.
func describeReferenceTokens(names []string, saved bool) Value {
	// The stub type SObject stands for a reference with no named target.
	// NATIVE describe_reference_fields/org.tsv
	if len(names) == 1 && strings.EqualFold(names[0], "SObject") {
		names = nil
	}
	tokens := make([]Value, len(names))
	for i, name := range names {
		if saved {
			tokens[i] = plainTestInventoryTypeToken(name)
		} else {
			tokens[i] = sObjectTypeToken(name)
		}
	}
	return typedList("List<Schema.SObjectType>", tokens...)
}

func applyCapturedRelationshipOrder(desc *Value, observed storage.ApexSchemaFieldObservation) {
	if order := observed.RelationshipOrder; order != nil {
		desc.Fields["relationshipOrder"] = Null
		if order.Value != nil {
			desc.Fields["relationshipOrder"] = Int(*order.Value)
		}
	}
}

func (vm *VM) describeSyntheticFieldValue(objectName, fieldName string, field storage.Field) (Value, error) {
	vm.ensureMetadataCacheGeneration()
	cacheKey := vm.fieldDescribeCacheKey(objectName, fieldName)
	if cached, ok := vm.fieldDescribeCache[cacheKey]; ok {
		return cached, nil
	}
	if cacheKey.SavedFieldInventoryAPI != "" {
		field.APIName = cmp.Or(field.APIName, fieldName)
		storage.ApplyRequiredPicklist(objectName, cacheKey.SavedFieldInventoryAPI, &field)
	}
	desc, err := vm.buildSyntheticFieldValue(objectName, fieldName, field)
	if err == nil {
		observed := vm.capturedApexSchemaFields(objectName)[strings.ToLower(fieldName)]
		applyCapturedRelationshipOrder(&desc, observed)
		if observed.NamePointing != nil {
			desc.Fields["namePointing"] = Bool(*observed.NamePointing)
		}
		if observed.ReferenceTo != nil {
			targets := capturedReferenceTargets(field.ReferenceTo, observed.ReferenceTo)
			desc.Fields["referenceTo"] = describeReferenceTokens(targets, cacheKey.SavedFieldInventoryAPI != "")
		}
		vm.fieldDescribeCache[cacheKey] = keepInCache(desc)
	}
	return desc, err
}

// Token-backed descriptors must not populate the caller's ordinary field cache.
func (vm *VM) buildSyntheticFieldValue(objectName, fieldName string, field storage.Field) (Value, error) {
	observed := vm.capturedApexSchemaFields(objectName)[strings.ToLower(fieldName)]
	observed.Input.Apply(&field)
	if observed.Accessible != nil {
		field.Accessible = observed.Accessible
	}
	if field.APIName == "" {
		field.APIName = fieldName
	}
	desc := Object("Schema.DescribeFieldResult")
	desc.Fields["name"] = String(field.APIName)
	desc.Fields["sObjectName"] = String(objectName)
	label := field.Label
	if label == "" {
		label = field.APIName
	}
	desc.Fields["label"] = String(label)
	desc.Fields["compoundFieldName"] = describeCompoundFieldNameValue(field)
	displayType := field.DisplayType
	if displayType == "" {
		displayType = string(field.Type)
	}
	desc.Fields["type"] = schemaDisplayTypeValue(displayType)
	desc.Fields["soapType"] = schemaSOAPTypeValue(soapTypeForStorageField(field))
	desc.Fields["nillable"] = Bool(storage.FieldFlagValue(field.Nillable, !field.Required))
	if observed.Input != nil {
		desc.Fields["defaultedOnCreate"] = Bool(storage.FieldFlagValue(field.DefaultedOnCreate, false))
		if observed.Input.CheckboxDefault != nil && !field.DefaultValueFromMetadata {
			desc.Fields["defaultValue"] = Bool(*observed.Input.CheckboxDefault)
		}
	}
	desc.Fields["idLookup"] = Bool(field.IDLookup || field.ExternalID)
	desc.Fields["externalId"] = Bool(false)
	desc.Fields["unique"] = Bool(false)
	desc.Fields["encrypted"] = Bool(false)
	desc.Fields["calculated"] = Bool(false)
	desc.Fields["autoNumber"] = Bool(false)
	desc.Fields["nameField"] = Bool(false)
	desc.Fields["custom"] = Bool(false)
	desc.Fields["length"] = Int(int64(describeFieldLength(field)))
	desc.Fields["precision"] = Int(int64(describeFieldPrecision(field)))
	desc.Fields["scale"] = Int(int64(describeFieldScale(field)))
	desc.Fields["htmlFormatted"] = Bool(false)
	if field.RelationshipName == "" {
		desc.Fields["relationshipName"] = Null
	} else {
		desc.Fields["relationshipName"] = String(field.RelationshipName)
	}
	desc.Fields["referenceTo"] = describeReferenceTokens(field.ReferenceTo, vm.plainDeveloperApexInventoryAPI() != "")
	desc.Fields["picklistValues"] = List()
	desc.Fields["sObjectType"] = sObjectTypeToken(objectName)
	desc.Fields["sortable"] = Bool(storage.FieldFlagValue(field.Sortable, describeFieldSortable(field)))
	desc.Fields["accessible"] = Bool(storage.FieldFlagValue(field.Accessible, true) && vm.currentUserDescribeFieldPermission(objectName, field.APIName, "isAccessible"))
	desc.Fields["createable"] = Bool(storage.FieldFlagValue(field.Createable, false) && vm.currentUserDescribeFieldPermission(objectName, field.APIName, "isCreateable"))
	desc.Fields["updateable"] = Bool(storage.FieldFlagValue(field.Updateable, false) && vm.currentUserDescribeFieldPermission(objectName, field.APIName, "isUpdateable"))
	desc.Fields["filterable"] = Bool(storage.FieldFlagValue(field.Filterable, true))
	desc.Fields["groupable"] = Bool(storage.FieldFlagValue(field.Groupable, true))
	desc.Fields["aggregatable"] = Bool(storage.FieldFlagValue(field.Aggregatable, true))
	desc.Fields["permissionable"] = Bool(storage.FieldFlagValue(field.Permissionable, !vm.customFieldHasIntrinsicAccess(objectName, field.APIName)) && (!knowledgeArticleObject(objectName) || isCustomSchemaName(field.APIName)))
	desc.Fields["deprecatedAndHidden"] = Bool(storage.FieldFlagValue(field.DeprecatedAndHidden, false))
	token := vm.sObjectFieldTokenFromField(objectName, field)
	desc.Fields["sObjectField"] = token
	if observed.SearchPrefilterable != nil {
		desc.Fields["searchPrefilterable"] = Bool(*observed.SearchPrefilterable)
	}
	vm.completeDescribeFieldResult(&desc, objectName, field)
	return desc, nil
}

func syntheticSObjectSystemField(fieldName string) (storage.Field, bool) {
	switch {
	case strings.EqualFold(fieldName, "Id"):
		return storage.Field{APIName: "Id", Label: "ID", Type: storage.FieldID, DisplayType: "ID"}, true
	case strings.EqualFold(fieldName, "CreatedDate"):
		return storage.Field{APIName: "CreatedDate", Label: "Created Date", Type: storage.FieldDateTime, DisplayType: "DATETIME"}, true
	case strings.EqualFold(fieldName, "CreatedById"):
		return storage.Field{APIName: "CreatedById", Label: "Created By ID", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy"}, true
	case strings.EqualFold(fieldName, "LastModifiedDate"):
		return storage.Field{APIName: "LastModifiedDate", Label: "Last Modified Date", Type: storage.FieldDateTime, DisplayType: "DATETIME"}, true
	case strings.EqualFold(fieldName, "LastModifiedById"):
		return storage.Field{APIName: "LastModifiedById", Label: "Last Modified By ID", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"}, true
	case strings.EqualFold(fieldName, "LastActivityDate"):
		return storage.Field{APIName: "LastActivityDate", Label: "Last Activity", Type: storage.FieldDate, DisplayType: "DATE", Createable: storage.BoolFlag(false), Updateable: storage.BoolFlag(false), Permissionable: storage.BoolFlag(false)}, true
	case strings.EqualFold(fieldName, "SystemModstamp"):
		return storage.Field{APIName: "SystemModstamp", Label: "System Modstamp", Type: storage.FieldDateTime, DisplayType: "DATETIME"}, true
	case strings.EqualFold(fieldName, "OwnerId"):
		return storage.Field{APIName: "OwnerId", Label: "Owner ID", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"User"}, RelationshipName: "Owner"}, true
	case strings.EqualFold(fieldName, "RecordTypeId"):
		return storage.Field{APIName: "RecordTypeId", Label: "Record Type ID", Type: storage.FieldReference, DisplayType: "REFERENCE", ReferenceTo: []string{"RecordType"}, RelationshipName: "RecordType"}, true
	case strings.EqualFold(fieldName, "EventUuid"):
		return storage.Field{APIName: "EventUuid", Label: "Event UUID", Type: storage.FieldString, DisplayType: "STRING", Length: 36, Createable: storage.BoolFlag(false), Updateable: storage.BoolFlag(false)}, true
	case strings.EqualFold(fieldName, "IsDeleted"):
		return storage.Field{APIName: "IsDeleted", Label: "Deleted", Type: storage.FieldBoolean, DisplayType: "BOOLEAN"}, true
	default:
		return storage.Field{}, false
	}
}

func (vm *VM) describeObjectName(name string) string {
	if vm == nil || vm.Org == nil {
		return name
	}
	if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" {
		if namespaced := storage.NamespaceTokenName(namespace, name); namespaced != name {
			return namespaced
		}
	}
	return storage.NamespaceTokenName(vm.Org.Namespace, name)
}

func (vm *VM) describeFieldName(name string) string {
	if vm == nil {
		return name
	}
	if !isCustomSchemaName(name) && !hasSuffixFold(name, "__mdt") {
		return name
	}
	if hasNamespaceTokenInSchemaName(name) {
		return name
	}
	if namespace := strings.TrimSpace(vm.currentCallerNamespace()); namespace != "" {
		return namespace + "__" + name
	}
	if vm.Org == nil || vm.Org.Namespace == "" {
		return name
	}
	return vm.Org.Namespace + "__" + name
}

// describeFieldNameOn is describeFieldName for a field of a known object: an
// unqualified name that has a namespaced twin on that object keeps its bare
// spelling inside a managed class, where the qualified spelling already names
// the packaged field (managed_set_options_standard native rows: the package
// class's getMap holds collide__c and <ns>__collide__c, and the local field's
// getName stays Collide__c).
func (vm *VM) describeFieldNameOn(objectName, apiName string) string {
	name := vm.describeFieldName(apiName)
	if name == apiName || vm == nil || vm.Org == nil || objectName == "" {
		return name
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return name
	}
	// On standard objects package-owned fields already carry their namespace.
	// A subscriber-local declaration does not acquire the caller's prefix.
	if storage.IsKnownStandardObject(canonical) && vm.Org.Namespace == "" {
		return apiName
	}
	if _, twin := vm.Org.Objects[canonical].Definition.Fields[name]; twin {
		return apiName
	}
	return name
}

func hasNamespaceTokenInSchemaName(name string) bool {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	return first > 0 && first < last
}

func describeFieldWithSystemOverlay(field storage.Field) storage.Field {
	systemField, ok := syntheticSObjectSystemField(field.APIName)
	if !ok {
		return field
	}
	if field.Type == storage.FieldID && strings.EqualFold(field.APIName, "Id") {
		// FieldKey 003/007/011/016: preserve the declared identity facet
		// rather than replacing it with the synthetic descriptor's zero value.
		systemField.IDLookup = field.IDLookup
	}
	if field.Label != "" {
		systemField.Label = field.Label
	}
	if field.Length != 0 {
		systemField.Length = field.Length
	}
	if field.Nillable != nil {
		systemField.Nillable = field.Nillable
	}
	if field.DefaultedOnCreate != nil {
		systemField.DefaultedOnCreate = field.DefaultedOnCreate
	}
	if field.Createable != nil {
		systemField.Createable = field.Createable
	}
	if field.Updateable != nil {
		systemField.Updateable = field.Updateable
	}
	if field.Permissionable != nil {
		systemField.Permissionable = field.Permissionable
	}
	if field.Filterable != nil {
		systemField.Filterable = field.Filterable
	}
	if field.Groupable != nil {
		systemField.Groupable = field.Groupable
	}
	if field.Sortable != nil {
		systemField.Sortable = field.Sortable
	}
	if len(field.ReferenceTo) != 0 {
		systemField.ReferenceTo = append([]string(nil), field.ReferenceTo...)
	}
	if field.RelationshipName != "" {
		systemField.RelationshipName = field.RelationshipName
	}
	return systemField
}

func syntheticSchemaField(fieldName string) storage.Field {
	fieldName = strings.TrimSpace(fieldName)
	if dot := strings.LastIndex(fieldName, "."); dot >= 0 && dot+1 < len(fieldName) {
		fieldName = fieldName[dot+1:]
	}
	if fieldName == "" || (!apexIdentifierStartsUpper(fieldName) && !isCustomFieldOrRelationshipType(fieldName)) {
		return storage.Field{}
	}
	return storage.Field{APIName: fieldName, Label: fieldName, Type: storage.FieldAny}
}

func (vm *VM) syntheticSchemaFieldForObject(objectName, fieldName string) storage.Field {
	field := syntheticSchemaField(fieldName)
	return field
}

func emptySObjectFieldDescribe(objectName string) Value {
	desc := Object("Schema.DescribeFieldResult")
	desc.Fields["name"] = String("")
	desc.Fields["sObjectName"] = String(objectName)
	desc.Fields["label"] = String("")
	desc.Fields["localName"] = String("")
	desc.Fields["compoundFieldName"] = Null
	desc.Fields["type"] = String("")
	desc.Fields["soapType"] = schemaSOAPTypeValue("xsd:string")
	desc.Fields["nillable"] = Bool(true)
	desc.Fields["externalId"] = Bool(false)
	desc.Fields["unique"] = Bool(false)
	desc.Fields["encrypted"] = Bool(false)
	desc.Fields["calculated"] = Bool(false)
	desc.Fields["autoNumber"] = Bool(false)
	desc.Fields["nameField"] = Bool(false)
	desc.Fields["custom"] = Bool(false)
	desc.Fields["length"] = Int(0)
	desc.Fields["precision"] = Int(0)
	desc.Fields["scale"] = Int(0)
	desc.Fields["htmlFormatted"] = Bool(false)
	desc.Fields["defaultValue"] = Null
	desc.Fields["defaultValueFormula"] = Null
	desc.Fields["defaultedOnCreate"] = Bool(false)
	desc.Fields["accessible"] = Bool(true)
	desc.Fields["createable"] = Bool(false)
	desc.Fields["updateable"] = Bool(false)
	desc.Fields["filterable"] = Bool(true)
	desc.Fields["groupable"] = Bool(true)
	desc.Fields["sortable"] = Bool(true)
	desc.Fields["aggregatable"] = Bool(true)
	desc.Fields["permissionable"] = Bool(true)
	desc.Fields["deprecatedAndHidden"] = Bool(false)
	desc.Fields["relationshipName"] = Null
	desc.Fields["referenceTo"] = List()
	desc.Fields["picklistValues"] = List()
	completeDescribeFieldResultDefaults(&desc)
	return desc
}

func (vm *VM) completeDescribeFieldResult(desc *Value, objectName string, field storage.Field) {
	if desc == nil {
		return
	}
	if desc.Fields == nil {
		desc.Fields = map[string]Value{}
	}
	if _, ok := desc.Fields["sObjectType"]; !ok {
		desc.Fields["sObjectType"] = sObjectTypeToken(objectName)
	}
	if _, ok := desc.Fields["sObjectField"]; !ok {
		desc.Fields["sObjectField"] = vm.sObjectFieldTokenFromField(objectName, field)
	}
	completeDescribeFieldResultDefaults(desc)
	vm.replayDescribeFieldFlags(desc, objectName, field)
}

func completeDescribeFieldResultDefaults(desc *Value) {
	if desc == nil {
		return
	}
	if desc.Fields == nil {
		desc.Fields = map[string]Value{}
	}
	// controllerValues allocates one value reference per call whether or not
	// it is kept, as the map literal did; reference counts are observable.
	controllerValues := typedMap("Map<String,Integer>")
	for i := range describeFieldScalarDefaults {
		entry := &describeFieldScalarDefaults[i]
		if _, ok := desc.Fields[entry.name]; !ok {
			desc.Fields[entry.name] = entry.value
		}
	}
	if _, ok := desc.Fields["controllerValues"]; !ok {
		desc.Fields["controllerValues"] = controllerValues
	}
}

// describeFieldScalarDefaults holds the immutable defaults of a field describe.
// Every value is a scalar or Null, so entries are safe to copy into any result.
var describeFieldScalarDefaults = []struct {
	name  string
	value Value
}{
	{"aiPredictionField", Bool(false)},
	{"cascadeDelete", Bool(false)},
	{"controller", Null},
	{"dataTranslationEnabled", Null},
	{"defaultedOnCreate", Bool(false)},
	{"defaultValue", Null},
	{"defaultValueFormula", Null},
	{"dependentPicklist", Bool(false)},
	{"displayLocationInDecimal", Bool(false)},
	{"filteredLookupInfo", Null},
	{"formulaTreatNullNumberAsZero", Bool(false)},
	{"highScaleNumber", Bool(false)},
	{"inlineHelpText", String("")},
	{"localName", Null},
	{"mask", Null},
	{"maskType", Null},
	{"queryByDistance", Bool(false)},
	{"referenceTargetField", Null},
	{"relationshipOrder", Int(0)},
	{"restrictedDelete", Bool(false)},
	{"searchPrefilterable", Bool(false)},
	{"writeRequiresMasterRead", Bool(false)},
}

// Separate reference identities from backing pointers. The mask preserves
// kind-sensitive visits even for host values sharing an identity across kinds.
type heapVisitSet struct {
	trigger        *triggerHeap
	triggerReads   map[*bool]bool
	recordText     int
	deferredRows   []Value        // original fields awaiting retained-list reachability
	recordAccount  *heapAccount   // track order-dependent record text while pricing a leaf
	account        *heapAccount   // live roots already priced before walking a suspended caller
	regexEdges     regexHeapEdges // edges ignored in that sample
	describeShares []*describeShareCache
	staticWalk     *heapStaticWalk
	captureStatic  bool
	conflict       bool
	refs           map[uint64]uint64
	pointers       map[uintptr]uint8
	// Explicit samples identify every nonempty string span. Statement
	// checks identify long spans and mark them for the heap cache.
	strings         map[heapStringKey]struct{}
	staticStrings   map[heapStringKey]struct{}
	long            bool
	sampleStrings   bool
	enforcing       bool
	literals        map[string]bool
	loads           map[string]bool
	describedFields map[[2]string]bool
	scalarIDs       map[*bool]bool
	savedIDs        map[uint64]string
	ownTexts        bool // counts a long text at every holder
	entryRecords    bool
	// nativeValues prices records and describes as native samples do.
	nativeValues  bool
	savedEntry    bool
	emptyServices bool
	describeReads *heapDescribeRead
	heapQuery     int
	parents       map[heapParentKey]bool
	queryNames    map[uint64]heapRetainedNames
	queryIDTexts  map[uint64]string
	queue         []heapQueued
	sortAll       bool            // orders every queue, to verify orderFree
	describeSize  func(Value) int // the size of the keys a platform describe map shows
	nativeSample  bool
	enumTypes     map[string]struct{}
}

const (
	heapListBit uint8 = 1 << iota
	heapSetBit
	heapMapBit
	heapObjectBit
)

func newHeapVisitSet() *heapVisitSet { return &heapVisitSet{refs: make(map[uint64]uint64)} }
func (s *heapVisitSet) size() int {
	return len(s.refs) + len(s.pointers) + len(s.strings) + len(s.enumTypes) + len(s.triggerReads)
}
func (s *heapVisitSet) clear() {
	s.trigger = nil
	s.recordText = 0
	clear(s.deferredRows)
	s.deferredRows = s.deferredRows[:0]
	s.recordAccount = nil
	clear(s.triggerReads)
	s.account, s.regexEdges = nil, nil
	s.describeShares = nil
	clear(s.refs)
	clear(s.pointers)
	clear(s.strings)
	s.staticStrings = nil
	s.staticWalk = nil
	s.captureStatic = false
	s.conflict = false
	clear(s.enumTypes)
	s.long = false
	s.sampleStrings = false
	s.enforcing = false
	s.literals = nil
	s.loads = nil
	s.describedFields = nil
	s.scalarIDs = nil
	s.savedIDs = nil
	s.entryRecords = false
	s.savedEntry, s.emptyServices = false, false
	s.nativeValues, s.describeReads, s.heapQuery, s.sortAll = false, nil, 0, false
	clear(s.parents)
	s.queryNames, s.queryIDTexts = nil, nil
	clear(s.queue)
	s.queue, s.describeSize = s.queue[:0], nil
	s.nativeSample = false
}

// One word covers sixteen consecutive identities, with four independent
// kind bits per identity. Sparse or host-supplied refs use the same mapping.
func (s *heapVisitSet) visitRef(ref uint64, bit uint8) bool {
	if s.account != nil {
		var kind ValueKind
		switch bit {
		case heapObjectBit:
			kind = ValueObject
		case heapListBit:
			kind = ValueList
		case heapMapBit:
			kind = ValueMap
		case heapSetBit:
			kind = ValueSet
		}
		if s.accounted(heapPart{kind: kind, ref: ref}) {
			return true
		}
	}
	page := ref >> 4
	bitAt := uint64(bit) << ((ref & 15) * 4)
	word := s.refs[page]
	if word&bitAt != 0 {
		return true
	}
	s.refs[page] = word | bitAt
	return false
}

func (s *heapVisitSet) visited(v Value, bit uint8) bool {
	if s.staticWalk != nil && !s.conflict && v.Ref == 0 && v.mapKeySetSource == nil && v.Type != "JSONParser" && v.Type != jsonParserPackedType {
		return s.visitedBacking(v, bit)
	}
	if s.staticWalk != nil && !s.conflict {
		shared, compatible := s.staticWalk.view(v, s.captureStatic)
		if !compatible {
			s.conflict = true
		} else if s.captureStatic {
			s.staticWalk.record(v, bit)
			visited := s.visitRef(v.Ref, bit)
			if visited && !shared {
				s.conflict = true // A local already claimed this part of the static graph.
			}
			return visited
		} else if shared {
			return true
		}
	}
	if v.Ref != 0 {
		return s.visitRef(v.Ref, bit)
	}
	return s.visitPointer(v, bit)
}

// visitedBacking is visited for a container without an identity while a
// static snapshot is captured or reused.
func (s *heapVisitSet) visitedBacking(v Value, bit uint8) bool {
	ptr := heapBackingPointer(v, bit)
	if ptr == 0 {
		return false
	}
	shared, compatible := s.staticWalk.backingView(v, bit, ptr, s.captureStatic)
	switch {
	case !compatible:
		s.conflict = true
	case s.captureStatic:
		s.staticWalk.record(v, bit)
		visited := s.visitPointer(v, bit)
		if visited && !shared {
			s.conflict = true // A local already claimed this part of the static graph.
		}
		return visited
	case shared:
		return true
	}
	return s.visitPointer(v, bit)
}

func heapBackingPointer(v Value, bit uint8) uintptr {
	switch bit {
	case heapObjectBit:
		return heapMapAddr(v.Fields)
	case heapMapBit:
		return heapMapAddr(v.Coll.GetMap())
	case heapListBit:
		if len(v.Coll.GetList()) > 0 {
			return reflect.ValueOf(v.Coll.GetList()).Pointer()
		}
	case heapSetBit:
		if len(v.Coll.GetSet()) > 0 {
			return reflect.ValueOf(v.Coll.GetSet()).Pointer()
		}
	}
	return 0
}

func (s *heapVisitSet) visitPointer(v Value, bit uint8) bool {
	ptr := heapBackingPointer(v, bit)
	if ptr == 0 {
		return false
	}
	if s.pointers == nil {
		s.pointers = make(map[uintptr]uint8)
	}
	mask := s.pointers[ptr]
	if mask&bit != 0 {
		return true
	}
	s.pointers[ptr] = mask | bit
	return false
}

// Native owner-side custom-object rows expose qualified global-describe keys;
// local names still resolve through schema tokens, outside this map.
func (vm *VM) ownedNamespacedCustomGlobalDescribe(name string) bool {
	if vm.Org == nil || vm.Org.Namespace == "" || !hasSuffixFold(name, "__c") {
		return false
	}
	return vm.ownedNamespacedCustomGlobalDescribeForCaller(name, vm.currentCallerNamespace())
}

// ownedNamespacedCustomGlobalDescribeForCaller is ownedNamespacedCustomGlobalDescribe
// with the caller namespace already resolved; one global describe call resolves
// it once for every key instead of once per key.
func (vm *VM) ownedNamespacedCustomGlobalDescribeForCaller(name, caller string) bool {
	if vm.Org == nil || vm.Org.Namespace == "" || !hasSuffixFold(name, "__c") {
		return false
	}
	if caller != "" && !strings.EqualFold(caller, vm.Org.Namespace) {
		return false
	}
	prefix, qualified := namespaceTokenPrefix(name)
	if !qualified || !strings.EqualFold(prefix, vm.Org.Namespace) {
		return false
	}
	object, exists := vm.Org.Objects[name]
	return exists && !storage.IsCustomSettingDefinition(object.Definition)
}

func (vm *VM) ownedGlobalDescribeLocalKey(key, resolved string) bool {
	if vm.Org == nil || vm.Org.Namespace == "" {
		return false
	}
	return vm.ownedGlobalDescribeLocalKeyForCaller(key, resolved, vm.currentCallerNamespace())
}

func (vm *VM) ownedGlobalDescribeLocalKeyForCaller(key, resolved, caller string) bool {
	if vm.Org == nil || vm.Org.Namespace == "" {
		return false
	}
	_, qualified := namespaceTokenPrefix(strings.TrimSpace(key))
	if qualified {
		return false
	}
	if hasSuffixFold(resolved, "__Share") {
		resolved = resolved[:len(resolved)-len("__Share")] + "__c"
	} else if hasSuffixFold(resolved, "__ChangeEvent") {
		resolved = resolved[:len(resolved)-len("__ChangeEvent")] + "__c"
	}
	// Only a __c object qualifies, and resolution keeps the suffix. Skipping
	// the lookup for other names keeps it from installing every owed object
	// of a lazy spread.
	if !hasSuffixFold(resolved, "__c") {
		return false
	}
	if canonical, ok := vm.resolveObjectNameForCaller(resolved, caller); ok {
		resolved = canonical
	}
	return vm.ownedNamespacedCustomGlobalDescribeForCaller(resolved, caller)
}

// customMetadataFieldDescribeFlags applies the native describe flags of a
// custom metadata type field (cmdt_describe_flags): no field is createable,
// updateable or permissionable, and the system fields carry their own lengths,
// nillability and defaults.
func customMetadataFieldDescribeFlags(desc *Value, definition storage.ObjectDefinition, field storage.Field, namedMetadata bool) {
	if desc == nil || desc.Fields == nil || !storage.IsCustomMetadataDefinition(definition) {
		return
	}
	desc.Fields["createable"] = Bool(false)
	desc.Fields["updateable"] = Bool(false)
	desc.Fields["permissionable"] = Bool(false)
	setLength := func(length int64) { desc.Fields["length"] = Int(length) }
	switch strings.ToLower(field.APIName) {
	case "id":
		desc.Fields["nillable"] = Bool(false)
		desc.Fields["defaultedOnCreate"] = Bool(true)
		desc.Fields["idLookup"] = Bool(true)
		setLength(18)
	case "developername":
		desc.Fields["nillable"] = Bool(false)
		desc.Fields["defaultedOnCreate"] = Bool(true)
		desc.Fields["nameField"] = Bool(true)
		setLength(40)
	case "masterlabel":
		desc.Fields["nillable"] = Bool(false)
		setLength(40)
	case "label":
		desc.Fields["nillable"] = Bool(true)
		setLength(40)
	case "language":
		desc.Fields["nillable"] = Bool(false)
		desc.Fields["restrictedPicklist"] = Bool(true)
		setLength(40)
	case "namespaceprefix":
		desc.Fields["nillable"] = Bool(true)
		setLength(15)
	case "qualifiedapiname":
		desc.Fields["nillable"] = Bool(true)
		setLength(70)
	case "systemmodstamp":
		desc.Fields["nillable"] = Bool(false)
		desc.Fields["defaultedOnCreate"] = Bool(true)
	default:
		if namedMetadata {
			setLength(255)
		}
		if field.Type == storage.FieldReference && !namedMetadata {
			desc.Fields["restrictedDelete"] = Bool(true)
		}
	}
}

// dynamicDataCaptureAbsent reports whether the org is the default Developer
// shape, where DynamicDataCapture is not yet api accessible before API 62.
func (vm *VM) dynamicDataCaptureAbsent() bool {
	return (vm.Org.HasFeature(project.PlainDeveloperObjectShape) || vm.Org.HasFeature(project.UnspecifiedStandardFieldShape)) &&
		!vm.Org.HasFeature("LightningExperience")
}
