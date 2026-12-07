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
	if len(r.Header.Values("Content-Type")) == 0 {
		major := capturedRESTMajor(version)
		if major != 57 && major != 58 {
			return "", false
		}
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(values) != 1 || len(values["q"]) != 1 {
		return "", false
	}
	return values.Get("q"), true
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

// Historical Tooling Execute Anonymous captures use GET at APIs 60–62.
func historicalToolingExecuteAnonymousGET(r *http.Request, version string) bool {
	major := capturedRESTMajor(version)
	return r.Method == http.MethodGet && major >= 60 && major <= 62
}

// Tooling Execute Anonymous GET uses the captured API 50.0–68.0 window.
func toolingExecuteAnonymousGETWindow(r *http.Request, version string) bool {
	return r.Method == http.MethodGet && capturedRESTMajor(version) != 0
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
	if capturedRESTMajor(version) == 0 || len(parts) < 4 || parts[0] != "services" || parts[1] != "data" {
		return false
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
	// The workspace member create capture includes API 62.0. The other
	// resources and methods retain the ordinary version window.
	if capturedRESTMajor(version) == 62 && r.Method == http.MethodPost &&
		len(parts) == 5 && parts[3] == "sobjects" && strings.EqualFold(parts[4], "ContentWorkspaceMember") {
		return true
	}
	if len(parts) == 5 && parts[3] == "tooling" && parts[4] == "executeAnonymous" {
		return toolingExecuteAnonymousGETWindow(r, version)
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
	if len(parts) == 6 && parts[3] == "sobjects" && (s.capturedKnowledgeDescribe(r, version, parts[4:]) || s.capturedKnowledgePicklistDescribe(r, version, parts[4:])) {
		return true
	}
	if capturedLeadRESTRequest(r, parts, version) || capturedNeighborQueryRequest(r, parts, version) {
		return true
	}
	if len(parts) != 4 || parts[3] != "query" {
		return false
	}
	queryText, ok := capturedRESTQueryText(r, version)
	if !ok {
		return false
	}
	major := capturedRESTMajor(version)
	// knowledge_version_fields/org.tsv captures only this REST query at 57 and 58.
	if (major == 57 || major == 58) && s.Org != nil && s.Org.HasFeature("KnowledgeEnabled") &&
		strings.EqualFold(strings.Join(strings.Fields(queryText), " "), "SELECT NextReviewDate FROM Knowledge__kav LIMIT 1") {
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
