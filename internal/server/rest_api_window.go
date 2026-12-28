package server

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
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
	if s.Org == nil || len(parts) != 2 || parts[0] != "KnowledgeArticleVersion" || parts[1] != "describe" || capturedRESTMajor(version) == 0 || !bodylessGET(r) || r.URL.RawQuery != "" {
		return false
	}
	if !s.Org.CapturedDeveloperShapeWithoutKnowledge() {
		// The licensed Developer capture also returns 404 with the Knowledge
		// setting off. Test the underlying edition without changing the org.
		if !s.Org.HasFeatureReadOnly("Knowledge") || s.Org.HasFeatureReadOnly("KnowledgeEnabled") {
			return false
		}
		features := slices.DeleteFunc(slices.Clone(s.Org.ResolvedFeaturesReadOnly()), func(feature string) bool {
			return strings.EqualFold(feature, "Knowledge")
		})
		if profile, _ := storage.StandardDescribeCaptureProfile(features); profile != "P0" {
			return false
		}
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

func toolingAnonymousQueryPOST(r *http.Request, version string) bool {
	major := capturedRESTMajor(version)
	return major >= 62 && major <= 68 && r.Method == http.MethodPost && r.ContentLength == 0 && r.URL.Query().Has("anonymousBody")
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

// olderRESTQueryRead admits SOQL reads at every API version Salesforce serves
// below the source range, and their next pages at the issuing version.
// NATIVE g2p_rest_query org.tsv rest 50.0-61.0
func (s *Server) olderRESTQueryRead(r *http.Request, parts []string, version string) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead || !historicalRESTQueryVersion(version) || parts[1] != "data" {
		return false
	}
	if len(parts) == 4 {
		if parts[3] != "query" && parts[3] != "queryAll" {
			return false
		}
		// Those rows have no FROM relationship path. The captured paths are
		// admitted on their own; any other keeps the v0.5.4 refusal.
		query, err := soql.Parse(r.URL.Query().Get("q"))
		return err != nil || !query.HasFromRelationships()
	}
	if len(parts) != 5 || parts[3] != "query" {
		return false
	}
	locator, offset, parsed := parseQueryLocatorToken(parts[4])
	state := s.queryLocators[locator]
	return parsed && offset < len(state.records) && state.version == "v"+strings.TrimPrefix(version, "v")
}

func capturedRESTDataProjection(query soql.Query, version string) bool {
	// Parent fields are nested objects at every version, and do not add an Id.
	if capturedRESTMajor(version) != 0 && selectsParent(query) {
		return true
	}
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
	major := capturedRESTMajor(version)
	if major < 65 {
		return false
	}
	if major >= 66 && major <= 68 && strings.EqualFold(query.Object, "Account") {
		if capturedAccountContactSemiJoin(query.Where) {
			return true
		}
		for _, field := range query.Fields {
			if query.AllRows && strings.EqualFold(field, "IsDeleted") {
				return true
			}
		}
	}
	// The platform users in rest-query-projection/org.tsv omit an unselected Id.
	return strings.EqualFold(query.Object, "User") && major <= 68
}

// selectsParent reports a parent path or TYPEOF in the query or a subquery.
func selectsParent(query soql.Query) bool {
	if len(query.Typeofs) != 0 || slices.ContainsFunc(query.Fields, func(field string) bool { return strings.Contains(field, ".") }) {
		return true
	}
	return slices.ContainsFunc(query.ChildQueries, func(child soql.ChildQuery) bool { return selectsParent(child.Query) })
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
				state := s.queryLocators[id]
				// Ordinary result sets can be followed across API versions.
				// Virtual schema pages use the field inventory of their issuer.
				return ok && capturedRESTMajor(version) != 0 && len(state.records) > 0 &&
					(state.version == version || state.query == nil || !isToolingLocalSchemaQueryObject(state.query.Object))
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

// The finance inventory captures cover Tooling FieldDefinition queries.
// A continuation carries the original query in its locator state.
func (s *Server) capturedToolingInventoryRequest(r *http.Request, parts []string, version string) bool {
	if r.Method != http.MethodGet || len(parts) < 5 || len(parts) > 6 ||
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
	if query == nil || !strings.EqualFold(query.Object, "FieldDefinition") {
		return false
	}
	if version == "v62.0" {
		return true
	}
	where := query.Where
	return where != nil && !where.Not && where.Op == "=" &&
		strings.EqualFold(where.Field, "EntityDefinition.QualifiedApiName") &&
		where.Value.Kind == storage.ValueString && s.financeInventoryObject(where.Value.String)
}

// Older data API versions accept Account prefix queries and their issued
// cursors, including filtered Contacts subqueries.
func (s *Server) historicalPrefixRequest(r *http.Request, parts []string, version string) bool {
	if !capturedRESTEmptyGET(r) || len(parts) < 4 || (parts[3] != "query" && parts[3] != "queryAll") ||
		r.URL.EscapedPath() != "/"+strings.Join(parts, "/") {
		return false
	}
	if len(parts) == 5 && parts[3] == "query" && r.URL.RawQuery == "" {
		key, _, ok := parseQueryLocatorToken(parts[4])
		state, exists := s.queryLocators[key]
		// Only Account page cursors and their Contacts spill cursors were captured.
		// Other issued cursors, such as consumed EntityDefinition pages, keep the
		// ordinary historical window and its unsupported-version response.
		return ok && exists && state.version == version && state.nextPath == "query" &&
			(state.query == nil || strings.EqualFold(state.query.Object, "Account") || strings.EqualFold(state.query.Object, "Contact"))
	}
	if len(parts) != 4 {
		return false
	}
	params, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(params) != 1 || len(params["q"]) != 1 {
		return false
	}
	q, err := soql.Parse(params.Get("q"))
	if err != nil || !strings.EqualFold(q.Object, "Account") || q.Where == nil {
		return false
	}
	if len(q.ChildQueries) == 0 {
		return strings.EqualFold(q.Where.Field, "Name") && strings.EqualFold(q.Where.Op, "LIKE")
	}
	if len(q.ChildQueries) != 1 {
		return false
	}
	child := q.ChildQueries[0]
	return strings.EqualFold(child.Relationship, "Contacts") && child.Query.Where != nil &&
		strings.EqualFold(child.Query.Where.Field, "LastName") && strings.EqualFold(child.Query.Where.Op, "LIKE")
}

// Both native queries compare an ID literal. The profile lookup also tests its
// relationship flag. A read by assignment ID was captured only through REST.
var assignmentReadQuery = regexp.MustCompile(`(?i)^select (id|isactive) from permissionsetassignment where (id|assigneeid)\s*=\s*'([a-z0-9]+)'( and permissionset\.isownedbyprofile\s*=\s*true)?$`)

// Direct assignment probes cover the data and Tooling reads across the
// IsActive boundary. In older REST windows admit only the observed writes.
func capturedPermissionAssignmentRequest(r *http.Request, route []string) bool {
	tooling := len(route) > 0 && route[0] == "tooling"
	if tooling {
		route = route[1:]
	}
	if len(route) == 1 && route[0] == "query" && bodylessGET(r) {
		params, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(params) != 1 || len(params["q"]) != 1 {
			return false
		}
		match := assignmentReadQuery.FindStringSubmatch(strings.Join(strings.Fields(params.Get("q")), " "))
		if match == nil || storage.ValidateID(storage.ID(match[3])) != nil {
			return false
		}
		if strings.EqualFold(match[2], "Id") {
			return !tooling && strings.EqualFold(match[1], "IsActive") && match[4] == ""
		}
		return match[4] != ""
	}
	if len(route) < 2 || route[0] != "sobjects" || route[1] != "PermissionSetAssignment" || r.URL.RawQuery != "" {
		return false
	}
	if len(route) == 3 && route[2] == "describe" {
		return bodylessGET(r)
	}
	if tooling {
		return false
	}
	post := len(route) == 2 && r.Method == http.MethodPost
	patch := len(route) == 3 && r.Method == http.MethodPatch && storage.ValidateID(storage.ID(route[2])) == nil
	if !post && !patch {
		return false
	}
	var fields map[string]any
	if !inspectCapturedRESTBody(r, &fields) {
		return false
	}
	active, supplied := fields["IsActive"]
	if _, boolean := active.(bool); active != nil && !boolean {
		return false
	}
	if patch {
		return supplied && len(fields) == 1
	}
	assignee, _ := fields["AssigneeId"].(string)
	set, _ := fields["PermissionSetId"].(string)
	return storage.ValidateID(storage.ID(assignee)) == nil && storage.ValidateID(storage.ID(set)) == nil &&
		(len(fields) == 2 || len(fields) == 3 && supplied)
}

// Only native-observed REST shapes bypass the older local version window;
// all other routes, including SOAP and Bulk, keep their prior admission.
func (s *Server) capturedRESTWindowRequest(r *http.Request, parts []string, version string) bool {
	if len(parts) < 4 || parts[0] != "services" || parts[1] != "data" {
		return false
	}
	if capturedRESTMajor(version) != 0 && isRESTDataQueryResource(parts[3:]) {
		if r.Method != http.MethodGet {
			return true
		}
		if len(parts) == 4 && capturedRESTEmptyGET(r) && isRESTQueryBatchOpener(r, r.URL.Query()) {
			return true
		}
	}
	if s.capturedRESTReadRequest(r, parts, version) {
		return true
	}
	if len(parts) == 5 && parts[3] == "tooling" && parts[4] == "executeAnonymous" {
		return toolingExecuteAnonymousGETWindow(r, version) || toolingAnonymousQueryPOST(r, version)
	}
	if capturedRESTMajor(version) == 0 {
		return false
	}
	// The fresh WhatId capture includes both activity describes at every source
	// API in this window for the captured Developer and Enterprise shapes.
	if len(parts) == 6 && parts[3] == "sobjects" && parts[5] == "describe" &&
		(parts[4] == "Task" || parts[4] == "Event") && bodylessGET(r) &&
		r.URL.RawQuery == "" && !r.URL.ForceQuery && r.URL.EscapedPath() == "/"+strings.Join(parts, "/") {
		profile := s.plainActivityReferenceProfile()
		if profile == "P0" || profile == "P11" {
			return true
		}
	}
	// The Account PATCH controls include headerless writes and read back the name and timestamp.
	if len(parts) == 6 && parts[3] == "sobjects" && strings.EqualFold(parts[4], "Account") && storage.ValidateID(storage.ID(parts[5])) == nil {
		if r.Method == http.MethodPatch {
			return true
		}
		if capturedRESTEmptyGET(r) {
			params, err := url.ParseQuery(r.URL.RawQuery)
			if err == nil && len(params) == 1 && len(params["fields"]) == 1 && params.Get("fields") == "Name,LastModifiedDate" {
				return true
			}
		}
	}
	if historicalRESTQueryVersion(version) && s.historicalPrefixRequest(r, parts, version) {
		return true
	}
	if len(parts) >= 5 && parts[3] == "sobjects" && strings.EqualFold(parts[4], "OpportunityLineItem") {
		if len(parts) == 5 && r.Method == http.MethodPost ||
			len(parts) == 6 && r.Method == http.MethodGet && parts[5] == "describe" ||
			len(parts) == 6 && r.Method == http.MethodPatch && storage.ValidateID(storage.ID(parts[5])) == nil ||
			isRESTSourceVersionRoute(r, parts) && bodylessGET(r) && r.URL.Query().Encode() == "fields="+url.QueryEscape("UnitPrice,TotalPrice") {
			return true
		}
	}
	if len(parts) >= 5 && parts[3] == "jobs" && parts[4] == "ingest" && s.capturedBulkWriteRoute(r, version, parts[5:]) {
		return true
	}
	// Field Service update and abort controls read the stored row at the job's API version.
	if len(parts) == 6 && r.Method == http.MethodGet && parts[3] == "sobjects" && fieldServiceIngestObject(parts[4]) != "" && storage.ValidateID(storage.ID(parts[5])) == nil {
		return true
	}
	if parts[3] == "sobjects" && bodylessGET(r) && r.URL.RawQuery == "" && !r.URL.ForceQuery &&
		s.hasFinanceInventory(version) &&
		(len(parts) == 4 || len(parts) == 6 && parts[5] == "describe" && s.financeInventoryObject(parts[4])) {
		return true
	}
	if capturedRESTMajor(version) >= 51 && capturedPermissionAssignmentRequest(r, parts[3:]) {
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
	// The required-ID matrix covers both create routes at APIs 50–68.
	if r.Method == http.MethodPost && len(parts) == 5 && parts[3] == "sobjects" &&
		(strings.EqualFold(parts[4], "ContentWorkspaceMember") || strings.EqualFold(parts[4], "MobileSettingsAssignment")) {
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
		if parts[4] == "ObjectPermissions" && s.Org != nil && bodylessGET(r) && r.URL.RawQuery == "" && !r.URL.ForceQuery {
			// Native case174_object_permissions_describe/org.tsv covers this route outside discovery.
			profile, _ := storage.StandardDescribeCaptureProfile(s.Org.ResolvedFeaturesReadOnly())
			return profile == "P0"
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
	case "opportunitylineitem", "serviceappointment", "scorecard", "worktype", "contentworkspacemember", "mobilesettingsassignment":
		return true
	default:
		return false
	}
}

// The API 50–61 captures cover aggregate queries, query errors and modeled Tooling cursors.
func (s *Server) capturedHistoricalQueryRequest(r *http.Request, parts []string, version string) bool {
	if !capturedRESTEmptyGET(r) || r.URL.EscapedPath() != "/"+strings.Join(parts, "/") {
		return false
	}
	historical := historicalRESTQueryVersion(version)
	if len(parts) == 5 && parts[3] == "tooling" && parts[4] == "query" &&
		(historical || capturedRESTDataVersion(version)) {
		q, err := soql.Parse(r.URL.Query().Get("q"))
		_, batch := restQueryBatchOption(r)
		// The REST route matrix also captures single-page reads without a batch header.
		// Larger queries need their continuation route admitted separately.
		singlePage := q.HasLimit && q.Limit <= minQueryHeaderBatchSize
		return err == nil && (singlePage || historical && batch) && q.Object == "ApexClass" &&
			s.isModeledToolingObject(version, q.Object) && !q.Count &&
			len(q.ChildQueries) == 0 && len(q.Aggregates) == 0 && len(q.GroupBy) == 0 && q.Having == nil
	}
	if !historical {
		return false
	}
	switch {
	case len(parts) == 7 && parts[3] == "tooling" && parts[4] == "sobjects" && parts[5] == "ApexClass":
		// Record links retain the issuer's API version on every page.
		return r.URL.RawQuery == "" && storage.ValidateID(storage.ID(parts[6])) == nil
	case len(parts) == 6 && parts[3] == "tooling" && parts[4] == "query":
		return r.URL.RawQuery == ""
	case len(parts) == 5 && parts[3] == "query" && r.URL.RawQuery == "":
		id, _, parsed := parseQueryLocatorToken(parts[4])
		state, exists := s.queryLocators[id]
		return !parsed || !exists || state.modeledTooling ||
			state.version == version && state.nextPath == "query" && state.query != nil && capturedAccountPageQuery(*state.query)
	case len(parts) == 4 && (parts[3] == "query" || parts[3] == "queryAll"):
		values, err := url.ParseQuery(r.URL.RawQuery)
		onlyQuery := len(values) == 1
		accountPages := capturedRESTMajor(version) >= 50 && parts[3] == "query"
		sizes := len(values["batchSize"])
		withBatch := len(values) == 2 && (sizes == 1 || accountPages && sizes > 1)
		if err != nil || len(values["q"]) != 1 || !(onlyQuery || withBatch) {
			return false
		}
		q, err := soql.Parse(values.Get("q"))
		return err == nil && (sizes <= 1 && historicalAggregateQuery(q) || historicalAccountBatchRequest(r, q, accountPages) ||
			onlyQuery && (s.restQuerySelectsDecimal(q, true) || s.capturedCustomNumberRead(q)))
	}
	return false
}

// The query and queryAll captures select Name and a custom Number field, ordered by Name.
func (s *Server) capturedCustomNumberRead(q soql.Query) bool {
	if s.Org == nil || !strings.HasSuffix(strings.ToLower(q.Object), "__c") ||
		len(q.Fields) != 2 || !strings.EqualFold(q.Fields[0], "Name") ||
		len(q.Order) != 1 || !strings.EqualFold(q.Order[0].Field, "Name") || q.Order[0].Desc || q.Order[0].Nulls != "" {
		return false
	}
	if q.Where != nil || q.Having != nil || len(q.GroupBy) != 0 || len(q.Aggregates) != 0 ||
		q.HasFromRelationships() || len(q.ChildQueries) != 0 || len(q.Typeofs) != 0 ||
		q.HasLimit || q.HasOffset || q.AllRows || q.ForUpdate || q.ForView || q.ForReference ||
		q.UsingScope != "" || q.SecurityMode != "" || q.OptionsBind != "" || q.DataCategoryGroup != "" {
		return false
	}
	name, ok := storage.ResolveVisibleObjectName(*s.Org, q.Object)
	if !ok {
		return false
	}
	_, field, ok := storage.ResolveFieldDefinition(s.Org.Objects[name].Definition, s.Org.Namespace, q.Fields[1])
	return ok && field.Type == storage.FieldDecimal && (field.DisplayType == "" || strings.EqualFold(field.DisplayType, "DOUBLE"))
}

// Historical Account pages use the captured batchSize=200 header. URL
// batch openers also require time-based cursor retention.
func historicalAccountBatchRequest(r *http.Request, q soql.Query, allowOpener bool) bool {
	if !capturedAccountPageQuery(q) {
		return false
	}
	_, kind, _ := restQueryContinuationBatchSize(r, 0)
	if kind != "" {
		return true
	}
	values := r.URL.Query()
	if sizes := values["batchSize"]; allowOpener && len(sizes) > 0 {
		_, valid := parseQueryURLBatchSize(sizes[0])
		return len(sizes) > 1 || !valid
	}
	size, header := restQueryBatchOption(r)
	return header && size == "200" && len(values) == 1
}

func historicalAggregateQuery(q soql.Query) bool {
	return len(q.ChildQueries) == 0 && !q.HasFromRelationships() && (q.Count || len(q.Aggregates) != 0) &&
		(strings.EqualFold(q.Object, "Account") || strings.EqualFold(q.Object, "Site") ||
			strings.HasSuffix(strings.ToLower(q.Object), "__c"))
}

// A custom Number with no recorded display type, precision or scale retains
// the stored numeric spelling in REST.
func restNumberWithoutScale(field storage.Field) bool {
	return field.Type == storage.FieldDecimal && field.DisplayType == "" &&
		field.Precision == 0 && field.Scale == 0 && !field.ScaleSpecified
}

// Decimal reads omit Id unless selected. In the historical window, custom
// Number fields with incomplete metadata require the captured query shape.
func (s *Server) restQuerySelectsDecimal(query soql.Query, historical bool) bool {
	if s.Org == nil || query.Count || len(query.Aggregates) != 0 || len(query.GroupBy) != 0 || len(query.ChildQueries) != 0 || query.HasFromRelationships() || len(query.Typeofs) != 0 {
		return false
	}
	object, ok := storage.ResolveVisibleObjectName(*s.Org, query.Object)
	if !ok {
		return false
	}
	definition := s.Org.Objects[object].Definition
	custom := strings.HasSuffix(strings.ToLower(object), "__c")
	for _, selected := range query.Fields {
		_, field, ok := storage.ResolveFieldDefinition(definition, s.Org.Namespace, selected)
		if ok && field.Type == storage.FieldDecimal && (!historical || !custom || !restNumberWithoutScale(field)) {
			return true
		}
	}
	return false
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
