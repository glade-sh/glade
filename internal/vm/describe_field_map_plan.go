package vm

import (
	"maps"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// sObjectFieldMapPlan holds what the code that describes an object decides about
// its field map: the API version, the namespace, the route and the user. With a
// plan the map comes out the same whenever it is built.
type sObjectFieldMapPlan struct {
	name       string
	definition storage.ObjectDefinition // prepared for the describe
	held       storage.ObjectDefinition // as the org holds it
	fieldNames []string                 // in traversal order; nil sorts them by name

	callerNamespace, apiVersion string

	omitCustomMetadataStamp, omitViewAllFields bool
	omittedPermissionField, omittedQuoteField  string
	omittedInputField                          string
	featureVersion                             string
	capturedFields                             map[string]storage.ApexSchemaFieldObservation
	projection                                 storage.ApexDescribeFieldMap
	namedSource, anonymousPolicy               bool
	grantUser                                  storage.Record
	omitAccountPortal, omitIdentityPicklists   bool
	omitDeveloperPicklists, omitMasterLookup   bool
	picklistAPI, developerAPI                  int
	newObject, namedReference, accountTier     bool
	orderCatalog                               string
	savedInventory                             []string
}

func (vm *VM) planSObjectFieldMap(name string, definition storage.ObjectDefinition) sObjectFieldMapPlan {
	plan := sObjectFieldMapPlan{
		name: name, definition: definition,
		callerNamespace: strings.TrimSpace(vm.currentCallerNamespace()), apiVersion: vm.currentMethod.APIVersion,
	}
	if vm.Org != nil {
		plan.held = vm.Org.Objects[name].Definition
	}
	if definition.Metadata[plainTestInventoryTokenField] == agentHealthAlertEvent {
		return plan
	}
	if isCustomSchemaName(name) || strings.EqualFold(name, "Task") || strings.EqualFold(name, "Account") {
		plan.fieldNames = slices.AppendSeq(make([]string, 0, len(definition.Fields)), maps.Keys(definition.Fields))
		vm.sortDescribeFieldNames(name, definition, plan.fieldNames)
	}
	if shape := vm.developerInputShape(name); shape.field != "" && !definition.CompleteFieldSnapshot {
		if shape.since == 0 || apexversion.Before(plan.apiVersion, shape.since) {
			plan.omittedInputField = shape.field
		}
	}
	plan.omitCustomMetadataStamp = vm.omitCustomMetadataSystemModstamp(definition)
	plan.omitViewAllFields = vm.omitPermissionViewAllFields(name, 50)
	plan.omittedPermissionField = vm.standardPermissionDescribeOmission(name)
	if vm.inTopLevelAnonymousSource() {
		if field := orderQuoteReference(name); field != "" &&
			!storage.StandardFieldPolicyPreservesConfiguredField(definition, field) && vm.orderQuoteReferenceReadDenied(name, field) {
			plan.omittedQuoteField = field
		}
	}
	plan.featureVersion = vm.featureDescribeVersion(name)
	plan.capturedFields = vm.capturedApexSchemaFields(name)
	plan.projection = vm.apexFieldMapProjection(name)
	if name == anomalyEvent && vm.hasSavedAnomalyEvent() {
		storage.VisitStandardRESTDescribeFields(name, "67.0", nil, func(field string) {
			plan.projection.CatalogOrder = append(plan.projection.CatalogOrder, strings.ToLower(field))
		})
	}
	plan.namedSource = vm.featureNamedSource(name)
	anonymous := vm.anonymousFieldPolicyScope()
	plan.anonymousPolicy = anonymous && (vm.ordinaryCustomPermissionObject(name) || vm.hasAnonymousGrantStandardFields(name))
	if anonymous && vm.standardFieldMapChecksGrants(name) {
		plan.grantUser, _ = vm.findOrgRecord("User", storage.ID(vm.currentUserID()))
	}
	plan.omitAccountPortal = vm.omitAccountPortalDescribeField(name)
	plan.omitIdentityPicklists = vm.omitIdentityPicklistFields(name)
	plan.omitDeveloperPicklists = vm.omitsDeveloperPicklistFields(name)
	plan.picklistAPI = vm.defaultTestPicklistAPI(name)
	// Catalog-only field maps also expose RecordTypeId through synthetic lookup.
	plainIdea := strings.EqualFold(name, "Idea") && vm.Org.HasFeature(project.PlainDeveloperObjectShape) && !vm.canSynthesizeSObjectFieldMapField(name)
	plan.omitMasterLookup = plainIdea || vm.omitPrivacyRequestRecordType(name)
	plan.developerAPI = vm.developerApexPermissionInventoryAPI(name)
	plan.newObject = vm.isStandardAPI68NewObject(name)
	if plan.namedReference = vm.isNamedApexReferenceDescribe(definition.APIName); plan.namedReference {
		// Code that runs with sharing sees no field of these objects.
		plan.definition.Fields = nil
		if vm.namedApexReferenceReflectionAvailable() {
			plan.definition.Fields = definition.Fields
			for _, field := range storage.NamedApexReferenceObjectFields(name) {
				plan.fieldNames = append(plan.fieldNames, field.APIName)
			}
		}
	}
	plan.accountTier = strings.EqualFold(name, "Account") && vm.namedAccountTier()
	plan.orderCatalog = vm.developerFieldOrderCatalog(name)
	plan.savedInventory, _ = vm.describeFieldInventory(name)
	if plan.savedInventory == nil && !definition.CompleteFieldSnapshot {
		plan.savedInventory, _ = changeEventInventory(name, plan.apiVersion)
	}
	return plan
}

func (vm *VM) describeSObjectFieldMap(name string, definition storage.ObjectDefinition) Value {
	plan := vm.planSObjectFieldMap(name, definition)
	return vm.buildSObjectFieldMap(&plan)
}

// sObjectFieldMapBuilds counts built field maps, so that tests can prove which
// describes build none.
var sObjectFieldMapBuilds atomic.Uint64

// pendingFieldMap is the field map of a describe result that nothing has asked
// for. It takes hundreds of tokens and thousands of keys, and most code reads a
// label, a prefix or a permission of the object. A test that describes every
// object of the org built 450 MB of maps for that.
//
// The wrapper holds a map value with the pending map in its descriptor. Code
// that reads a collection normalises it first (currentMapKeySet), which builds
// the map, and so does the exit to Apex (privateDescribeFieldMap).
type pendingFieldMap struct {
	vm   *VM
	plan sObjectFieldMapPlan
	// make is vm.buildSObjectFieldMap. A call by name would close an
	// initialization cycle through the readers that normalise a collection.
	make func(*sObjectFieldMapPlan) Value
	// share, key and source name the entry other VMs of the run can use. share
	// is nil for a map of this VM's own.
	share  *describeShareCache
	key    describeShareFieldMapKey
	source uintptr

	placed bool // a wrapper holds the placeholder
	built  bool
	fields Value
}

// placeholder returns the map value that stands for the pending map.
func (p *pendingFieldMap) placeholder() Value {
	p.placed = true
	p.vm.pendingFieldMaps = append(p.vm.pendingFieldMaps, p)
	return Value{
		Kind: ValueMap, Type: "Schema.SObjectFieldMap", Runtime: "sobjectfieldmap:" + p.plan.name, Ref: newValueRef(),
		mapKeySetSource: &mapKeySetBacking{pending: p},
	}
}

// build returns the map as the describe would have built it.
func (p *pendingFieldMap) build() Value {
	if p.built {
		return p.fields
	}
	vm := p.vm
	if p.placed {
		// Other code may be running by now. The rest of what the map depends
		// on is in the plan.
		method, trigger := vm.currentMethod, vm.currentTrigger
		vm.currentMethod = Method{SourceContextBound: true, Namespace: p.plan.callerNamespace, APIVersion: p.plan.apiVersion}
		vm.currentTrigger = false
		vm.typeContextNow = nil
		defer func() { vm.currentMethod, vm.currentTrigger, vm.typeContextNow = method, trigger, nil }()
	}
	shared := false
	if p.share != nil {
		p.fields, shared = vm.sharedFieldMap(p.share, p.key, p.source, func() Value { return p.make(&p.plan) })
	}
	if !shared {
		p.fields = keepMapInCache(p.make(&p.plan))
	}
	p.built, p.plan, p.share, p.key = true, sObjectFieldMapPlan{}, nil, describeShareFieldMapKey{}
	return p.fields
}

// pendingFieldMap returns the field map that value stands for, or nil.
func (value Value) pendingFieldMap() *pendingFieldMap {
	if value.Kind != ValueMap || value.mapKeySetSource == nil {
		return nil
	}
	return value.mapKeySetSource.pending
}

// buildPendingFieldMaps builds what is left before the schema changes. A
// describe result shows the schema of the time it was taken.
func (vm *VM) buildPendingFieldMaps() {
	for _, pending := range vm.pendingFieldMaps {
		pending.build()
	}
	vm.pendingFieldMaps = nil
}
