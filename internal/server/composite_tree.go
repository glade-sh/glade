package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

type compositeGraphEnvelope struct {
	Graphs []compositeGraphRequest `json:"graphs"`
}

type compositeGraphRequest struct {
	GraphID          string                        `json:"graphId"`
	CompositeRequest []compositeSubrequestEnvelope `json:"compositeRequest"`
}

func (s *Server) handleCompositeBreadth(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, compositeDiscoveryPayload(version))
		case http.MethodPost:
			body, ok := decodeCompositeRequestEnvelope(w, r)
			if !ok {
				return
			}
			s.handleGenericComposite(w, r, version, body)
		default:
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
		}
		return
	}
	switch parts[0] {
	case "tree":
		s.handleCompositeTree(w, r, parts[1:])
	case "graph":
		s.handleCompositeGraph(w, r, version)
	default:
		s.handleComposite(w, r, version, parts)
	}
}

func (s *Server) handleCompositeTree(w http.ResponseWriter, r *http.Request, parts []string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	if len(parts) < 1 || strings.TrimSpace(parts[0]) == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "object name is required for Composite tree")
		return
	}
	objectName, ok := storage.ResolveVisibleObjectName(*s.Org, parts[0])
	if !ok {
		writeSalesforceError(w, errUnknownObject, "unknown object "+parts[0])
		return
	}
	if s.refuseDocument(w, r, objectName) {
		return
	}
	var body struct {
		Records *[]map[string]json.RawMessage `json:"records"`
	}
	if err := decodeJSONDocument(json.NewDecoder(r.Body), &body); err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return
	}
	if body.Records == nil || len(*body.Records) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "records is required and must contain at least one tree record")
		return
	}

	next := s.Org.CloneCopyOnWrite()
	engine := s.newDMLEngine(r, &next)
	results := make([]dml.Result, 0)
	referenceIDs := make([]string, 0)
	hasFailure := false
	for i, raw := range *body.Records {
		parent, children, referenceID, ok := s.decodeCompositeTreeRecord(w, objectName, raw, i, false)
		if !ok {
			return
		}
		parentResult := engine.Insert([]storage.Record{parent})[0]
		results = append(results, parentResult)
		referenceIDs = append(referenceIDs, referenceID)
		if !parentResult.Success {
			hasFailure = true
			for _, child := range children {
				results = append(results, dml.Result{Success: false, StatusCode: "INVALID_FIELD", Error: "dml: parent reference could not be created", Errors: []dml.Error{{StatusCode: "INVALID_FIELD", Message: "dml: parent reference could not be created", Fields: []string{child.ParentField}}}})
				referenceIDs = append(referenceIDs, child.ReferenceID)
			}
			continue
		}
		// The children are checked against the org that holds their new parent.
		if len(children) > 0 {
			if access := (&Server{Org: &next, Source: s.Source}).dataAccess(r); access != nil {
				engine.Check = func(op string, record storage.Record) *dml.Error {
					return checkRequestWrite(access, &next, op, record)
				}
			}
		}
		for _, child := range children {
			child.Record.Fields[child.ParentField] = storage.IDValue(parentResult.ID)
			childResult := engine.Insert([]storage.Record{child.Record})[0]
			if !childResult.Success {
				hasFailure = true
			}
			results = append(results, childResult)
			referenceIDs = append(referenceIDs, child.ReferenceID)
		}
	}
	if hasFailure {
		writeJSON(w, http.StatusBadRequest, compositeTreePayload(true, results, referenceIDs))
		return
	}
	if err := s.commitOrg(next); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, compositeTreePayload(false, results, referenceIDs))
}

type compositeTreeChildRecord struct {
	Record      storage.Record
	ParentField string
	ReferenceID string
}

func (s *Server) decodeCompositeTreeRecord(w http.ResponseWriter, objectName string, raw map[string]json.RawMessage, index int, child bool) (storage.Record, []compositeTreeChildRecord, string, bool) {
	attrsRaw, ok := raw["attributes"]
	if !ok {
		writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.referenceId is required", index))
		return storage.Record{}, nil, "", false
	}
	var attrs struct {
		ReferenceID string `json:"referenceId"`
	}
	if err := json.Unmarshal(attrsRaw, &attrs); err != nil {
		writeSalesforceError(w, errMalformedJSON, "attributes must be a JSON object")
		return storage.Record{}, nil, "", false
	}
	referenceID := strings.TrimSpace(attrs.ReferenceID)
	if referenceID == "" {
		writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.referenceId is required", index))
		return storage.Record{}, nil, "", false
	}

	fields := make(map[string]json.RawMessage, len(raw))
	children := make([]compositeTreeChildRecord, 0)
	for name, value := range raw {
		if name == "attributes" || name == "referenceId" {
			continue
		}
		childRecords, isChild, ok := decodeCompositeTreeChildCollection(value)
		if !ok {
			writeSalesforceError(w, errMalformedJSON, "Composite tree child relationship "+name+" must contain a records array")
			return storage.Record{}, nil, "", false
		}
		if !isChild {
			fields[name] = value
			continue
		}
		if child {
			writeSalesforceError(w, errUnsupportedFeature, "nested Composite tree child relationships beyond one parent-child level are not modeled in the local server")
			return storage.Record{}, nil, "", false
		}
		childObject, parentField, ok := s.resolveCompositeTreeChildRelationship(objectName, name)
		if !ok {
			writeSalesforceError(w, errUnsupportedFeature, "Composite tree child relationship "+name+" is not modeled in local metadata")
			return storage.Record{}, nil, "", false
		}
		for childIndex, childRaw := range childRecords {
			record, nested, childReferenceID, ok := s.decodeCompositeTreeRecord(w, childObject, childRaw, childIndex, true)
			if !ok {
				return storage.Record{}, nil, "", false
			}
			if len(nested) != 0 {
				writeSalesforceError(w, errUnsupportedFeature, "nested Composite tree child relationships beyond one parent-child level are not modeled in the local server")
				return storage.Record{}, nil, "", false
			}
			children = append(children, compositeTreeChildRecord{Record: record, ParentField: parentField, ReferenceID: childReferenceID})
		}
	}
	record, err := s.recordFromRawFields(objectName, "", fields)
	if err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return storage.Record{}, nil, "", false
	}
	return record, children, referenceID, true
}

func decodeCompositeTreeChildCollection(raw json.RawMessage) ([]map[string]json.RawMessage, bool, bool) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, false, true
	}
	recordsRaw, ok := probe["records"]
	if !ok {
		return nil, false, true
	}
	var records []map[string]json.RawMessage
	if err := json.Unmarshal(recordsRaw, &records); err != nil {
		return nil, true, false
	}
	return records, true, true
}

func (s *Server) resolveCompositeTreeChildRelationship(parentObjectName, relationshipName string) (string, string, bool) {
	parent := s.Org.Objects[parentObjectName]
	for _, relation := range parent.Definition.Relations {
		if !strings.EqualFold(relation.ChildRelationship, relationshipName) || relation.Field == "" {
			continue
		}
		var candidates []string
		for objectName, object := range s.Org.Objects {
			if s.Org.SuppressesSpreadObject(objectName) {
				continue
			}
			field, ok := object.Definition.Fields[relation.Field]
			if !ok || field.Type != storage.FieldReference || !containsStringFold(field.ReferenceTo, parentObjectName) {
				continue
			}
			candidates = append(candidates, objectName)
		}
		if len(candidates) != 0 {
			return s.compositeTreeChildObject(parentObjectName, relationshipName, relation.Field, candidates), relation.Field, true
		}
	}
	return "", "", false
}

// Several objects can have a lookup of the same name to the parent, such as
// Contact and User by AccountId. The relationship name says which one is meant:
// by the field's own declaration, else by the standard catalog.
func (s *Server) compositeTreeChildObject(parent, relationship, field string, candidates []string) string {
	slices.Sort(candidates)
	if len(candidates) == 1 {
		return candidates[0]
	}
	for _, name := range candidates {
		if strings.EqualFold(storage.ChildRelationshipName(s.Org.Objects[name].Definition.Fields[field]), relationship) {
			return name
		}
	}
	for _, edge := range storage.StandardChildRelationships() {
		if strings.EqualFold(edge.Name, relationship) && containsStringFold(edge.Parents, parent) && slices.Contains(candidates, edge.Child) {
			return edge.Child
		}
	}
	return candidates[0]
}

func compositeTreePayload(hasErrors bool, results []dml.Result, referenceIDs []string) map[string]any {
	rows := make([]map[string]any, 0, len(results))
	for i, result := range results {
		if hasErrors && result.Success {
			continue
		}
		row := map[string]any{}
		if i < len(referenceIDs) && referenceIDs[i] != "" {
			row["referenceId"] = referenceIDs[i]
		}
		if hasErrors {
			row["errors"] = compositeErrorRows(result)
		} else {
			row["id"] = result.ID
		}
		rows = append(rows, row)
	}
	return map[string]any{
		"hasErrors": hasErrors,
		"results":   rows,
	}
}

func (s *Server) handleCompositeGraph(w http.ResponseWriter, r *http.Request, version string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	body, ok := decodeCompositeGraphEnvelope(w, r)
	if !ok {
		return
	}
	_, versionErr := resolveRequestAPIVersion(r.Method, version, splitPath(r.URL.EscapedPath()))
	responses := make([]map[string]any, 0, len(body.Graphs))
	// Each graph sees earlier successes. Keep them staged until one save
	// can publish the request without another writer coming between graphs.
	staged := s
	changed := false
	for _, graph := range body.Graphs {
		next := staged.Org.Clone()
		child := staged.compositeChild(&next)
		references := make(map[string]any, len(graph.CompositeRequest))
		subresponses := make([]compositeSubresponse, 0, len(graph.CompositeRequest))
		hasFailure := false
		hasMutation := false
		for _, subrequest := range graph.CompositeRequest {
			// Outside the regular Graph window the captures cover writes and the
			// limits read (request_values_routes/org.tsv, composite graph, two graphs).
			if versionErr != nil && !isCompositeMutationMethod(subrequest.Method) &&
				(!strings.EqualFold(subrequest.Method, http.MethodGet) ||
					strings.TrimSuffix(subrequest.URL, "/") != "/services/data/"+version+"/limits") {
				writeSalesforceError(w, errUnknownEndpoint, "unsupported API version "+version)
				return
			}
			resolved, err := resolveCompositeSubrequest(subrequest, references)
			if err != nil {
				hasFailure = true
				subresponses = append(subresponses, compositeReferenceErrorResponse(subrequest.ReferenceID, err))
				continue
			}
			if isCompositeMutationMethod(resolved.Method) {
				hasMutation = true
			}
			response := child.executeCompositeSubrequest(r, version, resolved, true)
			if response.HTTPStatusCode >= 400 {
				hasFailure = true
			}
			references[resolved.ReferenceID] = response.Body
			subresponses = append(subresponses, response)
		}
		if hasMutation && hasFailure {
			staged.skipHandles(&child)
			for i := range subresponses {
				dropQueryLinks(subresponses[i].Body)
			}
			haltSubresponses(graph.CompositeRequest, subresponses)
		} else {
			staged = &child
			changed = changed || hasMutation
		}
		responses = append(responses, map[string]any{
			"graphId":      graph.GraphID,
			"isSuccessful": !hasFailure,
			"graphResponse": map[string]any{
				"compositeResponse": subresponses,
			},
		})
	}
	if changed {
		if err := s.commitOrg(*staged.Org); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	if staged != s {
		s.keepHandles(staged)
	}
	writeJSON(w, http.StatusOK, map[string]any{"graphs": responses})
}

func decodeCompositeGraphEnvelope(w http.ResponseWriter, r *http.Request) (compositeGraphEnvelope, bool) {
	var body struct {
		Graphs *[]compositeGraphRequest `json:"graphs"`
	}
	if err := decodeJSONDocument(json.NewDecoder(r.Body), &body); err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return compositeGraphEnvelope{}, false
	}
	if body.Graphs == nil || len(*body.Graphs) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "graphs is required and must contain at least one graph")
		return compositeGraphEnvelope{}, false
	}
	for i, graph := range *body.Graphs {
		if strings.TrimSpace(graph.GraphID) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("graphs[%d].graphId is required", i))
			return compositeGraphEnvelope{}, false
		}
		if len(graph.CompositeRequest) == 0 {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("graphs[%d].compositeRequest is required and must contain at least one subrequest", i))
			return compositeGraphEnvelope{}, false
		}
		if !validateCompositeSubrequests(w, graph.CompositeRequest, fmt.Sprintf("graphs[%d].compositeRequest", i), true) {
			return compositeGraphEnvelope{}, false
		}
	}
	return compositeGraphEnvelope{Graphs: *body.Graphs}, true
}

func containsStringFold(values []string, expected string) bool {
	for _, value := range values {
		if strings.EqualFold(value, expected) {
			return true
		}
	}
	return false
}
