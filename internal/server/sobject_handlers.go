package server

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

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
	objects := make([]map[string]string, 0, len(org.Objects))
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		if org.SuppressesSpreadObject(name) {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		object := org.Objects[name]
		objects = append(objects, map[string]string{
			"name":        name,
			"label":       object.Definition.Label,
			"keyPrefix":   object.Definition.KeyPrefix,
			"url":         base + name,
			"describe":    base + name + "/describe",
			"recentItems": base + name + "/recent",
		})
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
	writeJSON(w, http.StatusOK, recentAllPayload(*s.Org, version, limit))
}

func (s *Server) handleObject(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	objectName := parts[0]
	switch {
	case len(parts) == 2 && parts[1] == "describe" && r.Method == http.MethodGet:
		if s.capturedKnowledgeArticleVersionAbsent(r, version, parts) {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		capturedInventory := s.hasFinanceInventory(version)
		object, ok := s.Org.Objects[objectName]
		if !ok && capturedInventory && objectName == "FinanceTransaction" {
			object, ok = s.financeInventoryOrg().Objects[objectName]
		}
		if !ok && (s.capturedKnowledgeDescribe(r, version, parts) || s.capturedKnowledgePicklistDescribe(r, version, parts)) {
			var definition storage.ObjectDefinition
			definition, ok = storage.StandardObjectDefinition(objectName)
			if ok {
				// The gates above resolved the feature profile, including a
				// legacy overlay; the definition must use the same profile.
				storage.EnsureStandardObjectFieldsForFeatures(&definition, s.Org.ResolvedFeaturesReadOnly())
				object = storage.ObjectState{Definition: definition}
			}
		}
		if !ok {
			writeSalesforceError(w, errUnknownObject)
			return
		}
		if objectName == "Lead" {
			storage.RefreshStandardObjectFieldOverlay(&object.Definition)
			if status, captured := storage.CapturedLeadStatusField(s.Org, objectName, object.Definition.Fields["Status"]); captured {
				object.Definition = object.Definition.Clone()
				object.Definition.Fields["Status"] = status
			}
		}
		payload := describePayload(object.Definition, s.Org)
		applyKnowledgeRESTPicklists(payload, object.Definition, version)
		// REST membership uses its own captures, with shared Apex captures as fallback.
		{
			api := strings.TrimPrefix(version, "v")
			features := s.Org.ResolvedFeaturesReadOnly()
			var omittedPermissionField string
			if strings.EqualFold(objectName, "Profile") || strings.EqualFold(objectName, "PermissionSet") {
				profile, _ := storage.StandardAPI68DescribeProfile(features)
				major, _ := apexversion.Major(api)
				omittedPermissionField = storage.StandardPermissionDescribeOmission(profile, objectName, major)
			}
			fields := payload["fields"].([]map[string]any)
			filtered := make([]map[string]any, 0, len(fields))
			for _, field := range fields {
				name := fmt.Sprint(field["name"])
				if strings.EqualFold(name, omittedPermissionField) &&
					!storage.StandardFieldPolicyPreservesConfiguredField(object.Definition, name) {
					continue
				}
				if !storage.StandardRESTDescribeFieldVisible(objectName, name, api) {
					continue
				}
				if capturedInventory {
					source := object.Definition.Fields[name]
					if financeInventoryField(object.Definition, source) {
						field["type"] = strings.ToLower(source.DisplayType)
					}
				}
				filtered = append(filtered, field)
			}
			// Prefer the versioned REST sequence where it has been captured.
			// Remaining fields keep their shared catalog or API-name order.
			order := make(map[string]int)
			addRank := func(name string) {
				if _, ranked := order[name]; !ranked {
					order[name] = len(order)
				}
			}
			storage.VisitStandardRESTDescribeFields(objectName, api, features, addRank)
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
		storage.VisitVersionedPlatformChildRelationships(object.Definition.APIName, version, appendRelationship)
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
		writeJSON(w, http.StatusOK, payload)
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
		if isListViewCollectionRoute(parts) {
			writeJSON(w, http.StatusOK, s.listViewsPayload(object.Definition, version))
			return
		}
		s.handleListViewMetadata(w, object, version, parts)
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
		writeJSON(w, http.StatusOK, recentPayload(object, version, limit))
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
		if parts[1] == "updated" {
			payload, err := updatedPayload(object, r)
			if err != nil {
				writeSalesforceError(w, errMalformedQuery, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, payload)
			return
		}
		payload, err := deletedPayload(object, r)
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
		writeJSON(w, http.StatusOK, objectResourcePayload(object, version))
	case len(parts) == 1 && r.Method == http.MethodPost:
		record, err := decodeRecord(r, objectName, "")
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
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

func (s *Server) handleExternalIDRecord(w http.ResponseWriter, r *http.Request, version string, objectName, externalIDField, externalIDValue string) {
	object, objectName, fieldName, field, value, ok := s.externalIDRoute(w, objectName, externalIDField, externalIDValue)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		projection, projected, ok := recordFieldProjectionFromRequest(w, r, object.Definition, s.Org.Namespace)
		if !ok {
			return
		}
		record, id, matches := findExternalIDRecord(object, fieldName, field, value)
		if !writeExternalIDLookupResult(w, objectName, fieldName, matches) {
			return
		}
		writeJSON(w, http.StatusOK, recordPayloadWithProjection(record, version, objectName, id, projection, projected))
	case http.MethodPatch:
		record, err := decodeRecord(r, objectName, "")
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
		if existing, ok := record.Fields[fieldName]; ok {
			if !storageValuesEqual(field, existing, value) {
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
		next := s.Org.CloneCopyOnWrite()
		engine := s.newDMLEngine(r, &next)
		result := engine.UpsertWithExternalID([]storage.Record{record}, fieldName)[0]
		if result.Success {
			if err := s.commitOrg(next); err != nil {
				writeSalesforceError(w, errStoreFailure, err.Error())
				return
			}
		}
		writeExternalIDUpsertResult(w, result)
	case http.MethodDelete:
		_, id, matches := findExternalIDRecord(object, fieldName, field, value)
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
	if strings.TrimSpace(externalIDValue) == "" {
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
		projection, projected, ok := recordFieldProjectionFromRequest(w, r, object.Definition, s.Org.Namespace)
		if !ok {
			return
		}
		record, ok := object.Records[id]
		if !ok && objectName == "User" && capturedRESTMajor(version) >= 62 {
			forPlatformUser(object, func(platform storage.Record) {
				if storage.IDsEqual(platform.ID, id) {
					record, ok = platform, true
				}
			})
		}
		if !ok || record.System.IsDeleted {
			writeSalesforceError(w, errUnknownRecord)
			return
		}
		major := capturedRESTMajor(version)
		if major >= 62 && major <= 65 && (objectName == "Lead" || objectName == "Task") {
			writeJSON(w, http.StatusOK, standardRESTRecordPayload(s.Org, object.Definition, record, version, id, projection, projected))
			return
		}
		writeJSON(w, http.StatusOK, recordPayloadWithProjection(record, version, objectName, id, projection, projected))
	case http.MethodPatch:
		stored, ok := object.Records[id]
		if !ok || stored.System.IsDeleted {
			writeSalesforceError(w, errUnknownRecord)
			return
		}
		record, err := decodeRecord(r, objectName, id)
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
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
		writeDMLResult(w, http.StatusNoContent, result)
	case http.MethodDelete:
		stored, ok := object.Records[id]
		if !ok || stored.System.IsDeleted {
			writeSalesforceError(w, errUnknownRecord)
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
