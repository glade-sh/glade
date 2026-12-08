package server

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// capturedRESTMajor recognizes only canonical versions in the native matrix.
func capturedRESTMajor(version string) int {
	n := canonicalRESTMajor(version)
	if n < 50 || n > 68 {
		return 0
	}
	return n
}

func canonicalRESTMajor(version string) int {
	raw := strings.TrimPrefix(version, "v")
	n, err := strconv.Atoi(strings.TrimSuffix(raw, ".0"))
	if err != nil || raw != strconv.Itoa(n)+".0" || n < 1 {
		return 0
	}
	return n
}

func bodylessGET(r *http.Request) bool {
	// Go supplies a Body for HTTP/2 even when the headers end the stream.
	// An open stream with no declared length has ContentLength -1.
	return r.Method == http.MethodGet && r.ContentLength == 0 &&
		(r.Body == nil || r.Body == http.NoBody || r.ProtoMajor == 2)
}

func capturedRESTEmptyGET(r *http.Request) bool {
	return bodylessGET(r) &&
		(len(r.Header.Values("Content-Type")) == 0 || (len(r.Header.Values("Content-Type")) == 1 && r.Header.Get("Content-Type") == "application/json")) &&
		len(r.Header.Values("Accept")) == 0 && !r.URL.ForceQuery
}

// capturedKnowledgeDescribe is restricted to the Knowledge-enabled shape and
// the three native-observed describe resources.
func (s *Server) capturedKnowledgeDescribe(r *http.Request, version string, parts []string) bool {
	if s.Org == nil || len(parts) != 2 || parts[1] != "describe" || !capturedRESTEmptyGET(r) || r.URL.RawQuery != "" || capturedRESTMajor(version) == 0 {
		return false
	}
	switch parts[0] {
	case "KnowledgeArticle", "KnowledgeArticleVersion", "Knowledge__kav":
	default:
		return false
	}
	if !s.Org.HasFeatureReadOnly("KnowledgeEnabled") {
		return false
	}
	if len(r.Header.Values("Content-Type")) == 0 && capturedRESTMajor(version) != 58 && capturedRESTMajor(version) != 59 {
		return false
	}
	if r.URL.EscapedPath() != "/services/data/v"+strings.TrimPrefix(version, "v")+"/sobjects/"+parts[0]+"/describe" {
		return false
	}
	switch parts[0] {
	case "KnowledgeArticle", "KnowledgeArticleVersion", "Knowledge__kav":
		return true
	}
	return false
}

// capturedKnowledgePicklistDescribe serves the describes of the three objects
// whose Knowledge picklist entries the native REST sweep captured at every API
// 50.0 through 68.0 in the enabled, control and currency shapes
// (internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv: Name.Type,
// RecentlyViewed.Type and FieldPermissions.SobjectType, all status OK). The
// plain describe GET gate also admits uncaptured feature combinations unless
// both KnowledgeEnabled and MultiCurrency are set.
func (s *Server) capturedKnowledgePicklistDescribe(r *http.Request, version string, parts []string) bool {
	if s.Org == nil || capturedRESTMajor(version) == 0 || !capturedRESTEmptyGET(r) || r.URL.RawQuery != "" || len(parts) != 2 || parts[1] != "describe" {
		return false
	}
	switch parts[0] {
	case "Name", "RecentlyViewed", "FieldPermissions":
	default:
		return false
	}
	if s.Org.HasFeatureReadOnly("KnowledgeEnabled") && s.Org.HasFeatureReadOnly("MultiCurrency") {
		return false
	}
	return r.URL.EscapedPath() == "/services/data/v"+strings.TrimPrefix(version, "v")+"/sobjects/"+parts[0]+"/describe"
}

// capturedKnowledgeArticleVersionAbsent reports the native 404 for the
// KnowledgeArticleVersion describe in a declared Developer shape with
// Knowledge off: the control and currency shapes returned HTTP 404 at every
// API 50.0 through 68.0
// (internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv, the
// KnowledgeArticleVersion.ArticleType rows). Enterprise P11 has no Knowledge
// setting and returns 200 (standard_describe_profiles/P11 status.json), and an
// unspecified or undeclared shape cannot establish the absence.
func (s *Server) capturedKnowledgeArticleVersionAbsent(r *http.Request, version string, parts []string) bool {
	if s.Org == nil || len(parts) != 2 || parts[0] != "KnowledgeArticleVersion" || parts[1] != "describe" || capturedRESTMajor(version) == 0 || !bodylessGET(r) || r.URL.RawQuery != "" || !s.Org.CapturedDeveloperShapeWithoutKnowledge() {
		return false
	}
	return r.URL.EscapedPath() == "/services/data/v"+strings.TrimPrefix(version, "v")+"/sobjects/KnowledgeArticleVersion/describe"
}

func capturedRESTQueryParameters(r *http.Request, version string) bool {
	_, ok := capturedRESTQueryText(r, version)
	return ok
}

func capturedRESTQueryText(r *http.Request, version string) (string, bool) {
	if !capturedRESTEmptyGET(r) || r.URL.EscapedPath() != "/services/data/v"+strings.TrimPrefix(version, "v")+"/query" {
		return "", false
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(values) != 1 || len(values["q"]) != 1 {
		return "", false
	}
	query := values.Get("q")
	major := capturedRESTMajor(version)
	if len(r.Header.Values("Content-Type")) == 0 && major != 57 && major != 58 && !capturedKnowledgeFieldQuery(query, major) {
		return "", false
	}
	return query, true
}

// The Knowledge-enabled REST query rows in knowledge_version_fields/org.tsv
// require historical admission at APIs 50–58.
func capturedKnowledgeFieldQuery(query string, major int) bool {
	return major >= 50 && major <= 58 &&
		strings.EqualFold(strings.Join(strings.Fields(query), " "), "SELECT NextReviewDate FROM Knowledge__kav LIMIT 1")
}

const capturedFourDeepAccountAssetShape = "account/contacts/assets/workorders/workorderlineitems:name/lastname/assetlevel/description/lineitemnumber"

// Match the captured field and relationship combinations at the versions
// observed for each query. Additional FROM paths use a separate observation.
func capturedFourDeepRESTQuery(q soql.Query, version string, jsonContentType bool) bool {
	major := capturedRESTMajor(version)
	shape := capturedFourDeepRESTShape(q)
	if q.HasFromRelationships() {
		// gate-rest-extra-from at 57, 58, 64 and 68 uses one aliased
		// Account.Owner path alongside the original named projection.
		return shape == capturedFourDeepAccountAssetShape && jsonContentType &&
			strings.EqualFold(q.SingleAliasedRootFromRelationship(), "Owner") &&
			(major == 57 || major == 58 || major == 64 || major == 68)
	}
	switch shape {
	case capturedFourDeepAccountAssetShape:
		return major >= 50 && major <= 68
	case "account/contacts/assets/workorders/workorderlineitems:id/id/id/id/id",
		"account/contacts/cases/workorders/workorderlineitems:name/lastname/subject/description/lineitemnumber",
		"account/contacts/cases/emailmessages/emailmessagerelations:name/lastname/subject/subject/relationtype":
		return major == 57 || major == 58 || major == 68
	case "account/contacts/assets/workorders/workorderlineitems:id/lastname/assetlevel/description/lineitemnumber":
		return major == 57 || major == 58 || major == 64 || major == 68
	}
	return false
}

func capturedFourDeepRESTShape(q soql.Query) string {
	var fields, objects []string
	if !q.HasLimit || q.Limit != 1 {
		return ""
	}
	for level := 0; level <= 4; level++ {
		if len(q.Fields) != 1 || !capturedSimpleRESTField(q.Fields[0]) || q.Where != nil || q.Having != nil || len(q.Order) != 0 || q.OrderBy != "" || q.HasOffset || q.OffsetBind != "" || q.LimitBind != "" || q.Count || q.ForUpdate || q.ForView || q.ForReference || q.AllRows || q.UsingScope != "" || q.SecurityMode != "" || q.OptionsBind != "" || q.DataCategoryGroup != "" || len(q.Aggregates) != 0 || len(q.HavingAggregates) != 0 || len(q.GroupBy) != 0 || q.GroupMode != "" || len(q.Typeofs) != 0 {
			return ""
		}
		fields = append(fields, strings.ToLower(q.Fields[0]))
		objects = append(objects, strings.ToLower(q.Object))
		if level > 0 && q.HasLimit {
			return ""
		}
		if level == 4 {
			if len(q.ChildQueries) != 0 {
				return ""
			}
			return strings.Join(objects, "/") + ":" + strings.Join(fields, "/")
		}
		if len(q.ChildQueries) != 1 || q.ChildQueries[0].After != 1 {
			return ""
		}
		q = q.ChildQueries[0].Query
	}
	return ""
}

func capturedSimpleRESTField(field string) bool {
	if field == "" {
		return false
	}
	for i, ch := range field {
		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' || (i > 0 && ch >= '0' && ch <= '9') {
			continue
		}
		return false
	}
	return true
}

// Preserve the selected fields at every level; an empty child query is null in
// the captured REST responses and a populated one is a nested result envelope.
func capturedRESTQueryProjection(records []map[string]any, q soql.Query) {
	for _, record := range records {
		if !strings.EqualFold(q.Fields[0], "Id") {
			delete(record, "Id")
		}
		for _, child := range q.ChildQueries {
			nested, ok := record[child.Relationship].(map[string]any)
			if !ok {
				continue
			}
			if nested["totalSize"] == 0 {
				record[child.Relationship] = nil
				continue
			}
			if rows, ok := nested["records"].([]map[string]any); ok {
				capturedRESTQueryProjection(rows, child.Query)
			}
		}
	}
}

// Historical Tooling Execute Anonymous captures use GET at APIs 50–62.
func historicalToolingExecuteAnonymousGET(r *http.Request, version string) bool {
	major := capturedRESTMajor(version)
	return r.Method == http.MethodGet && major >= 50 && major <= 62
}

// The native Apex SOAP and Tooling GET captures span APIs 38 through 68.
func nativeExecuteAnonymousVersion(version string) bool {
	major := canonicalRESTMajor(version)
	return major >= 38 && major <= 68
}

func toolingExecuteAnonymousGETWindow(r *http.Request, version string) bool {
	return r.Method == http.MethodGet && nativeExecuteAnonymousVersion(version)
}

// The historical query matrix extends the 62.0–64.0 fixtures down to 50.0.
func historicalRESTQueryVersion(version string) bool {
	major := capturedRESTMajor(version)
	return major >= 50 && major <= 61
}

func capturedRESTDataVersion(version string) bool {
	major := capturedRESTMajor(version)
	return major >= 62 && major <= 64
}

// isRESTSourceQueryRoute handles data query and queryAll admission when the
// requested version is outside the ordinary REST window.
func isRESTSourceQueryRoute(r *http.Request, parts []string) bool {
	if !capturedRESTDataVersion(parts[2]) {
		return false
	}
	canonical := r.URL.EscapedPath() == "/"+strings.Join(parts, "/")
	switch len(parts) {
	case 4:
		if !capturedRESTEmptyGET(r) {
			return false
		}
		options := r.URL.Query()
		if isRESTQueryBatchOpener(r, options) {
			return true
		}
		if !canonical {
			return false
		}
		query, err := soql.Parse(options.Get("q"))
		return err == nil && len(query.ChildQueries) == 0
	case 5:
		// The older paging route also accepts noncanonical paths for
		// these requests when there is no query string.
		barePath := r.URL.RawQuery == "" && !r.URL.ForceQuery
		if parts[3] == "queryAll" {
			return supportsRESTQueryAllLocator(parts[2], r.Method) && (canonical || barePath)
		}
		return r.Method == http.MethodGet && (canonical || barePath && capturedRESTEmptyGET(r))
	default:
		return false
	}
}

// The batch opener also admits SOQL and batch option errors.
func isRESTQueryBatchOpener(r *http.Request, options url.Values) bool {
	_, batchHeader := restQueryBatchOption(r)
	return options.Get("q") != "" && (batchHeader || len(options["batchSize"]) > 1)
}

func capturedRESTDataProjection(query soql.Query, version string) bool {
	if len(query.ChildQueries) != 0 {
		return false
	}
	if capturedRESTMajor(version) != 0 && capturedRESTReadProjection(query) {
		return true
	}
	if capturedRESTMajor(version) != 0 && strings.EqualFold(query.Object, "User") {
		return true
	}
	if historicalRESTQueryVersion(version) {
		return historicalAggregateQuery(query)
	}
	if capturedRESTDataVersion(version) {
		// rest-query-projection/org.tsv records TYPEOF, custom-object, grouped
		// and relationship shapes in the same older REST window.
		return strings.EqualFold(query.Object, "User") || len(query.Typeofs) != 0 || len(query.GroupBy) > 0 && len(query.Aggregates) > 0 ||
			strings.HasSuffix(strings.ToLower(query.Object), "__c") ||
			strings.EqualFold(query.Object, "Account") || strings.EqualFold(query.Object, "Contact")
	}
	if len(query.Typeofs) != 0 {
		return false
	}
	major := capturedRESTMajor(version)
	if major < 65 {
		return false
	}
	metadata := strings.HasSuffix(strings.ToLower(query.Object), "__mdt")
	user := strings.EqualFold(query.Object, "User")
	if user && major <= 68 {
		// The platform users in rest-query-projection/org.tsv omit an unselected Id.
		return true
	}
	for _, field := range query.Fields {
		parent, _, related := strings.Cut(field, ".")
		if related && (major >= 65 && major <= 68 || major == 65 && (metadata || user && strings.EqualFold(parent, "Profile"))) {
			return true
		}
	}
	return false
}

// rest_api_version_routes/org.tsv covers direct reads, soft-deleted records,
// Contact relationships, semi-joins, platform users and custom metadata parents.
func capturedRESTReadProjection(q soql.Query) bool {
	if q.HasFromRelationships() || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 || len(q.GroupBy) != 0 || len(q.Aggregates) != 0 {
		return false
	}
	switch strings.ToLower(q.Object) {
	case "account":
		return q.Where != nil && (capturedAccountPageQuery(q) || capturedAccountContactSemiJoin(q.Where) ||
			len(q.Fields) == 1 && strings.EqualFold(q.Fields[0], "Id") && strings.EqualFold(q.Where.Field, "Name") ||
			len(q.Fields) >= 2 && strings.EqualFold(q.Fields[1], "IsDeleted"))
	case "contact":
		return capturedContactAccountQuery(q, "")
	case "user":
		return automatedProcessUserFilter(q.Where) && len(q.Fields) == 2 && strings.EqualFold(q.Fields[0], "ProfileId") && strings.EqualFold(q.Fields[1], "Profile.Name")
	}
	if strings.HasSuffix(strings.ToLower(q.Object), "__mdt") {
		for _, field := range q.Fields {
			if strings.HasSuffix(strings.ToLower(field), ".qualifiedapiname") {
				return true
			}
		}
	}
	return false
}

// The native version sweep covers these read and query requests in addition
// to the endpoints in the discovery window.
func (s *Server) capturedRESTReadRequest(r *http.Request, parts []string, version string) bool {
	if r.URL.EscapedPath() != "/"+strings.Join(parts, "/") {
		return false
	}
	emptyGET := r.Method == http.MethodGet && r.ContentLength == 0
	if len(parts) == 6 && parts[3] == "sobjects" && emptyGET {
		object := strings.ToLower(parts[4])
		if object == "lead" && parts[5] == "describe" {
			return true
		}
		if (object == "account" || object == "task" || object == "lead" || object == "contact" && r.URL.RawQuery == "" && !r.URL.ForceQuery) && storage.ValidateID(storage.ID(parts[5])) == nil {
			return true
		}
		if s.Org != nil && strings.HasPrefix(version, "v") && r.URL.RawQuery == "" && !r.URL.ForceQuery {
			state := s.Org.Objects[parts[4]]
			if record, ok := state.Records[storage.ID(parts[5])]; ok && !record.System.IsDeleted && storage.IsCustomMetadataDefinition(state.Definition) {
				for _, field := range state.Definition.Fields {
					if containsStringFold(field.ReferenceTo, "EntityDefinition") {
						return true
					}
				}
			}
		}
	}
	if parts[3] == "query" || parts[3] == "queryAll" {
		if len(parts) == 5 && r.URL.RawQuery == "" {
			if parts[3] == "query" && emptyGET && !r.URL.ForceQuery {
				id, _, ok := parseQueryLocatorToken(parts[4])
				return ok && s.queryLocators[id].supportsRESTReadContinuation(version)
			}
			return parts[3] == "queryAll" && supportsRESTQueryAllLocator(version, r.Method)
		}
		if len(parts) == 4 && emptyGET {
			values, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil || len(values) != 1 || len(values["q"]) != 1 {
				return false
			}
			q, err := soql.Parse(values.Get("q"))
			if err == nil && (capturedRESTReadProjection(q) ||
				!q.HasFromRelationships() && len(q.ChildQueries) == 0 && len(q.Fields) == 1 && strings.HasSuffix(strings.ToLower(q.Object), "__c") && (strings.EqualFold(q.Fields[0], "Name") || strings.EqualFold(q.Fields[0], "Id"))) {
				return true
			}
		}
	}
	return false
}

// The API 62 field inventory capture covers Tooling FieldDefinition queries.
// A continuation carries the original query in its locator state.
func (s *Server) capturedToolingInventoryRequest(r *http.Request, parts []string, version string) bool {
	if version != "v62.0" || r.Method != http.MethodGet || len(parts) < 5 || len(parts) > 6 ||
		parts[3] != "tooling" || parts[4] != "query" || !s.hasFinanceInventory(version) {
		return false
	}
	var query *soql.Query
	if len(parts) == 5 {
		q, err := soql.Parse(r.URL.Query().Get("q"))
		if err != nil {
			return false
		}
		query = &q
	} else {
		id, _, ok := parseQueryLocatorToken(parts[5])
		state := s.queryLocators[id]
		if !ok || state.version != version || state.nextPath != "tooling/query" {
			return false
		}
		query = state.query
	}
	return query != nil && strings.EqualFold(query.Object, "FieldDefinition")
}

// Only native-observed REST shapes bypass the older local version window;
// all other routes, including SOAP and Bulk, keep their prior admission.
func (s *Server) capturedRESTWindowRequest(r *http.Request, parts []string, version string) bool {
	if len(parts) < 4 || parts[0] != "services" || parts[1] != "data" {
		return false
	}
	if s.capturedRESTReadRequest(r, parts, version) {
		return true
	}
	if len(parts) == 5 && parts[3] == "tooling" && parts[4] == "executeAnonymous" {
		return toolingExecuteAnonymousGETWindow(r, version)
	}
	if capturedRESTMajor(version) == 0 {
		return false
	}
	// The Account record PATCH capture includes requests without If-Unmodified-Since.
	if r.Method == http.MethodPatch && len(parts) == 6 && parts[3] == "sobjects" &&
		strings.EqualFold(parts[4], "Account") && storage.ValidateID(storage.ID(parts[5])) == nil {
		return true
	}
	if len(parts) >= 5 && parts[3] == "jobs" && parts[4] == "ingest" && s.capturedBulkWriteRoute(r, version, parts[5:]) {
		return true
	}
	// Field Service update and abort controls read the stored row at the job's API version.
	if len(parts) == 6 && r.Method == http.MethodGet && parts[3] == "sobjects" && fieldServiceIngestObject(parts[4]) != "" && storage.ValidateID(storage.ID(parts[5])) == nil {
		return true
	}
	if s.capturedToolingInventoryRequest(r, parts, version) {
		return true
	}
	if parts[3] == "metadata" && len(parts) >= 5 && parts[4] == "deployRequest" &&
		(len(parts) == 5 && r.Method == http.MethodPost || len(parts) == 6 && r.Method == http.MethodGet) {
		return true
	}
	if len(parts) == 6 && parts[3] == "tooling" && parts[4] == "sobjects" && (parts[5] == "MetadataContainer" || parts[5] == "ApexClass") && r.Method == http.MethodPost {
		return true
	}
	// The historical User metadata rows come from a configured plain Developer org.
	if r.Method == http.MethodGet && (len(parts) == 5 || len(parts) == 6) &&
		parts[3] == "sobjects" && parts[4] == "User" && s.capturedHistoricalUserRoutes() {
		return true
	}
	if s.restSchemaQueryRequest(r, parts) {
		return true
	}
	// The workspace member create capture includes API 62.0. The other
	// resources and methods retain the ordinary version window.
	if capturedRESTMajor(version) == 62 && r.Method == http.MethodPost &&
		len(parts) == 5 && parts[3] == "sobjects" && strings.EqualFold(parts[4], "ContentWorkspaceMember") {
		return true
	}
	// Admit batch openers before the deep-query check, which clones the org.
	if len(parts) == 4 && (parts[3] == "query" || parts[3] == "queryAll") &&
		capturedRESTDataVersion(version) && capturedRESTEmptyGET(r) && isRESTQueryBatchOpener(r, r.URL.Query()) {
		return true
	}
	// The captured generic Composite write route predates the local REST
	// discovery window. Each child still passes its own version check.
	compositeMajor := capturedRESTMajor(version)
	if compositeMajor >= 62 && compositeMajor <= 64 && r.Method == http.MethodPost {
		if len(parts) == 4 && parts[3] == "composite" {
			return true
		}
		if len(parts) == 5 && parts[3] == "sobjects" && capturedStandardRESTInsert(parts[4]) {
			return true
		}
	}
	if s.capturedFieldServiceRESTRequest(r, parts, version) {
		return true
	}
	if compositeMajor >= 62 && compositeMajor <= 64 && r.Method == http.MethodGet &&
		len(parts) == 6 && parts[3] == "sobjects" && strings.EqualFold(parts[4], "worktype") &&
		parts[5] != "describe" {
		return true
	}
	if len(parts) == 6 && parts[3] == "sobjects" && parts[5] == "describe" {
		if s.capturedKnowledgeDescribe(r, version, parts[4:]) || s.capturedKnowledgePicklistDescribe(r, version, parts[4:]) || s.capturedKnowledgeArticleVersionAbsent(r, version, parts[4:]) {
			return true
		}
		if parts[4] == "Account" && s.Org.CapturedDeveloperShapeWithoutKnowledge() && bodylessGET(r) && r.URL.RawQuery == "" {
			return true
		}
	}
	if s.capturedHistoricalQueryRequest(r, parts, version) || capturedLeadRESTRequest(r, parts, version) || capturedNeighborQueryRequest(r, parts, version) {
		return true
	}
	if len(parts) == 5 && parts[3] == "query" && s.issuedEntitySharingQueryPage(r, version, parts[4]) {
		return true
	}
	if len(parts) != 4 || parts[3] != "query" {
		return false
	}
	if capturedEntitySharingQueryRequest(r, version) {
		return true
	}
	queryText, ok := capturedRESTQueryText(r, version)
	if !ok {
		return false
	}
	if capturedKnowledgeFieldQuery(queryText, capturedRESTMajor(version)) && s.Org.HasFeatureReadOnly("KnowledgeEnabled") {
		return true
	}
	q, err := soql.Parse(queryText)
	if err != nil || !capturedFourDeepRESTQuery(q, version, r.Header.Get("Content-Type") == "application/json") || s.Org == nil {
		return false
	}
	// Resolution can lazily install standard objects. Validate on an isolated
	// snapshot so a rejected unsupported-version request cannot mutate the org.
	org := s.Org.Clone()
	name, ok := storage.ResolveVisibleObjectName(org, q.Object)
	if !ok {
		return false
	}
	return soql.ValidateReferences(org, org.Objects[name].Definition, q) == nil
}

// A continuation of a historical EntityDefinition query has no SOQL in the
// URL. Admit the same-version link using the locator's original query.
func (s *Server) issuedEntitySharingQueryPage(r *http.Request, version, token string) bool {
	if r.Method != http.MethodGet || r.URL.RawQuery != "" || r.URL.ForceQuery {
		return false
	}
	locator, offset, ok := parseQueryLocatorToken(token)
	if !ok {
		return false
	}
	state := s.queryLocators[locator]
	return state.version == version && state.nextPath == "query" && state.query != nil &&
		strings.EqualFold(state.query.Object, "EntityDefinition") && offset < len(state.records) &&
		r.URL.EscapedPath() == queryNextURL(state.version, state.nextPath, locator, offset)
}

// EntityDefinition exposes sharing metadata through direct REST queries by
// qualified name throughout the captured API window, including JSON GETs.
func capturedEntitySharingQueryRequest(r *http.Request, version string) bool {
	if !bodylessGET(r) || r.URL.EscapedPath() != "/services/data/v"+strings.TrimPrefix(version, "v")+"/query" {
		return false
	}
	options, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(options) != 1 || len(options["q"]) != 1 {
		return false
	}
	query, err := soql.Parse(options.Get("q"))
	if err != nil || !strings.EqualFold(query.Object, "EntityDefinition") || len(query.Fields) == 0 ||
		len(query.Aggregates) != 0 || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || query.HasFromRelationships() {
		return false
	}
	// The unfiltered custom-column control reaches query validation, which
	// reports INVALID_FIELD even on historical REST endpoints.
	if query.Where == nil && len(query.Fields) == 1 && strings.HasSuffix(strings.ToLower(query.Fields[0]), "__c") {
		return true
	}
	where := query.Where
	if where == nil || !strings.EqualFold(where.Field, "QualifiedApiName") || where.Not || where.Subquery != nil ||
		(where.Op != "=" && where.Op != "IN") {
		return false
	}
	sharing := false
	for _, field := range query.Fields {
		switch strings.ToLower(field) {
		case "internalsharingmodel", "externalsharingmodel":
			sharing = true
		case "qualifiedapiname":
		default:
			return false
		}
	}
	return sharing
}

// capturedStandardRESTInsert identifies standard objects with recorded REST
// insert behavior when their definitions are not yet present in the local org.
func capturedStandardRESTInsert(object string) bool {
	switch strings.ToLower(object) {
	case "serviceappointment", "scorecard", "worktype":
		return true
	default:
		return false
	}
}

// The API 50–61 captures cover aggregate queries, query errors and modeled Tooling cursors.
func (s *Server) capturedHistoricalQueryRequest(r *http.Request, parts []string, version string) bool {
	if !historicalRESTQueryVersion(version) || !capturedRESTEmptyGET(r) || r.URL.EscapedPath() != "/"+strings.Join(parts, "/") {
		return false
	}
	switch {
	case len(parts) == 7 && parts[3] == "tooling" && parts[4] == "sobjects" && parts[5] == "ApexClass":
		// Record links retain the issuer's API version on every page.
		return r.URL.RawQuery == "" && storage.ValidateID(storage.ID(parts[6])) == nil
	case len(parts) == 6 && parts[3] == "tooling" && parts[4] == "query":
		return r.URL.RawQuery == ""
	case len(parts) == 5 && parts[3] == "tooling" && parts[4] == "query":
		q, err := soql.Parse(r.URL.Query().Get("q"))
		_, batch := restQueryBatchOption(r)
		return err == nil && batch && q.Object == "ApexClass" && s.isModeledToolingObject(version, q.Object) &&
			len(q.ChildQueries) == 0 && len(q.Aggregates) == 0 && len(q.GroupBy) == 0 && q.Having == nil
	case len(parts) == 5 && parts[3] == "query" && r.URL.RawQuery == "":
		id, _, parsed := parseQueryLocatorToken(parts[4])
		state, exists := s.queryLocators[id]
		return !parsed || !exists || state.modeledTooling
	case len(parts) == 4 && (parts[3] == "query" || parts[3] == "queryAll"):
		values, err := url.ParseQuery(r.URL.RawQuery)
		onlyQuery := len(values) == 1
		withBatch := len(values) == 2 && len(values["batchSize"]) == 1
		if err != nil || len(values["q"]) != 1 || !(onlyQuery || withBatch) {
			return false
		}
		q, err := soql.Parse(values.Get("q"))
		return err == nil && (historicalAggregateQuery(q) || historicalAccountBatchError(r, q))
	}
	return false
}

// The historical Account page probes also capture invalid query-option headers.
func historicalAccountBatchError(r *http.Request, q soql.Query) bool {
	_, kind, _ := restQueryContinuationBatchSize(r, 0)
	return kind != "" && capturedAccountPageQuery(q)
}

func historicalAggregateQuery(q soql.Query) bool {
	return len(q.ChildQueries) == 0 && !q.HasFromRelationships() && (q.Count || len(q.Aggregates) != 0) &&
		(strings.EqualFold(q.Object, "Account") || strings.EqualFold(q.Object, "Site"))
}

// The older REST window admits the grouped, custom-object, TYPEOF, system User,
// Lead, Contact relationship, and Account query shapes captured at APIs 62.0–64.0.
func capturedNeighborQueryRequest(r *http.Request, parts []string, version string) bool {
	major := capturedRESTMajor(version)
	if major < 62 || major > 64 || len(parts) != 4 || (parts[3] != "query" && parts[3] != "queryAll") || !capturedRESTEmptyGET(r) {
		return false
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(values) != 1 || len(values["q"]) != 1 {
		return false
	}
	queryText := values.Get("q")
	query, err := soql.Parse(queryText)
	if err != nil {
		return false
	}
	if capturedUserRESTQuery(query) || capturedContactAccountQuery(query, queryText) {
		return true
	}
	if strings.EqualFold(query.Object, "Account") && capturedAccountContactSemiJoin(query.Where) {
		return true
	}
	if parts[3] != "query" {
		return false
	}
	return capturedAccountPageQuery(query) || capturedLeadRESTQuery(query) || len(query.GroupBy) > 0 && len(query.Aggregates) > 0 ||
		len(query.Typeofs) > 0 || strings.HasSuffix(strings.ToLower(query.Object), "__c")
}

func capturedContactAccountQuery(q soql.Query, queryText string) bool {
	if !strings.EqualFold(q.Object, "Contact") {
		return false
	}
	if strings.EqualFold(strings.Join(strings.Fields(queryText), " "), "SELECT toLabel(Account.Industry) Id FROM Contact") {
		return true
	}
	for _, field := range q.Fields {
		path := strings.TrimPrefix(strings.ToLower(field), "contact.")
		if path == "account.id" || path == "account.name" {
			return true
		}
	}
	return false
}

func capturedAccountContactSemiJoin(where *soql.Condition) bool {
	if where == nil || where.Subquery == nil || where.Not || !strings.EqualFold(where.Field, "Id") || !strings.EqualFold(where.Op, "IN") {
		return false
	}
	inner := where.Subquery
	return strings.EqualFold(inner.Object, "Contact") && len(inner.Fields) == 1 && strings.EqualFold(inner.Fields[0], "AccountId")
}

func capturedAccountPageQuery(q soql.Query) bool {
	if !strings.EqualFold(q.Object, "Account") || len(q.Order) != 1 ||
		len(q.Fields) == 0 || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 || len(q.Aggregates) != 0 {
		return false
	}
	if field := q.Order[0].Field; !strings.EqualFold(field, "Id") && !strings.EqualFold(field, "Name") {
		return false
	}
	for _, field := range q.Fields {
		if !strings.EqualFold(field, "Id") && !strings.EqualFold(field, "Name") {
			return false
		}
	}
	return true
}
