package server

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) plainActivityReferenceProfile() string {
	if s.Org == nil {
		return ""
	}
	profile, _ := storage.StandardAPI68DescribeProfile(s.Org.ResolvedFeaturesReadOnly())
	return s.Org.PlainDescribeProfile(profile)
}

// capturedScorecardChildOmitted reports the catalog Scorecard children absent
// from the captured REST describe at API 62.0 and 67.0. The capture omits the
// routing edge on every profile and both AI lookups on the Enterprise profile.
// The catalog itself is the API 66.0 response and omits none of them.
func capturedScorecardChildOmitted(version, profile, child, field string) bool {
	if version != "v62.0" && version != "v67.0" {
		return false
	}
	switch child + "." + field {
	case "PendingServiceRoutingInteractionInfo.TargetObjectId":
		return true
	case "AIInsightValue.SobjectLookupValueId", "AIRecordInsight.TargetId":
		return profile == "P11"
	}
	return false
}

// These catalog definitions are deliberately absent from the installed
// spread core. The standard_describe_profiles captures list them in REST.
var deferredRESTDescribeObjects = []string{
	"AccountContactRole", "AssetAttribute", "AttributePicklistValue",
	"ContactFeed", "ContactHistory", "ContentVersionHistory",
	"ContractContactRole", "ContractFeed", "ContractHistory", "Product2Feed",
	"Product2History", "ProductEntitlementTemplate", "ProductServiceCampaignItemStatus",
	"ProductServiceCampaignStatus", "WorkAccess",
}

var enterpriseOmittedDeferredRESTObjects = []string{
	"AssetAttribute", "AttributePicklistValue", "ProductServiceCampaignItemStatus",
	"ProductServiceCampaignStatus", "WorkAccess",
}

func deferredRESTDescribeProfile(org *storage.OrgState, version string) string {
	if !org.StandardSpreadSourceBacked() {
		return ""
	}
	switch version {
	case "v62.0", "v67.0", "v68.0":
		profile, _ := storage.StandardDescribeCaptureProfile(org.ResolvedFeaturesReadOnly())
		if profile != "P10/license-only" {
			return profile
		}
		return ""
	default:
		return ""
	}
}

func (s *Server) handleSObjects(w http.ResponseWriter, r *http.Request, version string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	base := "/services/data/" + version + "/sobjects/"
	org := *s.Org
	if _, present := org.Objects["FinanceTransaction"]; !present && s.hasFinanceInventory(version) {
		org = s.financeInventoryOrg()
	}
	catalog := storage.StandardRESTCatalog(org.ResolvedFeaturesReadOnly(), strings.TrimPrefix(version, "v"))
	installedObjects := org.Objects
	if profile := deferredRESTDescribeProfile(&org, version); catalog == nil && profile != "" {
		org = org.CloneObjectsShallow(len(deferredRESTDescribeObjects))
		for _, name := range deferredRESTDescribeObjects {
			if _, installed := org.Objects[name]; installed {
				continue
			}
			if profile == "P11" && slices.Contains(enterpriseOmittedDeferredRESTObjects, name) {
				continue
			}
			storage.EnsureStandardObject(&org, name)
		}
	}
	summaries := make(map[string]storage.RESTCatalogEntry, len(catalog)+len(org.Objects))
	for name, entry := range catalog {
		if entry.Label != "" {
			summaries[name] = entry
		}
	}
	for name, object := range org.Objects {
		if org.SuppressesSpreadObject(name) {
			delete(summaries, name)
			continue
		}
		// The native inventories contain clean-name standard objects. The
		// project supplies custom objects and installed package definitions.
		if catalog != nil && !strings.Contains(name, "__") {
			continue
		}
		prefix := object.Definition.KeyPrefix
		if _, installed := installedObjects[name]; !installed {
			prefix = storage.StandardKeyPrefix(name)
		}
		summaries[name] = storage.RESTCatalogEntry{Label: object.Definition.Label, KeyPrefix: prefix}
	}
	names := make([]string, 0, len(summaries))
	access := s.dataAccess(r)
	for name := range summaries {
		if access == nil || access.Object(name, "isAccessible") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	objects := make([]map[string]string, 0, len(names))
	for _, name := range names {
		summary := summaries[name]
		row := map[string]string{
			"name":      name,
			"label":     summary.Label,
			"keyPrefix": summary.KeyPrefix,
			"url":       base + name,
			"describe":  base + name + "/describe",
		}
		if name != "User" {
			row["recentItems"] = base + name + "/recent"
		}
		objects = append(objects, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"encoding": "UTF-8", "maxBatchSize": 200, "sobjects": objects})
}

func (s *Server) handleRecent(w http.ResponseWriter, r *http.Request, version string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	limit, err := recentLimit(r)
	if err != nil {
		writeSalesforceError(w, errMalformedQuery, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.readView(r).recentAllPayload(version, limit))
}

// The P5 and PU captures include both ends of the quote references. PU
// also describes the read-only change events under the same field grants.
// The return value reports whether a relationship was added for sorting.
func (s *Server) applyOrderQuoteRESTGrant(payload map[string]any, def storage.ObjectDefinition, r *http.Request, profile string, capturedVersion bool) bool {
	object := def.APIName
	var child, reference string
	switch object {
	case "Quote", "Order", "OrderChangeEvent":
		child, reference = "Order", "QuoteId"
	case "QuoteLineItem", "OrderItem", "OrderItemChangeEvent":
		child, reference = "OrderItem", "QuoteLineItemId"
	default:
		return false
	}
	event := object == storage.ChangeEventAPIName(child)
	captured := capturedVersion && (profile == "PU" || profile == "P5" && !event)
	if object != child && !captured ||
		!s.Org.HasFeatureReadOnly("Quotes") || !s.Org.HasFeatureReadOnly("OrdersEnabled") ||
		storage.StandardFieldPolicyPreservesConfiguredField(s.Org.Objects[child].Definition, reference) {
		return false
	}

	// Matching a compound field grant can resolve a lazy child definition.
	view := s.Org.CloneObjectsShallow(0)
	granted := vm.HasAssignedFieldReadGrant(&view, s.currentUser(r, ""), child, reference)
	if object != child && !event {
		relationships := payload["childRelationships"].([]map[string]any)
		relationships = slices.DeleteFunc(relationships, func(row map[string]any) bool {
			return row["childSObject"] == child && row["field"] == reference
		})
		if granted {
			relationships = append(relationships, map[string]any{
				"cascadeDelete": false, "childSObject": child, "deprecatedAndHidden": false,
				"field": reference, "junctionIdListNames": []string{}, "junctionReferenceTo": []string{},
				"relationshipName": child + "s", "restrictedDelete": false,
			})
		}
		payload["childRelationships"] = relationships
		return granted
	}
	fields := payload["fields"].([]map[string]any)
	for i, field := range fields {
		if field["name"] != reference {
			continue
		}
		if !granted {
			payload["fields"] = slices.Delete(fields, i, i+1)
		} else if captured {
			for _, key := range []string{"accessible", "apiName", "compound", "compoundComponentName", "controllingFields", "dataType", "reference", "referenceToInfos", "required"} {
				delete(field, key)
			}
			source := def.Fields[reference]
			// P5 and PU return these keys even when their values are false or null.
			applyCatalogRESTFieldFacets(field, source, map[string]any{
				"aiPredictionField": false, "autoNumber": false, "calculatedFormula": nil,
				"cascadeDelete": false, "defaultValue": nil, "defaultValueFormula": nil,
				"dependentPicklist": false, "digits": 0, "displayLocationInDecimal": false,
				"formulaTreatNullNumberAsZero": false, "highScaleNumber": false, "mask": nil,
				"maskType": nil, "namePointing": false, "queryByDistance": false,
				"relationshipOrder": nil, "restrictedDelete": false,
			}, nil)
			field["type"] = "reference"
			field["byteLength"] = source.Length
			field["soapType"] = "tns:ID"
			field["searchPrefilterable"] = object == "Order"
			field["writeRequiresMasterRead"] = source.WriteRequiresMasterRead
			if event {
				field["createable"], field["updateable"] = false, false
				field["filterable"], field["sortable"] = false, false
				field["aggregatable"], field["groupable"], field["permissionable"] = false, false, false
				field["relationshipName"] = nil
			}
		}
		break
	}
	return false
}

// objectDescribe applies versioned catalog entries before the user's grants.
func (s *Server) objectDescribe(r *http.Request, version, objectName string) (storage.ObjectDefinition, map[string]any) {
	parts := []string{objectName, "describe"}
	features := s.Org.ResolvedFeaturesReadOnly()
	api := strings.TrimPrefix(version, "v")
	entry := storage.StandardRESTCatalog(features, api)[objectName]
	if entry.Status == http.StatusNotFound {
		return storage.ObjectDefinition{}, nil
	}
	hasReadGrant := func(object, field string) bool {
		return vm.HasAssignedFieldReadGrant(s.Org, s.currentUser(r, ""), object, field)
	}
	capturedInventory := s.hasFinanceInventory(version)
	object, ok := s.Org.Objects[objectName]
	installedFields := object.Definition.Fields
	if entry.Describe != nil {
		object.Definition = entry.Describe.Definition(s.Org, object.Definition)
		ok = true
	} else if !ok && capturedInventory && objectName == "FinanceTransaction" {
		object, ok = s.financeInventoryOrg().Objects[objectName]
	}
	if !ok && (objectName == "OpportunityLineItem" ||
		s.capturedKnowledgeDescribe(r, version, parts) || s.capturedKnowledgePicklistDescribe(r, version, parts)) {
		var definition storage.ObjectDefinition
		definition, ok = storage.StandardObjectDefinition(objectName)
		if ok {
			storage.EnsureStandardObjectFieldsForFeatures(&definition, features)
			object = storage.ObjectState{Definition: definition}
		}
	}
	if !ok {
		return storage.ObjectDefinition{}, nil
	}
	if objectName == "OpportunityLineItem" || objectName == "Lead" {
		storage.RefreshStandardObjectFieldOverlay(&object.Definition)
	}
	if objectName == "Lead" {
		if status, captured := storage.CapturedLeadStatusField(s.Org, objectName, object.Definition.Fields["Status"]); captured {
			object.Definition = object.Definition.Clone()
			object.Definition.Fields["Status"] = status
		}
	}
	if objectName == "User" && s.plainDeveloperRESTUsers() {
		object.Definition = restUserDefinition(object.Definition, version)
	}
	if objectName == "Task" || objectName == "Event" {
		if field, ok := object.Definition.Fields["WhatId"]; ok {
			profile := s.plainActivityReferenceProfile()
			api, _ := apexversion.Major(strings.TrimPrefix(version, "v"))
			if targets := storage.PlainActivityReferenceTargets(profile, api, field.ReferenceTo); targets != nil {
				field.ReferenceTo = targets
				object.Definition.Fields = maps.Clone(object.Definition.Fields)
				object.Definition.Fields["WhatId"] = field
			}
		}
	}
	if s.Org.HasFeatureReadOnly("KnowledgeEnabled") && strings.HasPrefix(r.URL.Path, "/services/data/"+version+"/sobjects/") {
		object.Definition = knowledgeRESTDefinition(object.Definition, version)
	}
	payload := describePayload(object.Definition, s.Org)
	if objectName == "User" || (objectName == "Account" && capturedRESTMajor(version) != 0 && s.Org.CapturedDeveloperShapeWithoutKnowledge()) {
		payload["retrieveable"] = true
	}
	if facets := entry.Describe; facets != nil {
		maps.Copy(payload, facets.Attributes)
		if len(object.Definition.RecordTypes) == 0 {
			payload["recordTypeInfos"] = facets.RecordTypeInfos
		}
	}
	applyKnowledgeRESTPicklists(payload, object.Definition, version)
	profile, hasCapture := storage.StandardDescribeCaptureProfile(features)
	capturedRESTVersion := api == "62.0" || api == "67.0"
	capturedRESTFields := capturedRESTVersion && hasCapture && strings.HasPrefix(r.URL.Path, "/services/data/"+version+"/sobjects/")
	var capturedFieldFacets map[string]storage.RESTFieldFacets
	if capturedRESTFields {
		capturedFieldFacets = storage.StandardRESTGeneratedFieldFacets(object.Definition, profile, api)
	}
	// REST membership uses its own captures, with shared Apex captures as fallback.
	{
		// The plain Developer Account describes at APIs 50 through 68
		// share the complete standard inventory and order captured at 62.
		orderAPI := api
		var accountFields map[string]bool
		if objectName == "Account" && capturedRESTMajor(version) != 0 && profile == "P0" {
			orderAPI = "62.0"
			accountFields = make(map[string]bool)
			storage.VisitStandardRESTDescribeFields(objectName, orderAPI, features, func(name string) { accountFields[name] = true })
		}
		// Prefer the versioned REST sequence where it has been captured.
		// Remaining fields keep their shared catalog or API-name order.
		order := make(map[string]int)
		addRank := func(name string) {
			if _, ranked := order[name]; !ranked {
				order[name] = len(order)
			}
		}
		if objectName == "User" && s.plainDeveloperRESTUsers() {
			for _, name := range standardUserRESTFieldNames(version) {
				addRank(name)
			}
		}
		storage.VisitStandardRESTDescribeFields(objectName, orderAPI, features, addRank)
		if capturedRESTVersion && len(order) != 0 {
			applyChangeEventDescribeCapabilities(payload, object.Definition, objectName == "PendingOrderSummaryChangeEvent")
		}
		var omittedPermissionField string
		if strings.EqualFold(objectName, "Profile") || strings.EqualFold(objectName, "PermissionSet") {
			profile, _ := storage.StandardAPI68DescribeProfile(features)
			major, _ := apexversion.Major(api)
			omittedPermissionField = storage.StandardPermissionDescribeOmission(profile, objectName, major)
		}
		// These PU profiles captured the REST currency type on Account and Opportunity.
		capturedCurrency := entry.Status == http.StatusOK && (objectName == "Account" || objectName == "Opportunity") && s.Org.HasFeatureReadOnly("MultiCurrency")
		var assignmentSOAPTypes map[string]string
		// These REST facets were captured at 62 and 67. Tooling also
		// dispatches its assignment describe through this handler.
		if objectName == "PermissionSetAssignment" && (api == "62.0" || api == "67.0") && strings.HasPrefix(r.URL.Path, "/services/data/"+version+"/sobjects/") {
			assignmentSOAPTypes = map[string]string{"ExpirationDate": "xsd:dateTime", "IsActive": "xsd:boolean", "IsRevoked": "xsd:boolean"}
		}
		fields := payload["fields"].([]map[string]any)
		filtered := make([]map[string]any, 0, len(fields))
		for _, field := range fields {
			name := fmt.Sprint(field["name"])
			if objectName == "Account" && name == "AccountNumber" && capturedRESTVersion {
				if profile == "P11" && !hasReadGrant(objectName, name) {
					continue
				}
			}
			if len(accountFields) > 0 && !accountFields[name] && !strings.Contains(name, "__") && !storage.StandardFieldPolicyPreservesConfiguredField(object.Definition, name) {
				continue
			}
			if strings.EqualFold(name, omittedPermissionField) &&
				!storage.StandardFieldPolicyPreservesConfiguredField(object.Definition, name) {
				continue
			}
			if !storage.StandardRESTDescribeFieldVisible(objectName, name, api) {
				continue
			}
			key, _ := storage.ResolveFieldName(object.Definition, "", name)
			if source, ok := object.Definition.Fields[key]; ok && source.APIName == name {
				if facets := entry.Describe; facets != nil && facets.FieldTraits[name] != nil {
					applyCatalogRESTFieldFacets(field, source, facets.FieldTraits[name], facets.PicklistFacets[name])
					if objectName == "Organization" && name == "FiscalYearStartMonth" && strings.EqualFold(source.DisplayType, "integer") {
						field["type"] = "int"
					}
				} else if soapType, captured := assignmentSOAPTypes[name]; captured {
					traits := map[string]any{
						"soapType": soapType, "defaultValue": nil, "defaultValueFormula": nil,
						"aiPredictionField": false, "autoNumber": false, "byteLength": 0, "calculatedFormula": nil,
						"cascadeDelete": false, "dependentPicklist": false, "digits": 0, "displayLocationInDecimal": false,
						"formulaTreatNullNumberAsZero": false, "highScaleNumber": false, "mask": nil, "maskType": nil,
						"namePointing": false, "queryByDistance": false, "relationshipOrder": nil,
						"restrictedDelete": false, "writeRequiresMasterRead": false,
					}
					applyCatalogRESTFieldFacets(field, source, traits, nil)
				} else if objectName == "PermissionSetAssignment" && name == "IsActive" {
					applyCatalogRESTFieldFacets(field, source, nil, nil)
				} else if source.Type == storage.FieldBoolean || strings.EqualFold(source.DisplayType, "boolean") {
					field["type"] = "boolean"
				} else if (capturedInventory || capturedCurrency) && financeInventoryField(object.Definition, source) {
					if key == name && source.DisplayType != "" {
						field["type"] = strings.ToLower(source.DisplayType)
					}
				}
				if facets, captured := capturedFieldFacets[name]; captured {
					maps.Copy(field, facets.Scalars)
					if facets.ReferenceTo != nil {
						field["referenceTo"] = facets.ReferenceTo
						field["referenceToInfos"] = describeReferenceToInfos(facets.ReferenceTo)
					}
				}
				if capturedRESTVersion {
					applyEnterpriseRecordTypePicklist(field, object.Definition, source, profile)
					if _, captured := order[name]; captured {
						applyRESTIndependentPicklistFacets(field, object.Definition, source, profile)
					}
				}
			}
			if objectName == "ObjectPermissions" && name == "ParentId" && profile == "P0" && capturedRESTMajor(version) != 0 {
				// Native case174_object_permissions_describe/org.tsv covers P0 at APIs 50.0–68.0.
				field["referenceTo"] = []string{"PermissionSet"}
				field["polymorphicForeignKey"] = true
				delete(field, "referenceToInfos")
			}
			filtered = append(filtered, field)
		}
		if facets := entry.Describe; facets != nil {
			for name, field := range facets.GrantedFields {
				_, installed := installedFields[name]
				if _, described := object.Definition.Fields[name]; installed && !described && hasReadGrant(objectName, name) {
					filtered = append(filtered, field)
				}
			}
		}
		storage.VisitStandardFields(objectName, addRank)
		if len(order) != 0 {
			sort.SliceStable(filtered, func(i, j int) bool {
				left, leftCaptured := order[filtered[i]["name"].(string)]
				right, rightCaptured := order[filtered[j]["name"].(string)]
				return leftCaptured && (!rightCaptured || left < right)
			})
		}
		payload["fields"] = filtered
	}
	original := payload["childRelationships"].([]map[string]any)
	relationships := make([]map[string]any, 0, len(original))
	for _, relationship := range original {
		child, _ := relationship["childSObject"].(string)
		field, _ := relationship["field"].(string)
		if capturedRESTVersion && hasCapture && objectName == "Account" && child == "Contact" && field == "AccountId" {
			relationship["junctionIdListNames"] = []string{}
			relationship["junctionReferenceTo"] = []string{}
		}
		if strings.EqualFold(child, "Scorecard") {
			// The catalog and the API 62.0 and 67.0 captures agree: Group
			// is an OwnerId target without a reverse edge, and User has
			// reverse edges for the owner and both audit lookups with null names.
			if strings.EqualFold(object.Definition.APIName, "Group") && strings.EqualFold(field, "OwnerId") {
				continue
			}
			if strings.EqualFold(object.Definition.APIName, "User") && relationship["relationshipName"] == "" {
				relationship["relationshipName"] = nil
			}
		}
		// Replace post-baseline rows with the captured versioned entry below.
		// This also removes it from earlier REST versions.
		if storage.IsVersionedPlatformChildRelationship(object.Definition.APIName, child, field) {
			continue
		}
		if storage.PlatformChildRelationshipAvailableAtVersion(object.Definition.APIName, child, field, version) {
			relationships = append(relationships, relationship)
		}
	}
	added := false
	appendRelationship := func(child string, relation storage.Relationship) {
		relationships = append(relationships, map[string]any{
			"cascadeDelete": relation.CascadeDelete, "childSObject": child,
			"deprecatedAndHidden": false, "field": relation.Field,
			"relationshipName": relation.ChildRelationship, "restrictedDelete": relation.RestrictedDelete,
		})
		added = true
	}
	if strings.EqualFold(object.Definition.APIName, "Scorecard") {
		profile, _ := storage.StandardAPI68DescribeProfile(s.Org.ResolvedFeaturesReadOnly())
		// The catalog and captured describes are authoritative for catalog
		// children, whether or not their definitions are loaded: each
		// edge takes the catalog flags, and a captured omission is dropped.
		storage.VisitStandardChildRelationships(objectName, func(child string, relation storage.Relationship) {
			index := slices.IndexFunc(relationships, func(row map[string]any) bool {
				return strings.EqualFold(fmt.Sprint(row["childSObject"]), child) && strings.EqualFold(fmt.Sprint(row["field"]), relation.Field)
			})
			if index >= 0 {
				relationships = slices.Delete(relationships, index, index+1)
			}
			if capturedScorecardChildOmitted(version, profile, child, relation.Field) {
				added = true
				return
			}
			appendRelationship(child, relation)
			if relation.ChildRelationship == "" {
				relationships[len(relationships)-1]["relationshipName"] = nil
			}
		})
	}
	if facets := entry.Describe; facets != nil && facets.ChildRelationships != nil {
		relationships = slices.DeleteFunc(relationships, func(row map[string]any) bool {
			child, _ := row["childSObject"].(string)
			field, _ := row["field"].(string)
			if profile == "PU" && objectName == "Opportunity" && child == "Order" && field == "OpportunityId" &&
				row["relationshipName"] == "Orders" && hasReadGrant(child, field) {
				row["junctionIdListNames"] = []string{}
				row["junctionReferenceTo"] = []string{}
				return false
			}
			return !strings.Contains(child, "__") && !strings.Contains(field, "__")
		})
		relationships = append(relationships, facets.ChildRelationships...)
		added = true
	} else {
		storage.VisitVersionedPlatformChildRelationships(object.Definition.APIName, version, appendRelationship)
	}
	payload["childRelationships"] = relationships
	added = s.applyOrderQuoteRESTGrant(payload, object.Definition, r, profile, capturedRESTVersion) || added
	relationships = payload["childRelationships"].([]map[string]any)
	if added {
		sort.SliceStable(relationships, func(i, j int) bool {
			left, right := relationships[i], relationships[j]
			if left["childSObject"].(string) != right["childSObject"].(string) {
				return left["childSObject"].(string) < right["childSObject"].(string)
			}
			return left["field"].(string) < right["field"].(string)
		})
	}
	payload["childRelationships"] = capturedScorecardRESTChildRelationships(s.Org, objectName, version, relationships)
	if access := s.dataAccess(r); access != nil {
		restrictDescribe(access, payload, objectName)
	}
	return object.Definition, payload
}

func (s *Server) handleObject(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	objectName := parts[0]
	switch {
	case len(parts) == 2 && parts[1] == "describe" && r.Method == http.MethodGet:
		_, payload := s.objectDescribe(r, version, objectName)
		if payload == nil {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		writeJSONContentType(w, http.StatusOK, "application/json;charset=UTF-8", payload)
	case isObjectMetadataRoute(parts):
		object, ok := s.Org.Objects[objectName]
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if a := s.dataAccess(r); a != nil {
			object = readableSchema(a, objectName, object)
			s = &Server{Org: s.Org, Source: readSource(s.Source, a)}
		}
		if isCompactLayoutsRoute(parts) {
			writeJSON(w, http.StatusOK, s.compactLayoutsPayload(object.Definition, parts))
			return
		}
		if s.hasLayoutMetadata(objectName) {
			writeJSON(w, http.StatusOK, s.layoutMetadataPayload(object.Definition, version, parts))
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Full SObject layout and layout-adjacent metadata is not modeled in the local server; use describe fields and compactLayouts stub data instead")
	case isDefaultValuesRoute(parts) && r.Method == http.MethodGet:
		if _, ok := s.Org.Objects[objectName]; !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "SObject default value metadata is not modeled in the local server; create records with explicit field values instead")
	case isQuickActionsRoute(parts):
		if _, ok := s.Org.Objects[objectName]; !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "SObject quick action metadata and default values are not modeled in the local server")
	case isListViewsRoute(parts):
		object, ok := s.Org.Objects[objectName]
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if a := s.dataAccess(r); a != nil {
			object.Definition = readableSchema(a, objectName, object).Definition
			s = &Server{Org: s.Org, access: a, Source: readSource(s.Source, a)}
		}
		if isListViewCollectionRoute(parts) {
			writeJSON(w, http.StatusOK, s.listViewsPayload(object.Definition, version))
			return
		}
		s.handleListViewMetadata(w, object, version, parts)
	case len(parts) == 2 && objectName == "User" && parts[1] == "recent" && r.Method == http.MethodGet:
		writeSalesforceError(w, errUnknownRecord, "Provided external ID field does not exist or is not accessible: "+parts[1])
	case len(parts) == 2 && parts[1] == "recent" && r.Method == http.MethodGet:
		object, ok := s.Org.Objects[objectName]
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		limit, err := recentLimit(r)
		if err != nil {
			writeSalesforceError(w, errMalformedQuery, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, recentPayload(object, version, limit, s.dataAccess(r)))
	case len(parts) == 2 && (parts[1] == "updated" || parts[1] == "deleted"):
		object, ok := s.Org.Objects[objectName]
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		a := s.dataAccess(r)
		if parts[1] == "updated" {
			payload, err := updatedPayload(object, r, a)
			if err != nil {
				writeSalesforceError(w, errMalformedQuery, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, payload)
			return
		}
		payload, err := deletedPayloadFor(object, r, a)
		if err != nil {
			writeSalesforceError(w, errMalformedQuery, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, payload)
	case len(parts) == 1 && r.Method == http.MethodGet:
		object, ok := s.Org.Objects[objectName]
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		payload := objectResourcePayload(object, version, s.dataAccess(r))
		if objectName == "User" {
			payload["recentItems"] = s.recentUsers(r, s.currentUser(r, "").ID, version)
		}
		writeJSON(w, http.StatusOK, payload)
	case len(parts) == 1 && r.Method == http.MethodPost:
		if s.hidesObject(w, r, objectName) {
			return
		}
		record, ok := s.decodeRecordWrite(w, r, version, objectName, "")
		if !ok {
			return
		}
		next := s.Org.CloneCopyOnWrite()
		if capturedStandardRESTInsert(objectName) && next.AllowsStandardObject(objectName) {
			storage.EnsureStandardObject(&next, objectName)
		}
		engine := s.newDMLEngine(r, &next)
		result := engine.Insert([]storage.Record{record})[0]
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		writeDMLResult(w, http.StatusCreated, fieldServiceRESTInsertResult(objectName, result))
	case len(parts) == 2 && parts[1] == "describe":
		writeMethodNotAllowed(w, http.MethodGet)
	case len(parts) == 2 && parts[1] == "recent":
		writeMethodNotAllowed(w, http.MethodGet)
	case isDefaultValuesRoute(parts):
		writeMethodNotAllowed(w, http.MethodGet)
	case len(parts) == 1:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
	case len(parts) == 2:
		id := storage.ID(parts[1])
		if isRowTemplatePlaceholder(id) {
			writeSalesforceError(w, errMalformedID, "rowTemplate placeholder {ID} is not a record id; replace it with a 15- or 18-character record id")
			return
		}
		s.handleRecord(w, r, version, objectName, id)
	case len(parts) == 3:
		s.handleExternalIDRecord(w, r, version, objectName, parts[1], parts[2])
	default:
		writeSalesforceError(w, errUnknownSObject)
	}
}

func (s *Server) decodeRecordWrite(w http.ResponseWriter, r *http.Request, version, object string, id storage.ID) (storage.Record, bool) {
	if s.refuseDocument(w, r, object) {
		return storage.Record{}, false
	}
	record, raw, err := s.decodeRecordDocument(r, object, id)
	if err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return record, false
	}
	if failure := s.resolveExternalParents(r, version, record, raw); failure != nil {
		writeRefusedParent(w, failure)
		return record, false
	}
	if object == "PermissionSetAssignment" && capturedRESTMajor(version) == 51 {
		if _, supplied := record.GetField("IsActive"); supplied || record.HasExplicitNull("IsActive") {
			writeSalesforceError(w, errInvalidField, "No such column 'IsActive' on sobject of type PermissionSetAssignment")
			return storage.Record{}, false
		}
	}
	if !s.Org.StandardSpreadCapturedPlain || capturedRESTMajor(version) == 0 || r.Context().Value(compositeSubrequestKey{}) != nil {
		return record, true
	}
	var field string
	switch {
	case object == "Lead":
		field = "DoNotCall"
	case object == "Task" && r.Method == http.MethodPost:
		field = "Type"
	default:
		return record, true
	}
	if _, supplied := record.GetField(field); supplied || record.HasExplicitNull(field) {
		if !vm.HasExplicitFieldEditGrant(s.Org, s.currentUser(r, ""), object, field) {
			writeSalesforceError(w, errInvalidField, fmt.Sprintf("No such column '%s' on sobject of type %s", field, object))
			return record, false
		}
	}
	return record, true
}

func (s *Server) handleExternalIDRecord(w http.ResponseWriter, r *http.Request, version string, objectName, externalIDField, externalIDValue string) {
	object, objectName, fieldName, field, value, ok := s.externalIDRoute(w, objectName, externalIDField, externalIDValue)
	if !ok {
		return
	}
	a := s.dataAccess(r)
	if !readableKey(a, objectName, fieldName) {
		writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
		return
	}
	switch r.Method {
	case http.MethodGet:
		object.Definition = s.restRecordDefinition(object.Definition)
		projection, projected, ok := recordFieldProjectionFromRequest(w, r, object.Definition, s.Org.Namespace)
		if !ok {
			return
		}
		record, id, matches := findExternalIDRecord(a, object, dml.NewUpsertKey(fieldName, field, value))
		if a != nil && matches == 0 {
			writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
			return
		}
		if !writeExternalIDLookupResult(w, objectName, fieldName, matches) {
			return
		}
		if !allowRecord(w, a, objectName, record, projection) {
			return
		}
		writeJSON(w, http.StatusOK, readablePayload(a, objectName, recordPayloadWithProjection(record, version, objectName, id, projection, projected)))
	case http.MethodPatch:
		if s.refuseDocument(w, r, objectName) {
			return
		}
		record, raw, err := s.decodeRecordDocument(r, objectName, "")
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
		if failure := s.resolveExternalParents(r, version, record, raw); failure != nil {
			writeRefusedParent(w, failure)
			return
		}
		if existing, ok := record.Fields[fieldName]; ok {
			if !dml.NewUpsertKey(fieldName, field, value).Names(existing) {
				writeSalesforceError(w, errDMLFailure, fmt.Sprintf("external id field %s value does not match path value", fieldName))
				return
			}
		} else if record.ExplicitNulls[fieldName] {
			writeSalesforceError(w, errDMLFailure, fmt.Sprintf("external id field %s value does not match path value", fieldName))
			return
		} else {
			record.Fields[fieldName] = value
		}
		delete(record.ExplicitNulls, fieldName)
		_, _, hidden := upsertedRecord(a, s.Org, record, fieldName)
		next := s.Org.CloneCopyOnWrite()
		engine := s.newDMLEngine(r, &next)
		var result dml.Result
		if hidden && field.Unique && valueRoute(r) == "upsert" && readableKey(a, objectName, fieldName) {
			// Salesforce does not find the record for this user. It tries to add
			// one and names the hidden record as the duplicate, here and nowhere
			// else. NATIVE upsert_single_parent/org.tsv user.*.hiddenRecord.*
			result = engine.Insert([]storage.Record{record})[0]
		} else {
			result = engine.UpsertWithExternalID([]storage.Record{record}, fieldName)[0]
		}
		if a != nil && valueRoute(r) == "upsert" {
			nameHiddenReference(a, s.Org, record, &result)
		}
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		writeExternalIDUpsertResult(w, r, result)
	case http.MethodDelete:
		_, id, matches := findExternalIDRecord(a, object, dml.NewUpsertKey(fieldName, field, value))
		if a != nil && matches == 0 {
			writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
			return
		}
		if !writeExternalIDLookupResult(w, objectName, fieldName, matches) {
			return
		}
		next := s.Org.CloneCopyOnWrite()
		engine := s.newDMLEngine(r, &next)
		result := engine.Delete([]storage.Record{{Object: objectName, ID: id}})[0]
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		writeDMLResult(w, http.StatusNoContent, result)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
	}
}

func (s *Server) externalIDRoute(w http.ResponseWriter, objectName, externalIDField, externalIDValue string) (storage.ObjectState, string, string, storage.Field, storage.Value, bool) {
	resolvedObjectName, ok := storage.ResolveVisibleObjectName(*s.Org, objectName)
	if !ok {
		writeSalesforceError(w, errUnknownObject)
		return storage.ObjectState{}, "", "", storage.Field{}, storage.Value{}, false
	}
	object := s.Org.Objects[resolvedObjectName]
	fieldName, ok := storage.ResolveFieldName(object.Definition, s.Org.Namespace, externalIDField)
	if !ok {
		writeSalesforceError(w, errInvalidField, fmt.Sprintf("external id field %s.%s does not exist", resolvedObjectName, externalIDField))
		return storage.ObjectState{}, "", "", storage.Field{}, storage.Value{}, false
	}
	field, ok := object.Definition.Fields[fieldName]
	if !ok || !field.ExternalID {
		writeSalesforceError(w, errInvalidField, fmt.Sprintf("field %s.%s is not an external id", resolvedObjectName, fieldName))
		return storage.ObjectState{}, "", "", storage.Field{}, storage.Value{}, false
	}
	// Spaces alone name no record: an upsert makes a new one without the key.
	// NATIVE upsert_key_match/rest-org.tsv path.*.spaces
	if externalIDValue == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "external id value is required")
		return storage.ObjectState{}, "", "", storage.Field{}, storage.Value{}, false
	}
	value, err := externalIDValueFromPath(field, externalIDValue)
	if err != nil {
		writeSalesforceError(w, errInvalidField, err.Error())
		return storage.ObjectState{}, "", "", storage.Field{}, storage.Value{}, false
	}
	return object, resolvedObjectName, fieldName, field, value, true
}

func (s *Server) handleRecord(w http.ResponseWriter, r *http.Request, version string, objectName string, id storage.ID) {
	object, ok := s.Org.Objects[objectName]
	if !ok {
		writeSalesforceError(w, errUnknownObject)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if objectName == "User" && capturedRESTMajor(version) != 0 {
			s.serveRESTUserRecord(w, r, version, id)
			return
		}
		object.Definition = s.restRecordDefinition(object.Definition)
		projection, projected, ok := recordFieldProjectionFromRequest(w, r, object.Definition, s.Org.Namespace)
		if !ok {
			return
		}
		record, ok := object.Records[id]
		if !ok && objectName == "Profile" && capturedRESTMajor(version) != 0 && s.plainDeveloperRESTUsers() {
			view := s.restUserOrg(true)
			_, record, ok = storage.LookupRecordByID(view.Objects["Profile"].Records, id)
		}
		if !ok || record.System.IsDeleted {
			writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
			return
		}
		a := s.dataAccess(r)
		if !allowRecord(w, a, objectName, record, projection) {
			return
		}
		if capturedRESTMajor(version) != 0 && (objectName == "Lead" || objectName == "Task") {
			writeJSON(w, http.StatusOK, readablePayload(a, objectName, standardRESTRecordPayload(s.Org, object.Definition, record, version, id, projection, projected)))
			return
		}
		writeJSON(w, http.StatusOK, readablePayload(a, objectName, recordPayloadWithProjection(record, version, objectName, id, projection, projected)))
	case http.MethodPatch:
		if s.hidesObject(w, r, objectName) {
			return
		}
		stored, ok := object.Records[id]
		if ok && stored.System.IsDeleted {
			// NATIVE rest_no_rights/rest-org.tsv missing.* rest 50.0, 62.0, 68.0
			writeDMLFailureStatus(w, http.StatusNotFound, deletedRecordResult())
			return
		}
		if !ok {
			writeSalesforceError(w, errUnknownRecord)
			return
		}
		record, ok := s.decodeRecordWrite(w, r, version, objectName, id)
		if !ok {
			return
		}
		if value := r.Header.Get("If-Unmodified-Since"); value != "" {
			since, err := http.ParseTime(value)
			if err != nil || since.After(time.Now()) {
				writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "BAD_HEADER", Message: "[If-Unmodified-Since]"}})
				return
			}
			lastModified, _ := standardRESTRecordField(stored, objectName, id, "LastModifiedDate").(string)
			if modified, err := parseRESTTimestamp(lastModified); err == nil && modified.After(since) {
				writeJSON(w, http.StatusPreconditionFailed, []salesforceError{{
					ErrorCode: "ENTITY_FAILED_IFLASTMODIFIED_ON_UPDATE",
					Message:   "entity failed If-Unmodified-Since test on update",
				}})
				return
			}
		}
		next := s.Org.CloneCopyOnWrite()
		engine := s.newDMLEngine(r, &next)
		result := engine.Update([]storage.Record{record})[0]
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		if !result.Success && (result.StatusCode == "ENTITY_IS_DELETED" || result.StatusCode == "INVALID_CROSS_REFERENCE_KEY" && result.Error == "invalid cross reference id") {
			// NATIVE collection_parent_and_flow_text/single.tsv single.update.*.deleted
			// and upsert_single_parent/org.tsv composite.reparentable.never.patchId.*
			writeDMLFailureStatus(w, http.StatusNotFound, result)
			return
		}
		writeDMLResult(w, http.StatusNoContent, result)
	case http.MethodDelete:
		if s.hidesObject(w, r, objectName) {
			return
		}
		stored, ok := object.Records[id]
		if !ok || stored.System.IsDeleted {
			// NATIVE testdata/conformance/collection_versions/org.tsv "delete deleted"
			// 50.0 59.0 62.0 68.0, "delete single never" 50.0 62.0 and "delete single
			// wrong" 62.0.
			status, code, message := http.StatusNotFound, "INVALID_CROSS_REFERENCE_KEY", "invalid cross reference id"
			switch {
			case ok:
				code, message = "ENTITY_IS_DELETED", "entity is deleted"
			case id.HasInvalidChecksum():
				status, code, message = http.StatusBadRequest, "MALFORMED_ID", "malformed id "+string(id)
			}
			writeDMLFailureStatus(w, status, dml.Result{Error: message, StatusCode: code, Errors: []dml.Error{{StatusCode: code, Message: message, Fields: []string{}}}})
			return
		}
		next := s.Org.CloneCopyOnWrite()
		engine := s.newDMLEngine(r, &next)
		result := engine.Delete([]storage.Record{{Object: objectName, ID: id}})[0]
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		writeDMLResult(w, http.StatusNoContent, result)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
	}
}

func deletedRecordResult() dml.Result {
	return dml.Result{Errors: []dml.Error{{StatusCode: "ENTITY_IS_DELETED", Message: "entity is deleted"}}}
}

// hidesObject answers a request for an object that the user has no right on: for this
// user it does not exist. A user who can read the object gets the refusal of the save.
//
// NATIVE rest_no_rights/rest-org.tsv none.* rest 50.0, 62.0, 68.0
func (s *Server) hidesObject(w http.ResponseWriter, r *http.Request, object string) bool {
	if _, known := s.Org.Objects[object]; !known {
		return false
	}
	if a := s.dataAccess(r); a == nil || a.Object(object, "isAccessible") {
		return false
	}
	writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
	return true
}

func applyCatalogRESTFieldFacets(field map[string]any, source storage.Field, traits map[string]any, picklistFacets []map[string]any) {
	maps.Copy(field, traits)
	field["length"] = source.Length
	field["referenceTo"] = append([]string{}, source.ReferenceTo...)
	if source.InlineHelpText != "" {
		field["inlineHelpText"] = source.InlineHelpText
	}
	choices := field["picklistValues"].([]map[string]any)
	for i, choice := range choices {
		choice["validFor"] = nil
		if i < len(picklistFacets) {
			facet := picklistFacets[i]
			value := choice["value"].(string)
			label, _ := facet["label"].(string)
			if facet["value"] == value && choice["label"] == labelOrFallback(label, value) {
				choice["label"] = facet["label"]
				choice["validFor"] = facet["validFor"]
			}
		}
	}
	if source.DisplayType != "" {
		field["type"] = strings.ToLower(source.DisplayType)
	}
	field["filterable"] = storage.FieldFlagValue(source.Filterable, true)
	field["sortable"] = storage.FieldFlagValue(source.Sortable, true)
	field["groupable"] = storage.FieldFlagValue(source.Groupable, false)
	field["restrictedPicklist"] = source.RestrictedPicklist
	field["aggregatable"] = storage.FieldFlagValue(source.Aggregatable, false)
	field["defaultedOnCreate"] = storage.FieldFlagValue(source.DefaultedOnCreate, false)
	field["deprecatedAndHidden"] = storage.FieldFlagValue(source.DeprecatedAndHidden, false)
	field["permissionable"] = storage.FieldFlagValue(source.Permissionable, false)
	field["caseSensitive"] = source.CaseSensitive
	field["encrypted"] = source.Encrypted
	field["idLookup"] = source.IDLookup
	if len(source.ReferenceTo) > 1 {
		field["polymorphicForeignKey"] = true
	}
	if source.AutoNumber {
		field["autoNumber"] = true
	}
	if source.PicklistController != "" {
		field["dependentPicklist"] = true
	}
	if source.Type == storage.FieldBoolean && (source.DefaultValue == "true" || source.DefaultValue == "false") {
		field["defaultValue"] = source.DefaultValue == "true"
	}
}
