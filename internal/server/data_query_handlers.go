package server

import (
	"container/heap"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"weak"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func (s *Server) objectNameForRecordID(id storage.ID) string {
	for objectName, object := range s.Org.Objects {
		if s.Org.SuppressesSpreadObject(objectName) {
			continue
		}
		if stored, ok := object.Records[id]; ok && !stored.System.IsDeleted {
			return objectName
		}
	}
	prefix := ""
	if len(id) >= 3 {
		prefix = string(id[:3])
	}
	match := ""
	for objectName, object := range s.Org.Objects {
		if s.Org.SuppressesSpreadObject(objectName) {
			continue
		}
		if object.Definition.KeyPrefix != prefix {
			continue
		}
		if match != "" {
			return ""
		}
		match = objectName
	}
	return match
}

func (s *Server) commitOrg(org storage.OrgState) error {
	return s.commitOrgWithPersistence(org, s.persistOrg)
}

func (s *Server) commitOrgWithPersistence(org storage.OrgState, persist func(storage.OrgState) error) error {
	// Criteria sharing rules take effect when the transaction commits.
	if err := dml.ReconcileCriteriaSharing(&org); err != nil {
		return err
	}
	if err := persist(org); err != nil {
		return err
	}
	if s.Org.OrgID != org.OrgID {
		s.clearRecentUsers()
		s.clearPreviewState()
		s.clearBulkIngestJobs()
		s.bulkQueryJobs = nil
		s.bulkV1Jobs = nil
		s.queryLocators = nil
		s.queryOrder = queryLocatorOrder{}
		revokeServerTokens(s)
	} else if hasIssuedTokens() {
		revokeChangedUsers(s, s.Org.Objects["User"].Records, org.Objects["User"].Records)
	}
	s.Org.Replace(org)
	return nil
}

func (s *Server) newDMLEngine(r *http.Request, org *storage.OrgState) dml.Engine {
	engine := dml.NewEngine(org)
	engine.Options.ValidateLookupInsertIDs = true
	// A journal lets each row's rollback point undo its own changes. Without
	// one the engine snapshots the org per row, which shares every record map
	// and copies the written object's records again on the next row.
	engine.IsolationJournal = storage.NewIsolationJournal(org)
	if user := s.currentUser(r, ""); user.ID != "" {
		engine.UserID = user.ID
	}
	return engine
}

func (s *Server) persistOrg(org storage.OrgState) error {
	if s.Store == nil {
		return nil
	}
	return s.Store.Save(org)
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request, version string, nextPath string, allRows, head bool) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	if _, ok := r.URL.Query()["explain"]; ok {
		writeSalesforceError(w, errUnsupportedFeature, "SOQL query plan explain is not implemented in the local server")
		return
	}
	queryText := r.URL.Query().Get("q")
	query, err := soql.ParseAtWithFiscalYearStartMonth(queryText, time.Now().UTC(), soql.FiscalYearStartMonth(*s.Org))
	if err != nil {
		if !allRows && nextPath == "query" && (version == "v62.0" || version == "v68.0") {
			if message, ok := mixedDateListRESTMessage(queryText, err); ok {
				writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_QUERY_FILTER_OPERATOR", Message: message}})
				return
			}
		}
	}
	if message, refused := restQuerySyntaxError(queryText, query, err); refused {
		writeSalesforceError(w, errMalformedQuery, message)
		return
	}
	if rejectOlderFieldsFunction(w, query, queryText, version) {
		return
	}
	capturedDepth := nextPath == "query" && !allRows && capturedFourDeepRESTQuery(query, version, r.Header.Get("Content-Type") == "application/json") && capturedRESTQueryParameters(r, version)
	if capturedDepth {
		if major := capturedRESTMajor(version); major >= 50 && major < 58 {
			writeSalesforceError(w, errMalformedQuery, "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.")
			return
		}
	}
	if allRows {
		query.AllRows = true
	}
	api := strings.TrimPrefix(version, "v")
	userFields := restQueryUsesUserSchema(query)
	tooling := nextPath == "tooling/query"
	profileQuery := strings.EqualFold(query.Object, "Profile") && s.plainDeveloperRESTUsers()
	if profileQuery && !tooling {
		if err := prepareRESTProfileQuery(&query, queryText, api, s.Org.Objects["Profile"].Definition); err != nil {
			writeSalesforceError(w, errMalformedQuery, err.Error())
			return
		}
	}
	if tooling && strings.EqualFold(query.Object, "User") && s.plainDeveloperRESTUsers() && unavailableToolingProfileRelation(query) {
		message := strings.Replace(soql.MissingColumnMessage("Profile", "User"), "No such column", "No such relation", 1)
		writeSalesforceError(w, errInvalidField, message)
		return
	}
	schemaQuery := restSchemaQueryObject(query) || userFields
	for _, field := range query.Fields {
		// Salesforce reserves the lowercase expr prefix for generated result keys.
		if alias := queryFieldOutputName(field); alias != field && strings.HasPrefix(alias, "expr") &&
			(capturedRESTMajor(version) >= 65 || historicalRESTQueryVersion(version) && historicalAggregateQuery(query)) {
			writeSalesforceError(w, errMalformedQuery, "alias is reserved: "+alias)
			return
		}
	}
	user := s.currentUser(r, "")
	decimalProjection := nextPath == "query" && capturedRESTMajor(version) != 0 && s.restQuerySelectsDecimal(query, false)
	context := soql.ExecutionContext{
		APIVersion: api, SetupUserID: user.ID, Locale: userString(user, "LocaleSidKey", ""),
		CommittedQueryPopulation: nextPath == "query",
		RESTProjection:           capturedRESTDataProjection(query, version) || schemaQuery || decimalProjection,
	}
	context.SeparateRelationshipIDs = context.RESTProjection
	org := s.restQueryOrg(query, version, nextPath)
	// Resolving a cold Knowledge object can migrate legacy Organization records.
	if org.Features == nil && nextPath == "query" && !allRows && capturedKnowledgeFieldQuery(queryText, capturedRESTMajor(version)) {
		org = org.CloneObjectsShallow(0)
	}
	org = restSchemaQueryView(org, query, version, tooling, userFields)
	if tooling && profileQuery {
		org = toolingProfileQueryView(org)
	}
	org.RESTQueryVersion = api
	// Only the captured versions carry version-specific particle facets;
	// every other version keeps the shared virtual schema tables.
	if nextPath == "tooling/query" && !allRows && strings.EqualFold(query.Object, "EntityParticle") && (api == "62.0" || api == "67.0") {
		org.ToolingQueryVersion = api
	}
	result, err := soql.ExecuteWithCacheAndContext(org, query, nil, context)
	if err != nil {
		if (schemaQuery || profileQuery) && writeRESTSchemaQueryError(w, query, queryText, err) {
			return
		}
		writeQueryExecutionError(w, queryText, err, errInvalidField)
		return
	}
	major := capturedRESTMajor(version)
	dataPages := major >= 50 && !allRows && nextPath == "query"
	capturedBatch := major >= 62 || historicalRESTQueryVersion(version) && historicalAccountBatchRequest(r, query, dataPages)
	batchSize, usesURLBatchSize, errorKind, message := queryBatchSize(r, version, capturedBatch, nextPath == "query")
	if dataPages && errorKind == errMalformedQuery &&
		r.Header.Get("Sforce-Query-Options") == "" && result.Rows > maxQueryBatchSize {
		batchSize, usesURLBatchSize, errorKind = maxQueryBatchSize, false, ""
	}
	if errorKind != "" {
		writeSalesforceError(w, errorKind, message)
		return
	}
	if head {
		writeJSON(w, http.StatusOK, nil)
		return
	}
	if nextPath == "query" && !usesURLBatchSize && result.Rows == 1 && len(query.ChildQueries) == 1 {
		child := query.ChildQueries[0]
		parent := result.Records[0]
		children := parent.Children[child.Relationship]
		// A parent uses one position in the first page's row budget. When its
		// children spill, Salesforce issues independent parent and child cursors.
		if len(children) >= batchSize && batchSize > 1 {
			deadline := restQueryLocatorDeadline(version, false)
			historical := dataPages && major < 56
			childCursor := s.storeQueryLocator(queryLocatorState{records: children, totalSize: len(children), query: &child.Query,
				batchSize: batchSize, version: version, nextPath: nextPath, expiresAt: deadline, historical: historical})
			parentCursor := s.storeQueryLocator(queryLocatorState{totalSize: 1, terminalOffset: 1, batchSize: batchSize,
				version: version, nextPath: nextPath, expiresAt: deadline, historical: historical})
			parent.Children = nil
			record := s.queryRecordPayload(parent, version, &query)
			take := batchSize - 1
			record[child.Relationship] = s.queryResultPayload(len(children), false, children[:take], version, queryNextURL(version, nextPath, childCursor, take), &child.Query)
			payload := queryResultEnvelope(1, false, []map[string]any{record}, queryNextURL(version, nextPath, parentCursor, 1))
			addQueryColumnMetadata(payload, r, query)
			writeJSON(w, http.StatusOK, payload)
			return
		}
	}
	if result.Rows <= batchSize {
		if nextPath == "tooling/query" && schemaQuery {
			records := s.queryRecordsPayload(result.Records, version, &query)
			writeJSON(w, http.StatusOK, toolingQueryEnvelope(query.Object, result.Rows, true, records, ""))
			return
		}
		totalSize := result.Rows
		if count, ok := restBareCount(query, result); ok && nextPath == "query" {
			totalSize = count
			result.Records = nil
		}
		payload := s.queryResultPayload(totalSize, true, result.Records, version, "", &query)
		if capturedDepth && capturedRESTMajor(version) >= 58 && capturedRESTMajor(version) <= 68 {
			capturedRESTQueryProjection(payload["records"].([]map[string]any), query)
		}
		addQueryColumnMetadata(payload, r, query)
		writeJSON(w, http.StatusOK, payload)
		return
	}
	// The historical aggregate and decimal field captures cover complete results only.
	if historicalRESTQueryVersion(version) && (historicalAggregateQuery(query) || decimalProjection) && !storage.IsSupportedRESTAPIVersion(version) {
		writeSalesforceError(w, errUnknownEndpoint, "unsupported API version "+version)
		return
	}
	stateBatchSize := batchSize
	if nextPath == "query" && capturedRESTMajor(version) >= 62 && r.Header.Get("Sforce-Query-Options") != "" {
		bare := r.Clone(r.Context())
		bare.Header.Del("Sforce-Query-Options")
		size, fromURL, errKind, _ := queryBatchSize(bare, version, true, true)
		// A valid URL value can still control the headerless continuation.
		usesURLBatchSize = fromURL
		if errKind == "" {
			stateBatchSize = size
		} else {
			// The initial header overrides an invalid URL size. A headerless
			// continuation uses the usual default when the URL has no usable size.
			stateBatchSize = maxQueryBatchSize
		}
	}
	locator := s.storeQueryLocator(queryLocatorState{
		expiresAt:  restQueryLocatorDeadline(version, usesURLBatchSize),
		totalSize:  result.Rows,
		records:    cloneQueryRecords(result.Records),
		query:      &query,
		batchSize:  stateBatchSize,
		version:    version,
		nextPath:   nextPath,
		historical: dataPages && capturedRESTMajor(version) < 56 && !usesURLBatchSize,
	})
	payload := s.queryResultPayload(result.Rows, false, result.Records[:batchSize], version, queryNextURL(version, nextPath, locator, batchSize), &query)
	addQueryColumnMetadata(payload, r, query)
	writeJSON(w, http.StatusOK, payload)
}

// restQuerySyntaxError reports a query that does not parse, or that uses WITH
// SECURITY_ENFORCED. REST refuses that mode before it resolves any name.
// NATIVE testdata/conformance/rest_query_access_mode/org.tsv rest 50.0-68.0
func restQuerySyntaxError(queryText string, query soql.Query, err error) (string, bool) {
	var syntax *soql.RESTSyntaxError
	switch {
	case errors.As(err, &syntax):
		return restQueryErrorAt(queryText, syntax.Offset, syntax.Message), true
	case err != nil:
		return err.Error(), true
	}
	offset, refused := soql.SecurityEnforcedOffset(query)
	if !refused {
		return "", false
	}
	return restQueryErrorAt(queryText, offset, "SECURITY_ENFORCED not allowed in this context"), true
}

// refusedRESTQueryRoute admits a query with a captured syntax error at the
// versions the local data API otherwise serves only for captured reads.
func refusedRESTQueryRoute(r *http.Request, parts []string, version string) bool {
	if r.Method != http.MethodGet || len(parts) != 4 || parts[3] != "query" && parts[3] != "queryAll" || !historicalRESTQueryVersion(version) {
		return false
	}
	query, err := soql.Parse(r.URL.Query().Get("q"))
	var syntax *soql.RESTSyntaxError
	_, refused := soql.SecurityEnforcedOffset(query)
	return errors.As(err, &syntax) || err == nil && refused
}

func restQueryErrorAt(query string, offset int, message string) string {
	lineStart := strings.LastIndexByte(query[:offset], '\n') + 1
	line, _, _ := strings.Cut(query[lineStart:], "\n")
	row := strings.Count(query[:lineStart], "\n") + 1
	position := offset - lineStart
	start, end := max(0, position-30), min(len(line), position+31)
	for start > 0 && line[start-1] != ' ' && line[start-1] != '\t' && line[start-1] != ',' {
		start--
	}
	for end < len(line) && line[end] != ' ' && line[end] != '\t' && line[end] != ',' {
		end++
	}
	return fmt.Sprintf("\n%s\n%s^\nERROR at Row:%d:Column:%d\n%s",
		line[start:end], strings.Repeat(" ", utf8.RuneCountInString(line[start:position])),
		row, utf8.RuneCountInString(line[:position])+1, message)
}

func writeQueryExecutionError(w http.ResponseWriter, queryText string, err error, invalidField serverErrorKind) {
	var issue *soql.QueryError
	if !errors.As(err, &issue) || issue.MissingColumn == "" {
		writeSalesforceError(w, errMalformedQuery, err.Error())
		return
	}
	if issue.FieldOffset != nil && *issue.FieldOffset >= 0 && *issue.FieldOffset < len(queryText) {
		writeSalesforceError(w, invalidField, restQueryErrorAt(queryText, *issue.FieldOffset, issue.Message))
		return
	}
	if issue.RESTVersionHidden {
		writeSalesforceError(w, invalidField, issue.Message)
		return
	}
	message := issue.Message
	if line, column, ok := soql.QueryFieldPosition(queryText, issue.MissingColumn); ok {
		queryLine := strings.Split(queryText, "\n")[line-1]
		message = fmt.Sprintf("\n%s\n%s^\nERROR at Row:%d:Column:%d\n%s",
			queryLine, strings.Repeat(" ", column-1), line, column, message)
	}
	writeSalesforceError(w, invalidField, message)
}

func (s *Server) handleQueryMore(w http.ResponseWriter, r *http.Request, token, requestVersion string) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	s.writeQueryLocatorPage(w, r, token, requestVersion)
}

// Follow a query or queryAll cursor at the API that emitted its URL. The
// R3G3-15 and R4G2-review-paged rows cover Account reads at destinations 50–64 and 66–68.
func (state queryLocatorState) supportsRESTReadContinuation(destination string) bool {
	major := capturedRESTMajor(destination)
	if state.nextPath != "query" || major == 0 || len(state.records) == 0 {
		return false
	}
	if destination == state.version {
		return true
	}
	if major == 65 || (state.version != "v62.0" && state.version != "v63.0" && state.version != "v67.0") {
		return false
	}
	q := state.query
	return orderedAccountNamePage(q) && len(q.Fields) == 1 && strings.EqualFold(q.Fields[0], "Name")
}

// The query and queryAll captures in g2p_rest_routes follow Account name-prefix
// pages at the neighboring API versions, wrapping between 50.0 and 68.0.
func (state queryLocatorState) supportsAdjacentAccountContinuation(r *http.Request, destination, token string) bool {
	issuer, target := capturedRESTMajor(state.version), capturedRESTMajor(destination)
	adjacent := issuer+1 == target || target+1 == issuer
	wrapped := issuer == 50 && target == 68 || issuer == 68 && target == 50
	if !adjacent && !wrapped {
		return false
	}
	q := state.query
	if state.nextPath != "query" || !orderedAccountNamePage(q) || len(q.Fields) != 2 ||
		!strings.EqualFold(q.Fields[0], "Id") || !strings.EqualFold(q.Fields[1], "Name") {
		return false
	}
	prefix, wildcard := strings.CutSuffix(q.Where.Value.String, "%")
	return wildcard && prefix != "" && !strings.ContainsAny(prefix, "%_\\") &&
		bodylessGET(r) && r.URL.RequestURI() == "/services/data/"+destination+"/query/"+token
}

func orderedAccountNamePage(q *soql.Query) bool {
	return q != nil && capturedAccountPageQuery(*q) && q.Where != nil && !q.Where.Not && strings.EqualFold(q.Where.Field, "Name") && q.Where.Op == "LIKE" &&
		strings.EqualFold(q.Order[0].Field, "Name") && !q.Order[0].Desc && q.Order[0].Nulls == "" &&
		len(q.GroupBy) == 0 && q.Having == nil && !q.HasLimit && !q.HasOffset && !q.HasFromRelationships() &&
		!q.ForUpdate && !q.ForView && !q.ForReference && q.UsingScope == "" && q.SecurityMode == "" && q.OptionsBind == "" && q.DataCategoryGroup == ""
}

func (s *Server) writeQueryLocatorPage(w http.ResponseWriter, r *http.Request, token, requestVersion string) {
	locator, offset, parsed := parseQueryLocatorToken(token)
	s.expireQueryLocators(time.Now())
	state, present := s.queryLocators[locator]
	requestMajor := capturedRESTMajor(requestVersion)
	olderDataWindow := capturedRESTDataVersion(requestVersion)
	terminal := state.terminalOffset != 0 && offset == state.terminalOffset
	if !parsed || !present || (offset >= len(state.records) && !terminal) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusBadRequest)
		} else if requestMajor != 0 {
			writeRESTQueryLocatorError(w, token, locator, present, !present && s.wasIssuedQueryLocator(locator), requestMajor >= 56)
		} else {
			writeSalesforceError(w, errUnknownEndpoint, "query locator not found or expired")
		}
		return
	}
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	batchSize := state.batchSize
	if state.modeledTooling {
		batchSize = maxQueryBatchSize
	}
	if state.modeledTooling || (state.nextPath == "query" && requestMajor != 0) {
		var errorKind serverErrorKind
		var message string
		if batchSize, errorKind, message = restQueryContinuationBatchSize(r, batchSize); errorKind != "" {
			writeSalesforceError(w, errorKind, message)
			return
		}
	}
	if terminal {
		offset = 0
	}
	end := offset + batchSize
	if end > len(state.records) {
		end = len(state.records)
	}
	records := state.records[offset:end]
	done := end >= len(state.records)
	version := state.version
	if state.nextPath == "query" && !state.modeledTooling && requestMajor >= 66 && requestMajor <= 68 {
		// Data REST continuations use the request version in record URLs.
		version = requestVersion
	}
	if state.supportsAdjacentAccountContinuation(r, requestVersion, token) ||
		state.nextPath == "query" && requestVersion != state.version && state.version == "v67.0" && state.supportsRESTReadContinuation(requestVersion) {
		version = requestVersion
	} else if state.nextPath == "query" && olderDataWindow && requestVersion != state.version {
		switch {
		case state.version == "v67.0", state.version == "v62.0", state.version == "v63.0" && requestVersion == "v62.0":
			version = requestVersion
		case !capturedRESTDataVersion(state.version):
			writeSalesforceError(w, errUnknownEndpoint, "query locator not found or expired")
			return
		}
	}
	nextURL := ""
	if done {
		if historicalRESTQueryVersion(requestVersion) && s.issuedEntitySharingQueryPage(r, requestVersion, token) {
			// Keep the issued cursor recognizable until expiry. Its consumed records
			// are unavailable for replay through the historical data endpoint.
			state.records = nil
			s.completeQueryLocator(locator, state)
		} else if olderDataWindow {
			if !state.completed {
				s.completeQueryLocator(locator, state)
			}
		} else {
			s.deleteQueryLocator(locator)
		}
	} else {
		nextVersion, nextPath := version, state.nextPath
		if nextPath == "" {
			nextPath = "query"
		}
		if requestMajor >= 62 || state.modeledTooling && historicalRESTQueryVersion(requestVersion) {
			nextVersion, nextPath = requestVersion, "query"
		}
		nextURL = queryNextURL(nextVersion, nextPath, locator, end)
	}
	if state.modeledTooling {
		// REST record routes read the org store, so these rows keep the Tooling URLs that resolve to them.
		writeJSON(w, http.StatusOK, queryResultEnvelope(state.totalSize, done, toolingRecordsPayload(records, state.version), nextURL))
		return
	}
	writeJSON(w, http.StatusOK, s.queryResultPayload(state.totalSize, done, records, version, nextURL, state.query))
}

func queryBatchSize(r *http.Request, version string, capturedVersion, restQuery bool) (int, bool, serverErrorKind, string) {
	values := r.URL.Query()["batchSize"]
	nativeRESTBatch := restQuery && capturedVersion
	if nativeRESTBatch {
		if name, unsupported := restQueryUnsupportedOption(r); unsupported {
			return 0, false, errInvalidArgumentType, name + " is not supported in: Sforce-Query-Options"
		}
	}
	if raw, present := restQueryBatchOption(r); present && (capturedVersion || restQuery && capturedRESTMajor(version) != 0) && (restQuery || len(values) == 0) {
		size, err := strconv.Atoi(raw)
		if nativeRESTBatch {
			if err != nil {
				return 0, false, errInvalidBatchSize, "invalid batch size: " + raw + " in: Sforce-Query-Options"
			}
			if size < 1 || size > maxQueryBatchSize {
				return 0, false, errInvalidBatchSize, "invalid batch size: " + raw
			}
			return max(size, minQueryHeaderBatchSize), false, "", ""
		}
		if err == nil && size >= minQueryHeaderBatchSize && size <= maxQueryBatchSize {
			return size, false, "", ""
		}
	}
	if restQuery && !capturedVersion && capturedRESTMajor(version) >= 50 && len(values) == 0 {
		if raw, ok := restQueryBatchOption(r); ok {
			if size, err := strconv.Atoi(raw); err == nil && size >= minQueryHeaderBatchSize && size <= maxQueryBatchSize {
				return size, false, "", ""
			}
		}
	}
	if len(values) == 0 || (nativeRESTBatch && len(values) > 1) {
		return maxQueryBatchSize, false, "", ""
	}
	size, valid := parseQueryURLBatchSize(values[0])
	if !valid {
		return 0, false, errMalformedQuery, "batchSize must be a positive integer no greater than 2000"
	}
	return size, true, "", ""
}

func parseQueryURLBatchSize(raw string) (int, bool) {
	size, err := strconv.Atoi(raw)
	return size, err == nil && size > 0 && size <= maxQueryBatchSize
}

// Salesforce rejects a Sforce-Query-Options name other than batchSize.
func restQueryUnsupportedOption(r *http.Request) (string, bool) {
	options := r.Header.Get("Sforce-Query-Options")
	if options == "" {
		return "", false
	}
	name, _, _ := strings.Cut(options, "=")
	name = strings.TrimSpace(name)
	return name, !strings.EqualFold(name, "batchSize")
}

// Unlike the batchSize URL parameter, the REST header applies only to the
// request that carries it, including a continuation request.
func restQueryContinuationBatchSize(r *http.Request, fallback int) (int, serverErrorKind, string) {
	if r.Header.Get("Sforce-Query-Options") == "" {
		return fallback, "", ""
	}
	if name, unsupported := restQueryUnsupportedOption(r); unsupported {
		return 0, errInvalidArgumentType, name + " is not supported in: Sforce-Query-Options"
	}
	raw, _ := restQueryBatchOption(r)
	size, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errInvalidBatchSize, "invalid batch size: " + raw + " in: Sforce-Query-Options"
	}
	if size < 1 || size > maxQueryBatchSize {
		return 0, errInvalidBatchSize, "invalid batch size: " + raw
	}
	return max(size, minQueryHeaderBatchSize), "", ""
}

func (s *Server) queryResultPayload(totalSize int, done bool, records []storage.Record, version string, nextURL string, query *soql.Query) map[string]any {
	return queryResultEnvelope(totalSize, done, s.queryRecordsPayload(records, version, query), nextURL)
}

// SOQL represents COUNT() as an aggregate row. REST exposes its value in
// totalSize and returns an empty records array.
func restBareCount(query soql.Query, result soql.Result) (int, bool) {
	if !query.Count || len(query.GroupBy) != 0 || query.Having != nil || len(result.Records) != 1 {
		return 0, false
	}
	count, ok := result.Records[0].Fields["expr0"]
	return int(count.Integer), ok
}

func queryResultEnvelope(totalSize int, done bool, records []map[string]any, nextURL string) map[string]any {
	payload := map[string]any{
		"totalSize": totalSize,
		"done":      done,
		"records":   records,
	}
	if nextURL != "" {
		payload["nextRecordsUrl"] = nextURL
	}
	return payload
}

func addQueryColumnMetadata(payload map[string]any, r *http.Request, query soql.Query) {
	if _, ok := r.URL.Query()["columns"]; !ok {
		return
	}
	payload["columnMetadata"] = queryColumnMetadata(query)
}

func queryColumnMetadata(query soql.Query) []map[string]any {
	columns := make([]map[string]any, 0, len(query.Fields)+len(query.ChildQueries)+len(query.Typeofs))
	for _, field := range query.Fields {
		columns = append(columns, queryFieldColumnMetadata(field))
	}
	for _, childQuery := range query.ChildQueries {
		columns = append(columns, map[string]any{
			"columnName":  childQuery.Relationship,
			"aggregate":   true,
			"joinColumns": queryColumnMetadata(childQuery.Query),
		})
	}
	for _, spec := range query.Typeofs {
		seen := make(map[string]bool)
		for _, object := range spec.WhenObjects() {
			for _, field := range spec.When[object] {
				name := spec.Relationship + "." + queryFieldOutputName(field)
				if !seen[strings.ToLower(name)] {
					columns = append(columns, map[string]any{"columnName": name})
					seen[strings.ToLower(name)] = true
				}
			}
		}
		for _, field := range spec.Else {
			name := spec.Relationship + "." + queryFieldOutputName(field)
			if !seen[strings.ToLower(name)] {
				columns = append(columns, map[string]any{"columnName": name})
				seen[strings.ToLower(name)] = true
			}
		}
	}
	return columns
}

func queryFieldColumnMetadata(field string) map[string]any {
	name := queryFieldOutputName(field)
	if queryFieldIsAggregate(field) {
		return map[string]any{
			"columnName":  name,
			"displayName": name,
			"aggregate":   true,
		}
	}
	return map[string]any{"columnName": name}
}

func queryFieldOutputName(field string) string {
	parts := strings.Fields(field)
	if len(parts) == 2 && !strings.Contains(parts[0], "(") {
		return parts[1]
	}
	if len(parts) == 2 && strings.Contains(parts[0], "(") {
		return parts[1]
	}
	return field
}

func queryFieldIsAggregate(field string) bool {
	field = strings.TrimSpace(field)
	open := strings.Index(field, "(")
	if open <= 0 {
		return false
	}
	fn := strings.ToUpper(strings.TrimSpace(field[:open]))
	switch fn {
	case "AVG", "COUNT", "COUNT_DISTINCT", "GROUPING", "MAX", "MIN", "SUM":
		return true
	default:
		return false
	}
}

func (s *Server) queryRecordsPayload(records []storage.Record, version string, query *soql.Query) []map[string]any {
	out := make([]map[string]any, 0, len(records))
	for _, record := range records {
		out = append(out, s.queryRecordPayload(record, version, query))
	}
	return out
}

func typeofs(query *soql.Query) []soql.TypeofSpec {
	if query == nil {
		return nil
	}
	return query.Typeofs
}

// restDecimalJSONNumber returns stored decimal text as a JSON number. Some
// write paths store decimal text verbatim (".5", "7."), and json.Number fails
// encoding on those after the response header is sent, so a finite decimal is
// rewritten in canonical form first. Text that is not a finite decimal is
// reported !ok and the caller keeps the stored string.
func restDecimalJSONNumber(text string) (json.Number, bool) {
	if isJSONNumberText(text) {
		return json.Number(text), true
	}
	if strings.ContainsAny(text, "/ \t\n\r\v\fpPxXoObB_") {
		return "", false
	}
	// Use the REST double conversion for scientific spellings such as
	// "+1.00E+01" and ".5e3" without expanding the exponent in big.Rat.
	if strings.ContainsAny(text, "eE") {
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return "", false
		}
		return restQueryDouble(number), true
	}
	var rat big.Rat
	if _, ok := rat.SetString(text); !ok {
		return "", false
	}
	scale, exact := rat.FloatPrec()
	if !exact {
		return "", false
	}
	return json.Number(rat.FloatString(scale)), true
}

// isJSONNumberText reports whether text is exactly a JSON number (RFC 8259
// section 6) with nothing around it. json.Valid is not enough: it accepts
// surrounding whitespace, which the encoder then rejects for json.Number.
func isJSONNumberText(text string) bool {
	i, n := 0, len(text)
	digits := func() int {
		start := i
		for i < n && text[i] >= '0' && text[i] <= '9' {
			i++
		}
		return i - start
	}
	if i < n && text[i] == '-' {
		i++
	}
	if i < n && text[i] == '0' {
		i++
	} else if i >= n || text[i] < '1' || text[i] > '9' || digits() == 0 {
		return false
	}
	if i < n && text[i] == '.' {
		i++
		if digits() == 0 {
			return false
		}
	}
	if i < n && (text[i] == 'e' || text[i] == 'E') {
		i++
		if i < n && (text[i] == '+' || text[i] == '-') {
			i++
		}
		if digits() == 0 {
			return false
		}
	}
	return i == n
}

func (s *Server) queryRecordPayload(record storage.Record, version string, query *soql.Query) map[string]any {
	row := recordPayload(record, version, record.Object, record.ID)
	for name, value := range record.Fields {
		if value.Kind == storage.ValueDecimal && name != "Id" && name != "attributes" {
			number, ok := restDecimalJSONNumber(value.Decimal)
			if !ok {
				continue
			}
			if strings.HasSuffix(strings.ToLower(record.Object), "__c") {
				definition := s.Org.Objects[record.Object].Definition
				if _, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, name); ok && restNumberWithoutScale(field) {
					row[name] = number
					continue
				}
			}
			if double, err := number.Float64(); err == nil && !math.IsNaN(double) && !math.IsInf(double, 0) {
				row[name] = restQueryDouble(double)
			}
		}
	}
	// REST renders a required User checkbox with its declared default when its
	// value has not been stored. This is a projection rule, including on parent
	// records; filters still evaluate the underlying value.
	if record.RESTProjection && record.Object == "User" {
		def := s.Org.Objects["User"].Definition
		for name, value := range row {
			if value != nil {
				continue
			}
			field := def.Fields[name]
			if field.Type == storage.FieldBoolean && field.Nillable != nil && !*field.Nillable &&
				(field.DefaultValue == "true" || field.DefaultValue == "false") {
				row[name] = field.DefaultValue == "true"
			}
		}
	}
	if _, selected := record.Fields["Id"]; record.RESTProjection && !selected {
		delete(row, "Id")
	}
	if query != nil && record.Object == "AggregateResult" && (capturedRESTMajor(version) >= 62 || historicalRESTQueryVersion(version) && historicalAggregateQuery(*query)) {
		if _, selected := record.Fields["Id"]; !selected {
			delete(row, "Id")
		}
		delete(row["attributes"].(map[string]any), "url")
		unaliased := 0
		for i, aggregate := range query.Aggregates {
			key := fmt.Sprintf("expr%d", i)
			// The record envelope reserves Id and attributes. Keep the
			// generated key when the alias cannot carry the aggregate value.
			if aggregate.Alias != "" && aggregate.Alias != "Id" && aggregate.Alias != "attributes" {
				delete(row, key)
				continue
			}
			if unaliased != i {
				if value, ok := row[key]; ok {
					delete(row, key)
					row[fmt.Sprintf("expr%d", unaliased)] = value
				}
			}
			unaliased++
		}
		return row
	}
	for relationship, parent := range record.ParentRelationships {
		if record.RESTProjection {
			row[relationship] = s.queryRecordPayload(parent, version, nil)
			if nested, ok := row[relationship].(map[string]any); ok && restPolymorphicRelationship(s.Org.Objects[record.Object].Definition, relationship) &&
				!restTypeofRelationship(query, relationship) {
				if attributes, ok := nested["attributes"].(map[string]any); ok {
					attributes["type"] = "Name"
				}
			}
		}
	}
	if record.RESTProjection {
		var paths []string
		for field := range row {
			if strings.Contains(field, ".") {
				paths = append(paths, field)
			}
		}
		sort.Strings(paths)
		for _, path := range paths {
			value := row[path]
			if s.addRESTRelationshipField(row, record, version, query, strings.Split(path, "."), value) {
				delete(row, path)
			}
		}
	}
	for relationship, children := range record.Children {
		row[relationship] = s.queryResultPayload(len(children), true, children, version, "", nil)
	}
	return row
}

// REST query decimals use double precision and retain the decimal point on
// whole values, including the mantissa in scientific notation.
func restQueryDouble(number float64) json.Number {
	format := byte('f')
	if abs := math.Abs(number); abs != 0 && (abs < 0.001 || abs >= 10000000) {
		format = 'e'
	}
	text := strconv.FormatFloat(number, format, -1, 64)
	mantissa, exponent, scientific := strings.Cut(text, "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	if scientific {
		power, _ := strconv.Atoi(exponent)
		mantissa += "E" + strconv.Itoa(power)
	}
	return json.Number(mantissa)
}

func restTypeofRelationship(query *soql.Query, relationship string) bool {
	for _, spec := range typeofs(query) {
		if strings.EqualFold(spec.Relationship, relationship) {
			return true
		}
	}
	return false
}

func (s *Server) addRESTRelationshipField(row map[string]any, record storage.Record, version string, query *soql.Query, parts []string, value any) bool {
	parent := row
	var container map[string]any
	object := record.Object
	for i, relationship := range parts[:len(parts)-1] {
		container = parent
		path := strings.Join(parts[:i+1], ".")
		id := record.QueryRelationshipIDs[strings.ToLower(path)]
		if projected, selected := record.GetField(path + ".Id"); selected {
			id = projected.ID
			if projected.Kind != storage.ValueID {
				// REST uses the projected Id as the relationship identity.
				// A label aliased to Id may prevent the parent from resolving.
				id = storage.ID(projected.String)
				if storage.ValidateID(id) != nil {
					parent[relationship] = nil
					return true
				}
			}
		}
		target := s.objectNameForRecordID(id)
		if child, exists := parent[relationship]; exists {
			switch nested := child.(type) {
			case map[string]any:
				parent = nested
			case restRelationshipWithAttributesAlias:
				parent = nested.fields
			default:
				return child == nil
			}
			object = target
			continue
		}
		if id == "" || target == "" {
			return false
		}
		responseType := target
		if restPolymorphicRelationship(s.Org.Objects[object].Definition, relationship) {
			responseType = "Name"
			for _, spec := range typeofs(query) {
				if i == 0 && strings.EqualFold(spec.Relationship, relationship) {
					responseType = target
					break
				}
			}
		}
		nested := map[string]any{
			"attributes": map[string]any{
				"type": responseType,
				"url":  "/services/data/" + version + "/sobjects/" + target + "/" + string(id),
			},
		}
		parent[relationship] = nested
		parent, object = nested, target
	}
	field := parts[len(parts)-1]
	if field == "attributes" {
		relationship := parts[len(parts)-2]
		container[relationship] = restRelationshipWithAttributesAlias{fields: parent, aliasValue: value}
	} else {
		parent[field] = value
	}
	return true
}

// Salesforce writes both attributes members when a relationship projection
// uses that alias. The selected value follows the relationship metadata.
type restRelationshipWithAttributesAlias struct {
	fields     map[string]any
	aliasValue any
}

func (p restRelationshipWithAttributesAlias) MarshalJSON() ([]byte, error) {
	fields, err := json.Marshal(p.fields)
	if err != nil {
		return nil, err
	}
	alias, err := json.Marshal(p.aliasValue)
	if err != nil {
		return nil, err
	}
	fields = append(fields[:len(fields)-1], `,"attributes":`...)
	fields = append(fields, alias...)
	return append(fields, '}'), nil
}

func restPolymorphicRelationship(definition storage.ObjectDefinition, name string) bool {
	for _, relation := range definition.Relations {
		if strings.EqualFold(relation.ParentRelationship, name) && (relation.Polymorphic || len(relation.ParentObjects) > 1) {
			return true
		}
	}
	return false
}

func cloneQueryRecords(records []storage.Record) []storage.Record {
	if records == nil {
		return nil
	}
	cloned := make([]storage.Record, len(records))
	for i, record := range records {
		cloned[i] = cloneQueryRecord(record)
	}
	return cloned
}

func cloneQueryRecord(record storage.Record) storage.Record {
	record.Fields = cloneStorageValues(record.Fields)
	record.ExplicitNulls = cloneBoolMap(record.ExplicitNulls)
	if record.ParentRelationships != nil {
		parents := make(map[string]storage.Record, len(record.ParentRelationships))
		for relationship, parent := range record.ParentRelationships {
			parents[relationship] = cloneQueryRecord(parent)
		}
		record.ParentRelationships = parents
	}
	if record.Children != nil {
		children := make(map[string][]storage.Record, len(record.Children))
		for relationship, records := range record.Children {
			children[relationship] = cloneQueryRecords(records)
		}
		record.Children = children
	}
	return record
}

func cloneStorageValues(values map[string]storage.Value) map[string]storage.Value {
	if values == nil {
		return nil
	}
	cloned := make(map[string]storage.Value, len(values))
	for name, value := range values {
		cloned[name] = cloneStorageValue(value)
	}
	return cloned
}

func cloneStorageValue(value storage.Value) storage.Value {
	if value.List != nil {
		value.List = append([]storage.Value(nil), value.List...)
		for i, item := range value.List {
			value.List[i] = cloneStorageValue(item)
		}
	}
	return value
}

func cloneBoolMap(values map[string]bool) map[string]bool {
	if values == nil {
		return nil
	}
	cloned := make(map[string]bool, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}

// Standard REST cursors from API 56 have a two-day lifetime. Glade's
// batchSize URL option retains its separate, bounded paging contract.
func restQueryLocatorDeadline(version string, usesURLBatchSize bool) time.Time {
	if capturedRESTMajor(version) < 56 || usesURLBatchSize {
		return time.Time{}
	}
	return time.Now().Add(48 * time.Hour)
}

func (s *Server) storeQueryLocator(state queryLocatorState) string {
	s.expireQueryLocators(time.Now())
	if s.queryLocators == nil {
		s.queryLocators = make(map[string]queryLocatorState)
	}
	s.nextQueryID++
	locator := localQueryLocatorID(s.nextQueryID)
	state.records = cloneQueryRecords(state.records)
	s.queryLocators[locator] = state
	if state.expiresAt.IsZero() && state.historical {
		s.queryOrder.historical = s.retainQueryLocatorWithin(s.queryOrder.historical, locator, maxHistoricalQueryLocators)
	} else if state.expiresAt.IsZero() {
		s.queryOrder.active = s.retainQueryLocator(s.queryOrder.active, locator)
	} else {
		heap.Push(&s.queryOrder.expiries, &queryExpiry{locator: locator, deadline: state.expiresAt})
	}
	return locator
}

func (s *Server) expireQueryLocators(now time.Time) {
	for len(s.queryOrder.expiries.entries) > 0 {
		first := s.queryOrder.expiries.entries[0]
		if now.Before(first.deadline) {
			return
		}
		s.deleteQueryLocator(first.locator)
	}
}

// Only the root server owns a timer. Schedule it after the request has
// committed any composite child state and while the server lock is held.
func (s *Server) scheduleQueryLocatorExpiry() {
	var deadline time.Time
	if entries := s.queryOrder.expiries.entries; len(entries) > 0 {
		deadline = entries[0].deadline
	}
	if s.queryExpiryTimer != nil {
		if s.queryTimerDeadline.Equal(deadline) {
			return
		}
		s.queryExpiryTimer.Stop()
		s.queryExpiryTimer = nil
	}
	if deadline.IsZero() {
		return
	}
	server := weak.Make(s)
	var timer *time.Timer
	timer = time.AfterFunc(time.Until(deadline), func() {
		s := server.Value()
		if s == nil {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.queryExpiryTimer == timer {
			s.queryExpiryTimer = nil
			s.expireQueryLocators(time.Now())
			s.scheduleQueryLocatorExpiry()
		}
	})
	s.queryExpiryTimer = timer
	s.queryTimerDeadline = deadline
}

func (s *Server) completeQueryLocator(locator string, state queryLocatorState) {
	state.completed = true
	s.queryLocators[locator] = state
	if i := slices.Index(s.queryOrder.active, locator); i >= 0 {
		s.queryOrder.active = slices.Delete(s.queryOrder.active, i, i+1)
	} else if i := slices.Index(s.queryOrder.historical, locator); i >= 0 {
		s.queryOrder.historical = slices.Delete(s.queryOrder.historical, i, i+1)
	}
	// Keep replayable pages in a separate FIFO so they use no active slots.
	s.queryOrder.completed = s.retainQueryLocator(s.queryOrder.completed, locator)
}

func (s *Server) retainQueryLocator(order []string, locator string) []string {
	return s.retainQueryLocatorWithin(order, locator, maxQueryLocators)
}

func (s *Server) retainQueryLocatorWithin(order []string, locator string, limit int) []string {
	if len(order) >= limit {
		s.removeStoredQueryLocator(order[0])
		order = slices.Delete(order, 0, 1)
	}
	return append(order, locator)
}

const localQueryLocatorPrefix = "gladeql"

func localQueryLocatorID(id int) string {
	return fmt.Sprintf("%s%06d", localQueryLocatorPrefix, id)
}

func (s *Server) wasIssuedQueryLocator(locator string) bool {
	serial, ok := strings.CutPrefix(locator, localQueryLocatorPrefix)
	if !ok {
		return false
	}
	id, err := strconv.Atoi(serial)
	return err == nil && id > 0 && id <= s.nextQueryID && locator == localQueryLocatorID(id)
}

func (s *Server) removeStoredQueryLocator(locator string) {
	if index, ok := s.queryOrder.expiries.positions[locator]; ok {
		heap.Remove(&s.queryOrder.expiries, index)
	}
	delete(s.queryLocators, locator)
}

func (s *Server) deleteQueryLocator(locator string) {
	s.removeStoredQueryLocator(locator)
	if i := slices.Index(s.queryOrder.active, locator); i >= 0 {
		s.queryOrder.active = slices.Delete(s.queryOrder.active, i, i+1)
	} else if i := slices.Index(s.queryOrder.historical, locator); i >= 0 {
		s.queryOrder.historical = slices.Delete(s.queryOrder.historical, i, i+1)
	} else if i := slices.Index(s.queryOrder.completed, locator); i >= 0 {
		s.queryOrder.completed = slices.Delete(s.queryOrder.completed, i, i+1)
	}
}

func queryNextURL(version, nextPath, locator string, offset int) string {
	if nextPath == "" {
		nextPath = "query"
	}
	return fmt.Sprintf("/services/data/%s/%s/%s-%d", version, nextPath, locator, offset)
}

func parseQueryLocatorToken(token string) (string, int, bool) {
	idx := strings.LastIndex(token, "-")
	if idx <= 0 || idx == len(token)-1 {
		return "", 0, false
	}
	offset, err := strconv.Atoi(token[idx+1:])
	if err != nil || offset < 0 {
		return "", 0, false
	}
	return token[:idx], offset, true
}

func decodeRecord(r *http.Request, objectName string, id storage.ID) (storage.Record, error) {
	var raw map[string]json.RawMessage
	if err := decodeRESTJSONDocument(r, r.Body, &raw); err != nil {
		return storage.Record{}, err
	}
	return recordFromRawFields(objectName, id, raw)
}

func recordFromRawFields(objectName string, id storage.ID, raw map[string]json.RawMessage) (storage.Record, error) {
	record := storage.Record{
		ID:            id,
		Object:        objectName,
		Fields:        make(map[string]storage.Value),
		ExplicitNulls: make(map[string]bool),
	}
	for name, rawValue := range raw {
		if name == "Id" || name == "id" || name == "attributes" {
			continue
		}
		value, err := decodeStorageValue(rawValue)
		if err != nil {
			return storage.Record{}, fmt.Errorf("%s: %w", name, err)
		}
		if value.Kind == storage.ValueNull {
			record.ExplicitNulls[name] = true
			continue
		}
		record.Fields[name] = value
	}
	return record, nil
}

func decodeStorageValue(raw json.RawMessage) (storage.Value, error) {
	var value storage.Value
	if err := json.Unmarshal(raw, &value); err == nil && value.Kind != "" {
		return value, nil
	}
	var anyValue any
	if err := json.Unmarshal(raw, &anyValue); err != nil {
		return storage.Value{}, err
	}
	return storageValueFromJSON(anyValue), nil
}

func storageValueFromJSON(value any) storage.Value {
	switch v := value.(type) {
	case nil:
		return storage.NullValue()
	case string:
		return storage.StringValue(v)
	case bool:
		return storage.BooleanValue(v)
	case float64:
		if math.Trunc(v) != v {
			return storage.DecimalValue(strconv.FormatFloat(v, 'f', -1, 64))
		}
		return storage.IntegerValue(int64(v))
	case []any:
		values := make([]storage.Value, 0, len(v))
		for _, item := range v {
			values = append(values, storageValueFromJSON(item))
		}
		return storage.ListValue(values...)
	default:
		return storage.StringValue(fmt.Sprintf("%v", v))
	}
}

func writeDMLResult(w http.ResponseWriter, status int, result dml.Result) {
	if !result.Success {
		writeDMLFailure(w, result)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, map[string]any{"id": result.ID, "success": true, "errors": []string{}})
}

func writeExternalIDUpsertResult(w http.ResponseWriter, result dml.Result) {
	if !result.Success {
		writeDMLFailure(w, result)
		return
	}
	if !result.Created {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": result.ID, "success": true, "errors": []string{}, "created": true})
}

var restUnknownDMLField = regexp.MustCompile(`^dml: unknown field ([^ .]+)\.([^ .]+)$`)

// restDMLFieldError translates unknown-column errors. Single-record REST omits
// their fields property, while collections include an empty array (unknown_field.tsv).
func restDMLFieldError(code, message string, fields, unknownColumnFields []string) (string, string, []string) {
	match := restUnknownDMLField.FindStringSubmatch(message)
	if match == nil {
		return code, message, fields
	}
	return "INVALID_FIELD", fmt.Sprintf("No such column '%s' on sobject of type %s", match[2], match[1]), unknownColumnFields
}

type salesforceRecordError struct {
	ErrorCode string   `json:"errorCode"`
	Message   string   `json:"message"`
	Fields    []string `json:"fields"`
}

func writeDMLFailure(w http.ResponseWriter, result dml.Result) {
	if len(result.Errors) == 0 {
		writeSalesforceError(w, errDMLFailure, result.Error)
		return
	}
	errors := make([]any, 0, len(result.Errors))
	for _, err := range result.Errors {
		code := err.StatusCode
		if code == "" {
			code = salesforceErrorCode(errDMLFailure)
		}
		message := err.Message
		if code == "INVALID_FIELD_FOR_INSERT_UPDATE" && message == "dml: field PermissionSetAssignment.IsActive is not writeable" {
			message = "Unable to create/update fields: IsActive. Please check the security settings of this field and verify that it is read/write for your profile or permission set."
		}
		if message == "" {
			message = result.Error
		}
		if restUnknownDMLField.MatchString(message) {
			// Unknown-column errors keep the captured fields shape of restDMLFieldError.
			code, message, fields := restDMLFieldError(code, message, nil, nil)
			errors = append(errors, salesforceError{ErrorCode: code, Message: message, Fields: fields})
			continue
		}
		code, message, fields := restDMLFieldError(code, message, append([]string{}, err.Fields...), nil)
		errors = append(errors, salesforceRecordError{ErrorCode: code, Message: message, Fields: fields})
	}
	writeJSON(w, http.StatusBadRequest, errors)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	writeJSONContentType(w, status, "application/json", value)
}

func writeJSONContentType(w http.ResponseWriter, status int, contentType string, value any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

const defaultLocalUserID = storage.ID(storage.DefaultUserID)

func (s *Server) currentUserID() storage.ID {
	if user := s.currentUser(nil, ""); user.ID != "" {
		return user.ID
	}
	return defaultLocalUserID
}

func (s *Server) currentUser(r *http.Request, pathUserID storage.ID) storage.Record {
	object := s.Org.Objects["User"]
	if r != nil {
		if record, ok := userRecord(object, selectedUserID(r, pathUserID)); ok {
			return record
		}
	}
	if record, ok := userRecord(object, defaultLocalUserID); ok {
		return record
	}
	ids := make([]string, 0, len(object.Records))
	for id := range object.Records {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	var fallback storage.Record
	for _, id := range ids {
		if record, ok := userRecord(object, storage.ID(id)); ok {
			if strings.EqualFold(userString(record, "UserType", ""), "AutomatedProcess") {
				if fallback.ID == "" {
					fallback = record
				}
				continue
			}
			return record
		}
	}
	if fallback.ID != "" {
		return fallback
	}
	return storage.Record{ID: defaultLocalUserID, Object: "User", Fields: map[string]storage.Value{"Username": storage.StringValue("system@example.invalid")}}
}

func selectedUserID(r *http.Request, pathUserID storage.ID) storage.ID {
	if value, ok := r.Context().Value(issuedUserContextKey{}).(string); ok {
		return storage.ID(value)
	}
	if value := strings.TrimSpace(r.Header.Get("X-GLADE-User-Id")); value != "" {
		return storage.ID(value)
	}
	if value := bearerUserID(r.Header.Get("Authorization")); value != "" {
		return value
	}
	return pathUserID
}

func bearerUserID(header string) storage.ID {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	if userID, ok := issuedTokenUser(parts[1]); ok {
		return storage.ID(userID)
	}
	return storage.ID(parts[1])
}

func userRecord(object storage.ObjectState, id storage.ID) (storage.Record, bool) {
	if id == "" {
		return storage.Record{}, false
	}
	record, ok := object.Records[id]
	if !ok && storage.ValidateID(id) == nil {
		id, record, ok = storage.LookupRecordByID(object.Records, id)
	}
	if !ok {
		return storage.Record{}, false
	}
	if record.ID == "" {
		record.ID = id
	}
	if record.Object == "" {
		record.Object = "User"
	}
	if record.Fields == nil {
		record.Fields = map[string]storage.Value{}
	}
	return record, true
}

func (s *Server) identityPayload(r *http.Request, pathUserID storage.ID) (map[string]any, error) {
	version, err := s.advertisedRESTAPIVersion()
	if err != nil {
		return nil, err
	}
	user := s.currentUser(r, pathUserID)
	username := userString(user, "Username", "system@example.invalid")
	displayName := userDisplayName(user, username)
	userType := strings.ToUpper(userString(user, "UserType", "STANDARD"))
	active := true
	if value, ok := user.Fields["IsActive"]; ok && value.Kind == storage.ValueBoolean {
		active = value.Boolean
	}
	base := "http://" + r.Host
	orgID := nonEmpty(s.Org.OrgID, storage.DefaultOrgID)
	userID := string(user.ID)
	identityURL := base + "/id/" + orgID + "/" + userID
	return map[string]any{
		"id":              identityURL,
		"organization_id": orgID,
		"user_id":         user.ID,
		"username":        username,
		"display_name":    displayName,
		"active":          active,
		"user_type":       userType,
		"urls": map[string]any{
			"enterprise": base + "/services/Soap/c/" + version + "/" + orgID,
			"metadata":   base + "/services/Soap/m/" + version + "/" + orgID,
			"partner":    base + "/services/Soap/u/" + version + "/" + orgID,
			"rest":       base + "/services/data/v" + version + "/",
			"sobjects":   base + "/services/data/v" + version + "/sobjects/",
			"search":     base + "/services/data/v" + version + "/search/",
			"query":      base + "/services/data/v" + version + "/query/",
		},
	}, nil
}

func (s *Server) userInfoPayload(r *http.Request) (map[string]any, error) {
	user := s.currentUser(r, "")
	identity, err := s.identityPayload(r, user.ID)
	if err != nil {
		return nil, err
	}
	username := userString(user, "Username", "system@example.invalid")
	return map[string]any{
		"sub":                identity["user_id"],
		"user_id":            identity["user_id"],
		"organization_id":    identity["organization_id"],
		"preferred_username": identity["username"],
		"name":               identity["display_name"],
		"email":              userString(user, "Email", username),
		"email_verified":     true,
		"profile":            identity["id"],
		"picture":            nil,
		"website":            nil,
		"zoneinfo":           "UTC",
		"locale":             "en_US",
		"updated_at":         nil,
		"urls":               identity["urls"],
	}, nil
}

func (s *Server) localTokenPayload(r *http.Request) (map[string]any, error) {
	user := s.currentUser(r, "")
	identity, err := s.identityPayload(r, user.ID)
	if err != nil {
		return nil, err
	}
	base := "http://" + r.Host
	userID := string(user.ID)
	token, err := issueTokenFor(s, userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"access_token": token,
		"instance_url": base,
		"id":           identity["id"],
		"issued_at":    "0",
		"signature":    "local",
		"token_type":   "Bearer",
		"scope":        "api refresh_token",
	}, nil
}

func userString(user storage.Record, field, fallback string) string {
	value, ok := user.Fields[field]
	if !ok {
		return fallback
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
		if value.String != "" {
			return value.String
		}
	case storage.ValueDecimal:
		if value.Decimal != "" {
			return value.Decimal
		}
	case storage.ValueID:
		if value.ID != "" {
			return string(value.ID)
		}
	}
	return fallback
}

func userDisplayName(user storage.Record, username string) string {
	if name := userString(user, "Name", ""); name != "" {
		return name
	}
	first := userString(user, "FirstName", "")
	last := userString(user, "LastName", "")
	if full := strings.TrimSpace(first + " " + last); full != "" {
		return full
	}
	return username
}
