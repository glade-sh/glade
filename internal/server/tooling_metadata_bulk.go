package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func (s *Server) handleLimits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	writeJSON(w, http.StatusOK, localAPILimits)
}

func (s *Server) handleRecordCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	writeJSON(w, http.StatusOK, s.recordCountPayload(r))
}

type recordCountObject struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func (s *Server) recordCountPayload(r *http.Request) map[string]any {
	a := s.dataAccess(r)
	allowed := recordCountFilter(r.URL.Query().Get("sObjects"))
	names := make([]string, 0, len(s.Org.Objects))
	recordsByName := make(map[string]map[storage.ID]storage.Record, len(s.Org.Objects))
	for key, object := range s.Org.Objects {
		if s.Org.SuppressesSpreadObject(key) {
			continue
		}
		name := object.Definition.APIName
		if name == "" {
			name = key
		}
		if allowed != nil && !allowed[name] || a != nil && !a.Object(name, "isAccessible") {
			continue
		}
		names = append(names, name)
		recordsByName[name] = object.Records
	}
	sort.Strings(names)

	objects := make([]recordCountObject, 0, len(names))
	for _, name := range names {
		count := len(recordsByName[name])
		if a != nil {
			count = 0
			for _, row := range recordsByName[name] {
				if a.Visible(name, row) {
					count++
				}
			}
		}
		objects = append(objects, recordCountObject{Name: name, Count: count})
	}
	return map[string]any{"sObjects": objects}
}

func recordCountFilter(raw string) map[string]bool {
	if raw == "" {
		return nil
	}
	out := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name != "" {
			out[name] = true
		}
	}
	return out
}

// serveCapturedToolingTests handles the empty-project test-discovery requests
// retained in the native matrix. Other query options use the existing route.
func (s *Server) serveCapturedToolingTests(w http.ResponseWriter, r *http.Request, parts []string) bool {
	if len(parts) != 5 || parts[0] != "services" || parts[1] != "data" || parts[3] != "tooling" || parts[4] != "tests" || !bodylessGET(r) || len(r.Header.Values("Accept")) != 0 || r.URL.ForceQuery {
		return false
	}
	version := parts[2]
	if r.URL.EscapedPath() != "/services/data/"+version+"/tooling/tests" {
		return false
	}
	major := capturedRESTMajor(version)
	if major == 0 {
		return false
	}
	option := r.URL.RawQuery
	if option != "" && option != "testLevel=RunLocalTests" && option != "showAllMethods=true" {
		return false
	}
	contentTypes := r.Header.Values("Content-Type")
	headerlessObserved := len(contentTypes) == 0 && ((version == "v64.0" && option == "") || (version == "v67.0" && option == "testLevel=RunLocalTests") || (version == "v68.0" && option == "showAllMethods=true"))
	if !(len(contentTypes) == 1 && contentTypes[0] == "application/json") && !headerlessObserved {
		return false
	}
	if major < 64 {
		writeSalesforceError(w, errUnknownTooling, "The requested resource does not exist")
		return true
	}
	invalid := (option == "testLevel=RunLocalTests" && version != "v68.0") || (option == "showAllMethods=true" && version == "v68.0")
	if invalid {
		name := "testLevel"
		if option == "showAllMethods=true" {
			name = "showAllMethods"
		}
		message := "Parameter " + name + " is not valid for API version " + strings.TrimPrefix(version, "v") + "."
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "BAD_REQUEST", Message: message}})
		return true
	}
	if s.Index == nil || s.Index.Subset || s.Source.Project.Root == "" || s.Index.Project.Root != s.Source.Project.Root ||
		len(s.Source.Project.FlowFiles) != 0 || len(apextest.Discover(*s.Index, apextest.Options{})) != 0 {
		return false
	}
	writeJSON(w, http.StatusOK, map[string]any{"apexTestClasses": []any{}, "message": nil, "nextRecordsUrl": nil, "size": 0, "testSetSignature": ""})
	return true
}

// Built-in symbol lookup is independent of the project and test inventory.
func (s *Server) serveCapturedBuiltinSymbols(w http.ResponseWriter, r *http.Request, parts []string) bool {
	if len(parts) != 5 || parts[0] != "services" || parts[1] != "data" || parts[3] != "tooling" || parts[4] != "symbols" || !bodylessGET(r) || len(r.Header.Values("Accept")) != 0 || r.URL.ForceQuery {
		return false
	}
	version := parts[2]
	if r.URL.EscapedPath() != "/services/data/"+version+"/tooling/symbols" {
		return false
	}
	options, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(options) != 3 || !slices.Equal(options["category"], []string{"builtin"}) ||
		!slices.Equal(options["namespace"], []string{"System"}) || len(options["name"]) != 1 || options.Get("name") == "" {
		return false
	}
	major := capturedRESTMajor(version)
	if major == 0 {
		return false
	}
	contentTypes := r.Header.Values("Content-Type")
	if !(len(contentTypes) == 1 && contentTypes[0] == "application/json") && !(len(contentTypes) == 0 && version == "v67.0") {
		return false
	}
	if major < 67 {
		writeSalesforceError(w, errUnknownTooling, "The requested resource does not exist")
		return true
	}
	name := options.Get("name")
	if name == "ApexPages" {
		writeJSON(w, http.StatusOK, json.RawMessage(capturedBuiltinApexPagesSymbols))
		return true
	}
	// A recognized builtin without a modeled stub retains the unsupported endpoint.
	for _, typ := range typesys.StandardPlatformSymbolView() {
		if strings.EqualFold(typ.Name, "System."+name) || (strings.EqualFold(typ.Namespace, "System") && strings.EqualFold(typ.Name, name)) {
			return false
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"typeStubs": []any{}})
	return true
}

// An empty compile-results request is valid for both empty and populated projects.
func (s *Server) serveCapturedEmptyCompileResults(w http.ResponseWriter, r *http.Request, parts []string) bool {
	if len(parts) != 5 || parts[0] != "services" || parts[1] != "data" || parts[3] != "tooling" || parts[4] != "apexCompileResults" || r.Method != http.MethodPost || r.URL.RawQuery != "" || r.URL.ForceQuery || r.Body == nil {
		return false
	}
	version := parts[2]
	if r.URL.EscapedPath() != "/services/data/"+version+"/tooling/apexCompileResults" || len(r.Header.Values("Content-Type")) != 1 || r.Header.Get("Content-Type") != "application/json" || len(r.Header.Values("Accept")) != 0 {
		return false
	}
	major := capturedRESTMajor(version)
	if major == 0 {
		return false
	}
	if major < 68 {
		writeSalesforceError(w, errUnknownTooling, "The requested resource does not exist")
		return true
	}
	// Keep a finite bound for the Tooling payload, including JSON whitespace.
	// The capture includes a padded empty object larger than the generic write limit.
	var options *struct{}
	err := decodeJSONReader(http.MaxBytesReader(w, r.Body, maxStagedRequestBytes), &options, (*json.Decoder).DisallowUnknownFields)
	if writeRequestBodyLimitError(w, err) {
		return true
	}
	if err != nil {
		if field, found := strings.CutPrefix(err.Error(), "json: unknown field "); found {
			name, err := strconv.Unquote(field)
			if err == nil {
				writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_INPUT", Message: "Unrecognized field '" + name + "' found in request payload."}})
				return true
			}
		}
		return false
	}
	if options == nil {
		return false
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": []any{}, "status": "OK"})
	return true
}

// Tooling discovery and SOQL resources predate the general REST API window.
func historicalToolingQueryRoute(r *http.Request, parts []string, version string) bool {
	if capturedRESTMajor(version) == 0 || len(parts) < 4 || parts[3] != "tooling" {
		return false
	}
	if len(parts) == 4 {
		return r.Method == http.MethodGet
	}
	// "sf apex get log" reads a log and its Body at the version of the project.
	if len(parts) >= 7 && parts[4] == "sobjects" && parts[5] == "ApexLog" {
		return r.Method == http.MethodGet && (len(parts) == 7 || len(parts) == 8 && parts[7] == "Body")
	}
	if parts[4] == "queryAll" {
		return len(parts) == 5
	}
	return parts[4] == "query" && r.Method == http.MethodGet && (len(parts) == 5 || len(parts) == 6)
}

func (s *Server) handleTooling(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	// Validate the route and method before checking an actual read.
	allowed := func(name, method string) bool {
		if a := s.dataAccess(r); a != nil && !a.Object(name, method) {
			writeSalesforceError(w, errUnknownTooling, nativeRESTResourceNotFoundMessage)
			return false
		}
		return true
	}
	switch {
	case len(parts) == 0:
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, toolingDiscoveryPayload(version))
	case len(parts) >= 2 && parts[0] == "glade":
		s.handleToolingGladeCodeIntel(w, r, parts[1:])
	case len(parts) == 1 && parts[0] == "executeAnonymous":
		s.handleExecuteAnonymous(w, r, version, anonymousTooling, false)
	case len(parts) == 1 && parts[0] == "query":
		s.handleToolingQuery(w, r, version, false)
	case len(parts) == 1 && parts[0] == "queryAll":
		if r.Method == http.MethodOptions {
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			return
		}
		writeSalesforceError(w, errUnknownTooling, "The requested resource does not exist")
	case len(parts) == 2 && parts[0] == "query":
		if !storage.IsSupportedRESTAPIVersion(version) {
			id, _, parsed := parseQueryLocatorToken(parts[1])
			state := s.queryLocators[id]
			// Virtual schema cursors use the field inventory of their issuing API.
			if parsed && state.nextPath == "tooling/query" && state.version != version &&
				state.query != nil && isToolingLocalSchemaQueryObject(state.query.Object) {
				writeSalesforceError(w, errUnknownEndpoint, "unsupported API version "+version)
				return
			}
		}
		s.handleQueryMore(w, r, parts[1], version)
	case len(parts) == 1 && parts[0] == "search":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Tooling search is not implemented in the local server")
	case len(parts) == 1 && parts[0] == "sobjects":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, "Tooling sObject discovery is not implemented in the local server")
			return
		}
		writeJSON(w, http.StatusOK, s.toolingSObjectsPayload(r, version))
	case len(parts) == 3 && parts[0] == "sobjects" && parts[2] == "describe":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if parts[1] == "PermissionSetAssignment" && capturedRESTMajor(version) >= 52 {
			s.handleObject(w, r, version, parts[1:])
			return
		}
		object, ok := s.Source.ToolingOrg.Objects[parts[1]]
		ok = ok && toolingObjectAvailable(version, parts[1])
		if !ok {
			if isToolingMetadataObject(parts[1]) {
				writeSalesforceError(w, errUnsupportedFeature, "Tooling sObject describe for "+parts[1]+" is not implemented in the local server")
				return
			}
			writeSalesforceError(w, errUnknownTooling)
			return
		}
		if !allowed(parts[1], "isAccessible") {
			return
		}
		payload := toolingDescribePayload(object.Definition)
		payload["createable"] = s.toolingObjectCreateable(parts[1])
		if a := s.dataAccess(r); a != nil {
			restrictDescribe(a, payload, parts[1])
		}
		writeJSON(w, http.StatusOK, payload)
	case len(parts) == 2 && parts[0] == "sobjects" && parts[1] == "ApexClass" && r.Method == http.MethodPost && s.toolingObjectCreateable(parts[1]):
		// Salesforce asks for Author Apex here. It is not measured, and
		// v0.5.4 accepted the create.
		s.createToolingApexClass(w, r, version)
	case len(parts) == 2 && parts[0] == "sobjects" && parts[1] == "MetadataContainer" && r.Method == http.MethodPost:
		s.createMetadataContainer(w, r)
	case len(parts) == 2 && parts[0] == "sobjects" && s.isModeledToolingObject(version, parts[1]) &&
		(r.Method == http.MethodGet || !toolingUsesMetadataMutationValidation(parts[1])):
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !allowed(parts[1], "isAccessible") {
			return
		}
		object := s.Source.ToolingOrg.Objects[parts[1]]
		writeJSON(w, http.StatusOK, toolingObjectResourcePayload(object.Definition, version))
	case len(parts) == 3 && parts[0] == "sobjects" && s.isModeledToolingObject(version, parts[1]) &&
		(r.Method == http.MethodGet || !toolingUsesMetadataMutationValidation(parts[1])):
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !allowed(parts[1], "isAccessible") {
			return
		}
		object := s.Source.ToolingOrg.Objects[parts[1]]
		record, ok := object.Records[storage.ID(parts[2])]
		if !ok {
			writeSalesforceError(w, errUnknownRecord)
			return
		}
		a := s.dataAccess(r)
		if !allowRecord(w, a, parts[1], record, nil) {
			return
		}
		writeJSON(w, http.StatusOK, readablePayload(a, parts[1], toolingRecordPayload(record, version)))
	case (len(parts) == 3 || len(parts) == 4 && parts[3] == "Body") && parts[0] == "sobjects" && parts[1] == "ApexLog" && parts[2] != "describe":
		s.handleApexLogRecord(w, r, version, parts[2:])
	case len(parts) == 2 && parts[0] == "sobjects" && isToolingMetadataObject(parts[1]):
		writeUnsupportedToolingMetadata(w, r, parts[1], "object collection", toolingCollectionMethods(parts[1])...)
	case len(parts) >= 3 && parts[0] == "sobjects" && isToolingMetadataObject(parts[1]):
		writeUnsupportedToolingMetadata(w, r, parts[1], "object record", toolingRecordMethods(parts[1])...)
	case len(parts) == 1 && parts[0] == "completions":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Tooling completions are not implemented in the local server")
	case len(parts) == 1 && (parts[0] == "runTestsAsynchronous" || parts[0] == "runTestsSynchronous"):
		writeUnsupportedToolingTestRun(w, r, parts[0])
	case len(parts) == 1 && parts[0] == "coverage":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Tooling ApexCodeCoverage resources are not implemented in the local server")
	default:
		writeSalesforceError(w, errUnknownTooling)
	}
}

func (s *Server) isModeledToolingObject(version, name string) bool {
	if s.Source.ToolingOrg.Objects == nil {
		return false
	}
	_, ok := s.Source.ToolingOrg.Objects[name]
	return ok && toolingObjectAvailable(version, name)
}

func toolingUsesMetadataMutationValidation(name string) bool {
	return name == "MetadataContainer" || isToolingDeployMemberObject(name)
}

func (s *Server) toolingObjectCreateable(name string) bool {
	return name == "MetadataContainer" || name == "ApexClass" && s.Source.Project.Root != ""
}

func toolingObjectAvailable(version, name string) bool {
	rng, versioned := generatedToolingObjectAvailability[name]
	return !versioned || rng.Allows(storage.NormalizeRESTAPIVersion(version))
}

func (s *Server) handleToolingQuery(w http.ResponseWriter, r *http.Request, version string, allRows bool) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	queryText := r.URL.Query().Get("q")
	query, err := soql.Parse(queryText)
	if message, refused := restQuerySyntaxError(queryText, query, err); refused {
		writeSalesforceError(w, errMalformedQuery, message)
		return
	}
	// Historical Tooling paging admits record queries only. Count readbacks
	// without the paging option use the regular Tooling query route.
	_, paging := restQueryBatchOption(r)
	if paging && historicalRESTQueryVersion(version) && !storage.IsSupportedRESTAPIVersion(version) &&
		(query.Count || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || query.Having != nil) {
		writeSalesforceError(w, errUnknownEndpoint, "unsupported API version "+version)
		return
	}
	if rejectOlderFieldsFunction(w, query, queryText, version) {
		return
	}
	if strings.EqualFold(query.Object, "Account") && !allRows {
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_TYPE", Message: "sObject type 'Account' is not supported."}})
		return
	}
	if strings.EqualFold(query.Object, "PermissionSetAssignment") && capturedRESTMajor(version) == 51 {
		writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_TYPE", Message: "sObject type 'PermissionSetAssignment' is not supported."}})
		return
	}
	if strings.EqualFold(query.Object, "ApexLog") && !allRows {
		s.handleApexLogQuery(w, r, version, queryText, query)
		return
	}
	_, held := storage.ResolveVisibleObjectName(*s.Org, query.Object)
	dataObject := held || restSchemaQueryObject(query) || isToolingLocalSchemaQueryObject(query.Object)
	org, objectName, modeled := s.toolingQueryOrg(query.Object, dataObject)
	if !modeled || !toolingObjectAvailable(version, objectName) {
		if !modeled && s.rejectToolingCustomObject(w, query.Object) {
			return
		}
		if dataObject {
			s.handleQuery(w, r, version, "tooling/query", allRows, false)
			return
		}
		if historicalRESTQueryVersion(version) {
			writeSalesforceError(w, errUnknownEndpoint, "unsupported API version "+version)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Tooling query for "+query.Object+" is not modeled in the local server")
		return
	}
	query.Object = objectName
	query.AllRows = allRows
	// Modeled Tooling definitions provide the field inventory for this route.
	org.Metadata.PackageFieldsNarrow = true
	org.Metadata.SourcelessPackageNamespaces = nil
	var ctx soql.ExecutionContext
	if !s.authorizeQuery(w, r, &org, &query, queryText, &ctx) {
		return
	}
	result, err := soql.ExecuteWithCacheAndContext(org, query, nil, ctx)
	if err != nil {
		if writeRESTSchemaQueryError(w, query, queryText, err) {
			return
		}
		writeQueryExecutionError(w, queryText, err, errInvalidField)
		return
	}
	if count, ok := restBareCount(query, result); ok {
		result.Rows = count
		result.Records = nil
	}
	records := result.Records
	for i := range records {
		records[i].RESTProjection = true
	}
	nextURL := ""
	batchSize, kind, message := restQueryContinuationBatchSize(r, maxQueryBatchSize)
	if kind != "" {
		writeSalesforceError(w, kind, message)
		return
	}
	if len(records) > batchSize {
		const nextPath = "tooling/query"
		locator := s.storeQueryLocator(queryLocatorState{creator: s.currentUser(r, "").ID,
			expiresAt: restQueryLocatorDeadline(version, false),
			totalSize: result.Rows, records: records, batchSize: maxQueryBatchSize, version: version,
			nextPath: nextPath, modeledTooling: true,
		})
		records = records[:batchSize]
		nextURL = queryNextURL(version, nextPath, locator, batchSize)
	}
	writeJSON(w, http.StatusOK, toolingQueryResultPayload(query.Object, result.Rows, nextURL == "", records, version, nextURL))
}

func isToolingLocalSchemaQueryObject(name string) bool {
	switch {
	case strings.EqualFold(name, "EntityDefinition"),
		strings.EqualFold(name, "EntityParticle"),
		strings.EqualFold(name, "FieldDefinition"),
		strings.EqualFold(name, "RelationshipDomain"),
		strings.EqualFold(name, "UserEntityAccess"),
		strings.EqualFold(name, "UserFieldAccess"):
		return true
	default:
		return false
	}
}

func (s *Server) toolingSObjectsPayload(r *http.Request, version string) map[string]any {
	a := s.dataAccess(r)
	base := "/services/data/" + version + "/tooling/sobjects/"
	names := make([]string, 0, len(s.Source.ToolingOrg.Objects))
	for name := range s.Source.ToolingOrg.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	objects := make([]map[string]any, 0, len(names))
	for _, name := range names {
		if !toolingObjectAvailable(version, name) || a != nil && !a.Object(name, "isAccessible") {
			continue
		}
		def := s.Source.ToolingOrg.Objects[name].Definition
		objects = append(objects, map[string]any{
			"name":         name,
			"label":        labelOrFallback(def.Label, name),
			"keyPrefix":    def.KeyPrefix,
			"queryable":    true,
			"retrieveable": true,
			"createable":   s.toolingObjectCreateable(name) && (a == nil || a.Object(name, "isCreateable")),
			"updateable":   false,
			"deletable":    false,
			"url":          base + name,
			"describe":     base + name + "/describe",
		})
	}
	return map[string]any{"sobjects": objects}
}

func toolingDescribePayload(def storage.ObjectDefinition) map[string]any {
	payload := describePayload(def, nil)
	payload["createable"] = false
	payload["updateable"] = false
	payload["deletable"] = false
	payload["custom"] = false
	payload["retrieveable"] = true
	return payload
}

func toolingObjectResourcePayload(def storage.ObjectDefinition, version string) map[string]any {
	base := "/services/data/" + version + "/tooling/sobjects/" + def.APIName
	return map[string]any{
		"name":           def.APIName,
		"label":          labelOrFallback(def.Label, def.APIName),
		"keyPrefix":      def.KeyPrefix,
		"objectDescribe": base + "/describe",
		"describe":       base + "/describe",
		"url":            base,
		"urls": map[string]string{
			"rowTemplate": base + "/{ID}",
			"describe":    base + "/describe",
		},
	}
}

func toolingQueryResultPayload(objectName string, totalSize int, done bool, records []storage.Record, version, nextURL string) map[string]any {
	return toolingQueryEnvelope(objectName, totalSize, done, toolingRecordsPayload(records, version), nextURL)
}

func toolingQueryEnvelope(objectName string, totalSize int, done bool, records []map[string]any, nextURL string) map[string]any {
	payload := queryResultEnvelope(totalSize, done, records, nextURL)
	payload["entityTypeName"] = nil
	if len(records) > 0 {
		payload["entityTypeName"] = objectName
	}
	payload["size"] = totalSize
	payload["queryLocator"] = nil
	if nextURL != "" {
		payload["queryLocator"] = nextURL[strings.LastIndexByte(nextURL, '/')+1:]
	}
	return payload
}

func toolingRecordsPayload(records []storage.Record, version string) []map[string]any {
	out := make([]map[string]any, 0, len(records))
	for _, record := range records {
		out = append(out, toolingRecordPayload(record, version))
	}
	return out
}

func toolingRecordPayload(record storage.Record, version string) map[string]any {
	objectName := record.Object
	out := recordPayload(record, version, objectName, record.ID)
	// A query record has no Id unless the query selected it.
	// NATIVE g2p_rest_query org.tsv tool-customobject-meta rest 62.0-68.0
	if _, selected := record.Fields["Id"]; record.RESTProjection && !selected {
		delete(out, "Id")
	}
	switch objectName {
	case "ApexClass", "ApexTrigger", "ApexPage", "ApexComponent":
		if apiVersion := record.Fields["ApiVersion"]; apiVersion.Kind == storage.ValueDecimal {
			out["ApiVersion"] = json.Number(apiVersion.Decimal)
		}
	}
	if attrs, ok := out["attributes"].(map[string]any); ok {
		attrs["url"] = "/services/data/" + version + "/tooling/sobjects/" + objectName + "/" + string(record.ID)
	}
	return out
}

func isToolingMetadataObject(name string) bool {
	switch name {
	case "ApexClass",
		"ApexTrigger",
		"ApexPage",
		"ApexComponent",
		"StaticResource",
		"ContainerMember",
		"ApexClassMember",
		"ApexTriggerMember",
		"ApexPageMember",
		"ApexComponentMember",
		"StaticResourceMember",
		"ApexLog",
		"TraceFlag",
		"DebugLevel",
		"ApexTestQueueItem",
		"ApexTestResult",
		"ApexCodeCoverage",
		"ApexCodeCoverageAggregate",
		"ApexOrgWideCoverage",
		"ContainerAsyncRequest",
		"MetadataContainer",
		"ApexTestRunResult",
		"ApexTestSuite",
		"ApexTestSuiteMembership":
		return true
	default:
		return false
	}
}

func toolingCollectionMethods(objectName string) []string {
	if isToolingReadOnlyObject(objectName) {
		return []string{http.MethodGet}
	}
	return []string{http.MethodGet, http.MethodPost}
}

func toolingRecordMethods(objectName string) []string {
	if isToolingReadOnlyObject(objectName) {
		return []string{http.MethodGet}
	}
	return []string{http.MethodGet, http.MethodPatch, http.MethodDelete}
}

func isToolingReadOnlyObject(name string) bool {
	switch name {
	case "ApexLog",
		"ApexTestResult",
		"ApexCodeCoverage",
		"ApexCodeCoverageAggregate",
		"ApexOrgWideCoverage",
		"ApexTestRunResult":
		return true
	default:
		return false
	}
}

func writeUnsupportedToolingMetadata(w http.ResponseWriter, r *http.Request, objectName, scope string, allowed ...string) {
	for _, method := range allowed {
		if r.Method == method {
			if !validateToolingMetadataRequest(w, r, objectName, scope) {
				return
			}
			writeSalesforceError(w, errUnsupportedFeature, "Tooling "+objectName+" "+scope+" access is not implemented in the local server")
			return
		}
	}
	writeMethodNotAllowed(w, allowed...)
}

func validateToolingMetadataRequest(w http.ResponseWriter, r *http.Request, objectName, scope string) bool {
	if r.Method != http.MethodPost && r.Method != http.MethodPatch && r.Method != http.MethodDelete {
		return true
	}
	body, ok := decodeOptionalJSONObject(w, r)
	if !ok {
		return false
	}
	if objectName == "ApexTestQueueItem" && scope == "object collection" && r.Method == http.MethodPost {
		if _, ok := body["ApexClassId"]; !ok {
			writeSalesforceError(w, errRequiredFieldMissing, "ApexTestQueueItem.ApexClassId is required")
			return false
		}
	}
	if isToolingDeployMemberObject(objectName) && scope == "object collection" && r.Method == http.MethodPost {
		if _, ok := body["MetadataContainerId"]; !ok {
			writeSalesforceError(w, errRequiredFieldMissing, objectName+".MetadataContainerId is required")
			return false
		}
	}
	return true
}

func isToolingDeployMemberObject(name string) bool {
	switch name {
	case "ContainerMember",
		"ApexClassMember",
		"ApexTriggerMember",
		"ApexPageMember",
		"ApexComponentMember",
		"StaticResourceMember":
		return true
	default:
		return false
	}
}

func writeUnsupportedToolingTestRun(w http.ResponseWriter, r *http.Request, endpoint string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	if _, ok := decodeOptionalJSONObject(w, r); !ok {
		return
	}
	writeSalesforceError(w, errUnsupportedFeature, "Tooling "+endpoint+" is not implemented in the local server; use glade test for local Apex test execution")
}

func decodeOptionalJSONObject(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, bool) {
	if r.Body == nil || r.Body == http.NoBody {
		return map[string]json.RawMessage{}, true
	}
	var body map[string]json.RawMessage
	if err := decodeRESTJSONDocument(r, r.Body, &body); err != nil {
		if err == io.EOF {
			return map[string]json.RawMessage{}, true
		}
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return nil, false
	}
	if body == nil {
		body = map[string]json.RawMessage{}
	}
	return body, true
}

func writeUnsupportedMetadataREST(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	switch {
	case len(parts) == 0:
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, metadataRESTDiscoveryPayload(version))
	case len(parts) == 1 && isMetadataReadDiscoveryRoute(parts[0]):
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, metadataReadDiscoveryUnsupportedMessage(parts[0]))
	case len(parts) >= 2 && parts[0] == "components":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST component read and discovery are not implemented in the local server; use source files and glade inspect/check for local metadata state")
	case len(parts) == 1 && parts[0] == "retrieveRequest":
		if !methodAllowed(r, http.MethodPost) {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if _, ok := decodeOptionalJSONObject(w, r); !ok {
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST retrieve requests are not implemented in the local server; no retrieve jobs are created locally")
	case len(parts) == 2 && parts[0] == "retrieveRequest":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST retrieve status is not implemented in the local server; no retrieve jobs are created locally")
	case len(parts) == 3 && parts[0] == "retrieveRequest" && parts[2] == "results":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST retrieve results are not implemented in the local server; no retrieve jobs are created locally")
	case len(parts) == 1 && parts[0] == "deployRequest":
		if !methodAllowed(r, http.MethodPost) {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if _, ok := decodeOptionalJSONObject(w, r); !ok {
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST deploy requests are not implemented in the local server; use source files and glade check/test for local validation")
	case len(parts) == 2 && parts[0] == "deployRequest":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST deploy status is not implemented in the local server; no deploy jobs are created locally")
	case len(parts) == 3 && parts[0] == "deployRequest" && (parts[2] == "results" || parts[2] == "deployDetails"):
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		resource := "results"
		if parts[2] == "deployDetails" {
			resource = "details"
		}
		writeSalesforceError(w, errUnsupportedFeature, "Metadata REST deploy "+resource+" retrieval is not implemented in the local server; no deploy jobs are created locally")
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) handleMetadataREST(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	switch {
	case len(parts) == 0:
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, metadataRESTDiscoveryPayload(version))
	case len(parts) == 1 && (parts[0] == "describe" || parts[0] == "describeMetadata"):
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, metadataReadDiscoveryUnsupportedMessage(parts[0]))
			return
		}
		writeJSON(w, http.StatusOK, s.describeMetadataPayload(version))
	case len(parts) == 1 && parts[0] == "listMetadata":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, metadataReadDiscoveryUnsupportedMessage(parts[0]))
			return
		}
		writeJSON(w, http.StatusOK, s.listMetadataPayload(r))
	case len(parts) == 1 && parts[0] == "components":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, metadataReadDiscoveryUnsupportedMessage(parts[0]))
			return
		}
		writeJSON(w, http.StatusOK, s.metadataComponentsPayload("", ""))
	case len(parts) == 2 && parts[0] == "components":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, "Metadata REST component read and discovery are not implemented in the local server; use source files and glade inspect/check for local metadata state")
			return
		}
		writeJSON(w, http.StatusOK, s.metadataComponentsPayload(parts[1], ""))
	case len(parts) == 3 && parts[0] == "components":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		if !s.Source.hasData() {
			writeSalesforceError(w, errUnsupportedFeature, "Metadata REST component read and discovery are not implemented in the local server; use source files and glade inspect/check for local metadata state")
			return
		}
		component, ok := s.Source.componentBy[metadataComponentKey(parts[1], parts[2])]
		if !ok {
			writeSalesforceError(w, errUnknownEndpoint, "metadata component not found")
			return
		}
		writeJSON(w, http.StatusOK, s.metadataComponentPayload(component, true))
	default:
		writeUnsupportedMetadataREST(w, r, version, parts)
	}
}

func (s *Server) describeMetadataPayload(version string) map[string]any {
	counts := make(map[string]int)
	for _, component := range s.Source.Components {
		counts[component.Type]++
	}
	types := make([]string, 0, len(counts))
	for typ := range counts {
		types = append(types, typ)
	}
	sort.Strings(types)
	objects := make([]map[string]any, 0, len(types))
	for _, typ := range types {
		objects = append(objects, map[string]any{
			"xmlName":        typ,
			"directoryName":  metadataDirectoryName(typ),
			"inFolder":       false,
			"metaFile":       metadataTypeHasMetaFile(typ),
			"childXmlNames":  []string{},
			"suffix":         metadataSuffix(typ),
			"localFileCount": counts[typ],
		})
	}
	return map[string]any{
		"metadataObjects":       objects,
		"organizationNamespace": s.Source.Project.Namespace,
		"partialSaveAllowed":    false,
		"testRequired":          false,
		"version":               version,
	}
}

func (s *Server) listMetadataPayload(r *http.Request) map[string]any {
	typ := strings.TrimSpace(firstNonEmptyQuery(r.URL.Query(), "type", "typeName", "metadataType"))
	components := make([]map[string]any, 0)
	for _, component := range s.Source.Components {
		if typ != "" && !strings.EqualFold(component.Type, typ) {
			continue
		}
		components = append(components, metadataFileProperties(component))
	}
	return map[string]any{
		"result": components,
		"size":   len(components),
	}
}

func (s *Server) metadataComponentsPayload(typ, fullName string) map[string]any {
	components := make([]map[string]any, 0)
	for _, component := range s.Source.Components {
		if typ != "" && !strings.EqualFold(component.Type, typ) {
			continue
		}
		if fullName != "" && !strings.EqualFold(component.FullName, fullName) {
			continue
		}
		components = append(components, s.metadataComponentPayload(component, false))
	}
	return map[string]any{"components": components, "size": len(components)}
}

func (s *Server) metadataComponentPayload(component metadataComponent, includeContent bool) map[string]any {
	payload := metadataFileProperties(component)
	payload["id"] = string(component.ID)
	if includeContent {
		if component.Deployed || component.Content != "" {
			payload["content"] = component.Content
		} else if data, err := os.ReadFile(component.FileName); err == nil {
			payload["content"] = string(data)
		}
	}
	return payload
}

func metadataFileProperties(component metadataComponent) map[string]any {
	return map[string]any{
		"type":            component.Type,
		"fullName":        component.FullName,
		"fileName":        filepath.ToSlash(component.FileName),
		"manageableState": "unmanaged",
	}
}

func firstNonEmptyQuery(values url.Values, names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(values.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

func metadataDirectoryName(typ string) string {
	switch typ {
	case "ApexClass":
		return "classes"
	case "ApexTrigger":
		return "triggers"
	case "ApexPage":
		return "pages"
	case "ApexComponent":
		return "components"
	case "CustomObject", "CustomField", "RecordType", "ValidationRule", "ListView", "CompactLayout":
		return "objects"
	case "Layout":
		return "layouts"
	case "StaticResource":
		return "staticresources"
	case "Workflow":
		return "workflows"
	default:
		return strings.ToLower(typ)
	}
}

func metadataSuffix(typ string) string {
	switch typ {
	case "ApexClass":
		return "cls"
	case "ApexTrigger":
		return "trigger"
	case "ApexPage":
		return "page"
	case "ApexComponent":
		return "component"
	case "Layout":
		return "layout"
	case "ListView":
		return "listView"
	case "CompactLayout":
		return "compactLayout"
	case "StaticResource":
		return "resource"
	default:
		return ""
	}
}

func metadataTypeHasMetaFile(typ string) bool {
	switch typ {
	case "ApexClass", "ApexTrigger", "ApexPage", "ApexComponent", "StaticResource":
		return true
	default:
		return strings.HasSuffix(typ, "Layout") || typ == "ListView"
	}
}

func (s *Server) handleBulkJobs(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) < 1 {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, bulkJobsDiscoveryPayload(version))
		return
	}
	switch parts[0] {
	case "query":
		s.handleBulkQueryJob(w, r, version, parts[1:])
	case "ingest":
		s.handleBulkIngest(w, r, version, parts[1:])
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

type bulkQueryJob struct {
	creator   storage.ID
	created   time.Time
	id        string
	operation string
	version   string
	object    string
	fields    []string
	records   []storage.Record
}

func (s *Server) handleBulkQueryJob(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	switch {
	case len(parts) == 0:
		if !methodAllowed(r, http.MethodGet, http.MethodPost) {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
			return
		}
		if r.Method == http.MethodPost {
			s.createBulkQueryJob(w, r, version)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query jobs are not implemented in the local server")
	case len(parts) == 1:
		if !methodAllowed(r, http.MethodGet, http.MethodPatch, http.MethodDelete) {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPatch, http.MethodDelete)
			return
		}
		if r.Method == http.MethodGet {
			s.writeBulkQueryJobRecord(w, r, parts[0])
			return
		}
		if r.Method == http.MethodPatch {
			if _, ok := decodeOptionalJSONObject(w, r); !ok {
				return
			}
		}
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query job records are not implemented in the local server")
	case len(parts) == 2 && parts[1] == "results":
		if !methodAllowed(r, http.MethodGet) {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		s.writeBulkQueryJobPagedResults(w, r, version, parts[0])
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

func (s *Server) createBulkQueryJob(w http.ResponseWriter, r *http.Request, version string) {
	body, ok := decodeOptionalJSONObject(w, r)
	if !ok {
		return
	}
	operation := bulkJSONString(body, "operation")
	if operation == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "operation is required")
		return
	}
	allRows := strings.EqualFold(operation, "queryAll")
	switch {
	case allRows:
		operation = "queryAll"
	case strings.EqualFold(operation, "query"):
		operation = "query"
	default:
		writeSalesforceError(w, errUnsupportedFeature, "Only Bulk API v2 query and queryAll jobs are implemented in the local server")
		return
	}
	queryText := bulkJSONString(body, "query")
	if strings.TrimSpace(queryText) == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "query is required")
		return
	}
	query, err := soql.Parse(queryText)
	if err != nil {
		writeSalesforceError(w, errMalformedQuery, err.Error())
		return
	}
	if len(query.ChildQueries) > 0 || len(query.Typeofs) > 0 || len(query.Aggregates) > 0 || query.Count {
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query jobs support simple local SOQL projections only")
		return
	}
	if !bulkQueryHasSimpleScalarProjection(query) {
		writeSalesforceError(w, errUnsupportedFeature, "Bulk API v2 query jobs support simple scalar field projections only")
		return
	}
	query.AllRows = query.AllRows || allRows
	user := s.currentUser(r, "")
	org := *s.Org
	ctx := soql.ExecutionContext{SetupUserID: user.ID, Locale: userString(user, "LocaleSidKey", "")}
	if !s.authorizeQuery(w, r, &org, &query, queryText, &ctx) {
		return
	}
	result, err := soql.ExecuteWithCacheAndContext(org, query, nil, ctx)
	if err != nil {
		writeQueryExecutionError(w, queryText, err, errAPIError)
		return
	}
	if s.bulkQueryJobs == nil {
		s.bulkQueryJobs = make(map[string]bulkQueryJob)
	}
	s.nextBulkJobID++
	id := s.localJobID("750", s.nextBulkJobID)
	fields := append([]string(nil), query.Fields...)
	objectName := query.Object
	if canonical, ok := storage.ResolveVisibleObjectName(*s.Org, objectName); ok {
		objectName = canonical
	}
	object := s.Org.Objects[objectName]
	for i, field := range fields {
		if strings.EqualFold(field, "Id") {
			fields[i] = "Id"
		} else if canonical, ok := storage.ResolveFieldName(object.Definition, s.Org.Namespace, field); ok {
			fields[i] = canonical
		}
	}
	job := bulkQueryJob{
		creator:   user.ID,
		created:   time.Now().UTC(),
		id:        id,
		operation: operation,
		version:   version,
		object:    objectName,
		fields:    fields,
		records:   cloneQueryRecords(result.Records),
	}
	if !bulkQueryUsesSelectOrder(version) {
		sort.SliceStable(job.fields, func(i, j int) bool {
			return strings.ToLower(job.fields[i]) < strings.ToLower(job.fields[j])
		})
	}
	s.bulkQueryJobs[id] = job
	writeBulkJSON(w, http.StatusOK, bulkQueryJobPayload(job, true))
}

func bulkQueryHasSimpleScalarProjection(query soql.Query) bool {
	if len(query.Fields) == 0 {
		return false
	}
	for _, field := range query.Fields {
		if strings.ContainsAny(field, "(). ") {
			return false
		}
	}
	return true
}

func (s *Server) writeBulkQueryJobRecord(w http.ResponseWriter, r *http.Request, id string) {
	job, ok := s.lookupBulkQueryJob(r, id)
	if !ok {
		writeSalesforceError(w, errUnknownEndpoint, "Bulk API v2 query job not found")
		return
	}
	writeBulkJSON(w, http.StatusOK, bulkQueryJobPayload(job, false))
}

// lookupBulkQueryJob finds a job that the caller may read. Its records were
// selected with the access of its creator.
func (s *Server) lookupBulkQueryJob(r *http.Request, id string) (bulkQueryJob, bool) {
	job, ok := s.bulkQueryJobs[id]
	if !ok || !s.mayUseBulkJob(r, job.creator) {
		return bulkQueryJob{}, false
	}
	return job, true
}

func bulkQueryJobPayload(job bulkQueryJob, create bool) map[string]any {
	state := "JobComplete"
	if create {
		state = "UploadComplete"
	}
	p := bulkJobPayload(job.id, job.operation, job.object, job.version, state, job.creator, job.created, job.created)
	p["lineEnding"] = "LF"
	p["columnDelimiter"] = "COMMA"
	if !create {
		p["jobType"] = "V2Query"
		p["retries"] = 0
		p["totalProcessingTime"] = 0
		p["numberRecordsProcessed"] = len(job.records)
		if canonicalRESTMajor(job.version) >= 60 {
			p["isPkChunkingSupported"] = false
		}
	}
	return p
}

func bulkJSONString(body map[string]json.RawMessage, key string) string {
	raw, ok := body[key]
	if !ok {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	return value
}

func bulkCSVValue(record storage.Record, field string) string {
	if strings.EqualFold(field, "Id") {
		return string(record.ID)
	}
	value, ok := record.Fields[field]
	if !ok {
		for name, candidate := range record.Fields {
			if strings.EqualFold(name, field) {
				value = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		return ""
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return value.String
	case storage.ValueInteger:
		return strconv.FormatInt(value.Integer, 10)
	case storage.ValueBoolean:
		return strconv.FormatBool(value.Boolean)
	case storage.ValueDecimal:
		return value.Decimal
	case storage.ValueID:
		return string(value.ID)
	default:
		return ""
	}
}

func localBulkJobCollectionPayload() map[string]any {
	return map[string]any{
		"done":           true,
		"records":        []any{},
		"nextRecordsUrl": nil,
	}
}
