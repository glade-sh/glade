package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type Server struct {
	mu            sync.RWMutex
	bodySlotsOnce sync.Once
	bodySlots     chan struct{}
	Org           *storage.OrgState
	Store         interface {
		Save(storage.OrgState) error
	}
	Source       SourceMetadata
	LimitProfile string
	// PublicDemo applies the global request-body cap (maxRequestBodyBytes) to
	// every route. Local mode leaves Bulk, composite tree/graph and blob uploads
	// unbounded, matching Salesforce.
	PublicDemo bool
	LimitMode  vm.LimitMode
	LimitCaps  vm.LimitCaps
	// VisualforceHTMLUserID is the process-configured principal for Visualforce HTML
	// rendering and remoting. It is resolved against Org.User; empty or unknown
	// values fail closed, and Visualforce request headers cannot select the user.
	VisualforceHTMLUserID storage.ID
	Index                 *typesys.Index
	runtime               *vm.VM
	runtimeErr            error

	queryLocators          map[string]queryLocatorState
	queryOrder             queryLocatorOrder
	queryExpiryTimer       *time.Timer
	queryTimerDeadline     time.Time
	nextQueryID            int
	bulkQueryJobs          map[string]bulkQueryJob
	bulkIngestJobs         map[string]bulkIngestJob
	nextBulkJobID          int
	bulkV1Jobs             map[string]bulkV1Job
	nextBulkV1JobID        int
	lightning              lightningState
	devRunEvents           []DevRunEvent
	nextDevRunSeq          int
	metadataJobs           map[string]metadataLocalJob
	nextMetadataDeployID   int
	nextMetadataRetrieveID int

	visualforceViewStateMu     sync.Mutex
	visualforceViewStateSecret []byte
}

type queryLocatorState struct {
	expiresAt time.Time
	totalSize int
	// Records are copied at cursor creation. Composite children share the
	// immutable records and parsed query while copying cursor metadata.
	records        []storage.Record
	query          *soql.Query
	batchSize      int
	version        string
	nextPath       string
	modeledTooling bool
	completed      bool
}

type queryLocatorOrder struct {
	expiries  queryExpiryHeap
	active    []string
	completed []string
}

const (
	minQueryHeaderBatchSize = 200
	maxQueryBatchSize       = 2000
	maxQueryLocators        = 32
)

const maxLocalRequestBodyBytes = 4 * 1000 * 1000

const visualforceHTMLUserIDEnv = "GLADE_VISUALFORCE_HTML_USER_ID"

func configuredVisualforceHTMLUserID() storage.ID {
	return storage.ID(strings.TrimSpace(os.Getenv(visualforceHTMLUserIDEnv)))
}

type apiVersionEntry struct {
	Version string `json:"version"`
	Label   string `json:"label"`
	URL     string `json:"url"`
}

const localOAuthUnsupportedMessage = "Full OAuth flows are not implemented by the local server; /services/oauth2/token issues local tokens and /services/oauth2/revoke revokes them"

const apexRestUnsupportedMessage = "Apex @RestResource dispatch is not implemented in the local server"

var apexRestAllowedMethods = []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete}

const devNoStoreCacheControl = "no-store, no-cache, must-revalidate, max-age=0"

func setDevNoStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", devNoStoreCacheControl)
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
}

func (s *Server) advertisedRESTAPIVersion() (string, error) {
	if s != nil && s.Org != nil {
		version, err := storage.ResolveRESTAPIVersion(s.Org.APIVersion)
		if err != nil {
			return "", fmt.Errorf("unsupported API version %s", strings.TrimSpace(s.Org.APIVersion))
		}
		return version, nil
	}
	return storage.DefaultRESTAPIVersion, nil
}

type resetScopeInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	NoOp        bool   `json:"noOp"`
}

var unsupportedRESTNamespaces = map[string]string{
	"actions":      "Actions",
	"analytics":    "Analytics",
	"appMenu":      "AppMenu",
	"apps":         "Apps",
	"chatter":      "Chatter",
	"connect":      "Connect",
	"metadata":     "Metadata",
	"process":      "Process",
	"quickActions": "QuickActions",
	"support":      "Support",
	"tabs":         "Tabs",
	"theme":        "Theme",
	"wave":         "Wave",
}

type gladeStatePayload struct {
	LocalOnly   bool                   `json:"localOnly"`
	Summary     storage.InspectSummary `json:"summary"`
	ResetScopes []resetScopeInfo       `json:"resetScopes"`
}

type gladeResetPayload struct {
	Success    bool                   `json:"success"`
	Scopes     []string               `json:"scopes"`
	NoOpScopes []string               `json:"noOpScopes,omitempty"`
	Summary    storage.InspectSummary `json:"summary"`
}

type fixtureLoadMode string

const (
	fixtureLoadModeMerge   fixtureLoadMode = "merge"
	fixtureLoadModeReplace fixtureLoadMode = "replace"
)

type gladeDiscoveryPayload struct {
	LocalOnly bool              `json:"localOnly"`
	URLs      map[string]string `json:"urls"`
}

func New(org *storage.OrgState) *Server {
	removeAutomatedProcessUsers(org)
	return &Server{Org: org, VisualforceHTMLUserID: configuredVisualforceHTMLUserID()}
}

func NewWithStore(org *storage.OrgState, store interface{ Save(storage.OrgState) error }) *Server {
	removeAutomatedProcessUsers(org)
	return &Server{Org: org, Store: store, VisualforceHTMLUserID: configuredVisualforceHTMLUserID()}
}

func NewWithSource(org *storage.OrgState, source SourceMetadata) *Server {
	removeAutomatedProcessUsers(org)
	return &Server{Org: org, Source: source, VisualforceHTMLUserID: configuredVisualforceHTMLUserID()}
}

func NewWithStoreAndSource(org *storage.OrgState, store interface{ Save(storage.OrgState) error }, source SourceMetadata) *Server {
	removeAutomatedProcessUsers(org)
	return &Server{Org: org, Store: store, Source: source, VisualforceHTMLUserID: configuredVisualforceHTMLUserID()}
}

func (s *Server) SetProjectIndex(index typesys.Index) {
	s.Index = &index
	machine, err := apextest.NewProjectRuntimeForRequest(index)
	s.runtimeErr = err
	if err != nil {
		s.runtime = nil
		return
	}
	s.runtime = machine
}

// SetProjectRuntime installs a precompiled request runtime template for Apex
// REST dispatch. The server clones the template for each request.
func (s *Server) SetProjectRuntime(index typesys.Index, runtime *vm.VM, runtimeErr error) {
	s.Index = &index
	s.runtime = runtime
	s.runtimeErr = runtimeErr
}

func (s *Server) ReloadProjectState(source SourceMetadata, index typesys.Index, runtime *vm.VM, runtimeErr error) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := resource.ApplyProjectEventSubscribers(s.Org, index, nil); err != nil {
		runtimeErr = err
	}
	resource.ApplyHierarchyAccessObjects(s.Org, source.Project.HierarchyAccessObjects)
	if err := resource.RefreshProjectOwnerSharingRules(s.Org, source.Project); err != nil && runtimeErr == nil {
		runtimeErr = err
	}
	s.Source = source
	s.Index = &index
	s.runtime = runtime
	s.runtimeErr = runtimeErr
	s.resetLightningCacheLocked()
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !localRequestOriginAllowed(r) {
		http.Error(w, "cross-origin request forbidden", http.StatusForbidden)
		return
	}
	parts := splitPath(r.URL.EscapedPath())
	release, ok := s.stageRequestBody(w, r)
	if !ok {
		return
	}
	defer release()
	readOnly := canServeWithReadLock(r, parts)
	if readOnly {
		s.mu.RLock()
		defer s.mu.RUnlock()
	} else {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.expireQueryLocators(time.Now())
		defer s.scheduleQueryLocatorExpiry()
	}
	if !readOnly && hasIssuedTokens() {
		before := snapshotIssuedUsers(s, s.Org)
		defer func() {
			if s.Org != nil {
				revokeChangedUsers(s, before, s.Org.Objects["User"].Records)
			}
		}()
	}
	if !s.issuedUserStillExists(r) {
		http.Error(w, "invalid or expired local token", http.StatusUnauthorized)
		return
	}
	s.serveHTTPLocked(w, r, parts)
}

func (s *Server) issuedUserStillExists(r *http.Request) bool {
	userID, ok := r.Context().Value(issuedUserContextKey{}).(string)
	if !ok {
		return true
	}
	token, ok := r.Context().Value(issuedTokenContextKey{}).(string)
	if !ok {
		return false
	}
	boundUser, valid := issuedTokenUserFor(token, s)
	if !valid || boundUser != userID {
		return false
	}
	if s.Org == nil {
		return false
	}
	user, exists := userRecord(s.Org.Objects["User"], storage.ID(userID))
	return exists && !user.System.IsDeleted
}

func canServeWithReadLock(r *http.Request, parts []string) bool {
	if r == nil || r.Method != http.MethodGet {
		return false
	}
	if len(parts) == 0 {
		return false
	}
	if len(parts) == 3 && parts[0] == "id" {
		return true
	}
	if len(parts) >= 1 && parts[0] == "resource" {
		return true
	}
	if len(parts) >= 1 && parts[0] == "assets" {
		return true
	}
	if len(parts) < 2 || parts[0] != "services" {
		return false
	}
	if parts[1] == "oauth2" {
		return true
	}
	if parts[1] != "data" {
		return false
	}
	if len(parts) == 2 || len(parts) == 3 {
		return true
	}
	rest := parts[3:]
	if len(rest) == 0 {
		return true
	}
	switch rest[0] {
	case "sobjects", "recent", "search", "limits":
		return true
	default:
		_, unsupported := unsupportedRESTNamespaceMessage(rest[0])
		return unsupported
	}
}

func (s *Server) serveHTTPLocked(w http.ResponseWriter, r *http.Request, parts []string) {
	// Browsers request a default favicon even when the page provides no icon.
	if r.URL.Path == "/favicon.ico" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.URL.Path == "/_ui/common/data/LookupPage" {
		s.handleVisualforceLookupSearch(w, r)
		return
	}
	if s.handleVisualforcePresentationAsset(w, r) {
		return
	}
	if r.URL.Path == "/servlet/servlet.ExternalRedirect" {
		s.handleVisualforceExternalRedirect(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if len(parts) == 0 && s.hasLWCWorkbenchProject() {
		s.handleLWCShell(w, r, nil)
		return
	}
	if len(parts) >= 2 && parts[0] == "apex" {
		s.handleVisualforcePage(w, r, parts[1:])
		return
	}
	if len(parts) == 1 && storage.ValidateID(storage.ID(parts[0])) == nil {
		s.handleVisualforceLookupRecord(w, r, parts)
		return
	}
	if len(parts) >= 1 && parts[0] == "record" {
		s.handleVisualforceLookupRecord(w, r, parts[1:])
		return
	}
	if len(parts) >= 1 && parts[0] == "lightning" {
		s.handleLightning(w, r, parts[1:])
		return
	}
	if len(parts) >= 1 && parts[0] == "assets" {
		s.handleLightningAssets(w, r, parts[1:])
		return
	}
	if len(parts) >= 1 && parts[0] == "lwc" {
		s.handleLWCShell(w, r, parts[1:])
		return
	}
	if len(parts) >= 1 && parts[0] == "db" {
		s.handleDBManagerShell(w, r, parts[1:])
		return
	}
	if len(parts) >= 1 && parts[0] == "resource" {
		s.handleStaticResource(w, r, parts[1:])
		return
	}
	if len(parts) >= 2 && parts[0] == "services" && parts[1] == "oauth2" {
		s.handleOAuth(w, r, parts[2:])
		return
	}
	if len(parts) == 3 && parts[0] == "id" {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		payload, err := s.identityPayload(r, storage.ID(parts[2]))
		if err != nil {
			writeSalesforceError(w, errUnknownEndpoint, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, payload)
		return
	}
	if len(parts) == 2 && parts[0] == "services" && parts[1] == "data" {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, s.apiVersionDiscoveryPayload())
		return
	}
	if s.serveCapturedToolingTests(w, r, parts) {
		return
	}
	if s.serveCapturedBuiltinSymbols(w, r, parts) {
		return
	}
	if s.serveCapturedEmptyCompileResults(w, r, parts) {
		return
	}
	if isSfLoginUserLookup(r.Method, parts) {
		parts[2] = "v" + storage.DefaultRESTAPIVersion
	}
	if requested, ok := requestAPIVersion(parts); ok {
		if len(parts) == 4 && parts[1] == "data" && parts[3] == "query" &&
			s.serveCapturedInvalidFromRelationship(w, r, requested) {
			return
		}
		version, err := resolveRequestAPIVersion(requested, parts)
		if err != nil && parts[1] == "data" {
			switch {
			case s.capturedRESTWindowRequest(r, parts, requested),
				s.bulkQueryJobRESTVersion(r, parts, requested):
				version, err = strings.TrimPrefix(requested, "v"), nil
			case capturedRESTDateWindowRequest(r, parts, requested):
				if parts[3] == "composite" && writeCapturedDateCompositeVersionError(w, requested) {
					return
				}
				version, err = strings.TrimPrefix(requested, "v"), nil
			}
		}
		if err != nil && isRESTSourceVersionRoute(r, parts) {
			// Direct SOQL and its record links use the source API range.
			if queryVersion, queryErr := apexversion.ResolveSource(requested); queryErr == nil {
				version, err = queryVersion, nil
			}
		}
		if err != nil {
			message := "unsupported API version " + requested
			switch {
			case parts[1] == "Soap":
				writeSOAPFault(w, http.StatusInternalServerError, "sf:INVALID_VERSION", message)
			case parts[1] == "data" && restVersionUnservedNatively(requested) == restVersionRetired:
				writeJSON(w, http.StatusGone, []salesforceError{{ErrorCode: "GONE", Message: nativeRetiredRESTVersionMessage}})
			case parts[1] == "data" && (restVersionUnservedNatively(requested) == restVersionAbsent || capturedRESTMissingResource(r, parts)):
				writeSalesforceError(w, errUnknownEndpoint, nativeUnservedRESTVersionMessage)
			default:
				writeSalesforceError(w, errUnknownEndpoint, message)
			}
			return
		}
		switch parts[1] {
		case "data":
			parts[2] = "v" + version
		case "Soap":
			parts[3] = version
		case "async":
			parts[2] = version
		}
	}
	if len(parts) >= 3 && parts[0] == "services" && parts[1] == "Soap" {
		s.handleSOAP(w, r, parts[2:])
		return
	}
	if len(parts) >= 2 && parts[0] == "services" && parts[1] == "async" {
		s.handleBulkV1(w, r, parts[2:])
		return
	}
	if len(parts) >= 2 && parts[0] == "services" && parts[1] == "apexrest" {
		if !methodAllowed(r, apexRestAllowedMethods...) {
			writeMethodNotAllowed(w, apexRestAllowedMethods...)
			return
		}
		s.handleApexRest(w, r)
		return
	}
	if len(parts) < 3 || parts[0] != "services" || parts[1] != "data" {
		writeSalesforceError(w, errUnknownEndpoint)
		return
	}
	rest := parts[3:]
	if len(parts) == 3 {
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, resourceDiscoveryPayload(parts[2]))
		return
	}
	switch {
	case len(rest) == 1 && rest[0] == "sobjects":
		s.handleSObjects(w, r, parts[2])
	case len(rest) >= 2 && rest[0] == "sobjects":
		s.handleObjectBreadth(w, r, parts[2], rest[1:])
	case len(rest) == 1 && rest[0] == "query":
		s.handleQuery(w, r, parts[2], "query", false)
	case len(rest) == 2 && rest[0] == "query":
		s.handleQueryMore(w, r, rest[1], parts[2])
	case len(rest) == 1 && rest[0] == "queryAll":
		s.handleQuery(w, r, parts[2], "query", true)
	case len(rest) == 2 && rest[0] == "queryAll" && supportsRESTQueryAllLocator(parts[2], r.Method):
		s.handleRESTQueryAllLocator(w, r, rest[1], parts[2])
	case len(rest) == 1 && rest[0] == "recent":
		s.handleRecent(w, r, parts[2])
	case len(rest) == 1 && rest[0] == "search":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Search/SOSL is not implemented in the local server")
	case len(rest) == 1 && rest[0] == "limits":
		s.handleLimits(w, r)
	case len(rest) == 2 && rest[0] == "limits" && rest[1] == "recordCount":
		s.handleRecordCount(w, r)
	case len(rest) >= 1 && rest[0] == "tooling":
		s.handleTooling(w, r, parts[2], rest[1:])
	case len(rest) == 2 && rest[0] == "ui-api" && rest[1] == "records":
		s.handleUIAPIRecordCreate(w, r)
	case len(rest) >= 1 && rest[0] == "jobs":
		s.handleBulkJobsWithQueryPaging(w, r, parts[2], rest[1:])
	case len(rest) >= 1 && rest[0] == "metadata":
		s.handleMetadataRESTWithJobs(w, r, parts[2], rest[1:])
	case len(rest) >= 1 && rest[0] == "composite":
		s.handleCompositeBreadth(w, r, parts[2], rest[1:])
	case len(rest) >= 3 && rest[0] == "actions" && rest[1] == "custom" && rest[2] == "apex":
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Invocable Apex REST actions are not implemented in the local server")
	case len(rest) >= 3 && rest[0] == "async" && rest[1] == "specifications" && rest[2] == "oas3":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "OpenAPI specification generation is not implemented in the local server")
	case len(rest) >= 1 && rest[0] == "glade":
		s.handleGLADE(w, r, rest[1:])
	case len(rest) >= 1:
		if message, ok := unsupportedRESTNamespaceMessage(rest[0]); ok {
			if r.Method != http.MethodGet {
				writeMethodNotAllowed(w, http.MethodGet)
				return
			}
			writeSalesforceError(w, errUnsupportedFeature, message)
			return
		}
		writeSalesforceError(w, errUnknownEndpoint)
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

// Salesforce serves REST versions from oldestPlatformRESTAPIVersion through
// the org release; the newest endpoint-window version is that release. It
// answers whole versions outside that range with its own bodies (rows in
// testdata/rest_api_version_routes.json):
//   - below the oldest version, 410 GONE (rows rest_*_floor@30.0);
//   - above the release, 404 NOT_FOUND (rows rest_*@69.0, rest_versions_list).
//
// Requests inside that range but outside the local route's version window
// keep the explicit unsupported-version message.
const (
	oldestPlatformRESTAPIVersion     = 31
	nativeRetiredRESTVersionMessage  = "The requested resource no longer exists."
	nativeUnservedRESTVersionMessage = "The requested resource does not exist"
)

// These GET resources were absent at the captured API versions even
// though Salesforce serves those versions for other resources.
func capturedRESTMissingResource(r *http.Request, parts []string) bool {
	if r.Method != http.MethodGet || r.URL.RawQuery != "" || r.URL.ForceQuery ||
		r.URL.EscapedPath() != "/"+strings.Join(parts, "/") {
		return false
	}
	return len(parts) == 4 && parts[2] == "v31.0" && parts[3] == "composite" ||
		len(parts) == 6 && parts[2] == "v59.0" && parts[3] == "ui-api" && parts[4] == "list-info"
}

type restVersionNativeState int

const (
	restVersionServed restVersionNativeState = iota // served natively, or not a whole version
	restVersionRetired
	restVersionAbsent
)

func restVersionUnservedNatively(requested string) restVersionNativeState {
	digits, ok := strings.CutSuffix(strings.TrimPrefix(requested, "v"), ".0")
	if !ok || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return restVersionServed
	}
	major, err := strconv.Atoi(digits)
	if err != nil {
		return restVersionServed
	}
	newest := storage.SupportedRESTAPIVersions[len(storage.SupportedRESTAPIVersions)-1]
	newestMajor, err := strconv.Atoi(strings.TrimSuffix(newest, ".0"))
	switch {
	case err != nil:
		return restVersionServed
	case major < oldestPlatformRESTAPIVersion:
		return restVersionRetired
	case major > newestMajor:
		return restVersionAbsent
	}
	return restVersionServed
}

func isRESTSourceVersionRoute(r *http.Request, parts []string) bool {
	if len(parts) < 4 || parts[1] != "data" {
		return false
	}
	switch parts[3] {
	case "query", "queryAll":
		return isRESTSourceQueryRoute(r, parts)
	case "sobjects":
		return r.Method == http.MethodGet && len(parts) == 6 && storage.ValidateID(storage.ID(parts[5])) == nil
	default:
		return false
	}
}

// The API 62 captures cover the record routes. The release window still
// governs the rest of the endpoint surface, including Tooling.
func resolveRequestAPIVersion(requested string, parts []string) (string, error) {
	if storage.NormalizeRESTAPIVersion(requested) == "62.0" {
		switch parts[1] {
		case "data":
			if len(parts) > 3 {
				switch parts[3] {
				case "sobjects", "query", "queryAll", "composite", "jobs", "ui-api":
					return "62.0", nil
				}
			}
		case "Soap":
			if parts[2] == "u" {
				return "62.0", nil
			}
		}
	}
	return storage.ResolveRESTAPIVersion(requested)
}

// isSfLoginUserLookup matches the one request Salesforce CLI pins to v51.0
// during sf org login access-token: GET sobjects/User/<id>. The local server
// answers it with its default API version. Other v51.0 routes stay rejected.
func isSfLoginUserLookup(method string, parts []string) bool {
	return method == http.MethodGet && len(parts) == 6 && parts[0] == "services" && parts[1] == "data" &&
		parts[2] == "v51.0" && parts[3] == "sobjects" && parts[4] == "User" &&
		strings.HasPrefix(parts[5], "005") && storage.ValidateID(storage.ID(parts[5])) == nil
}

func requestAPIVersion(parts []string) (string, bool) {
	if len(parts) < 3 || parts[0] != "services" {
		return "", false
	}
	switch parts[1] {
	case "data", "async":
		return parts[2], true
	case "Soap":
		if len(parts) >= 4 {
			return parts[3], true
		}
	}
	return "", false
}

func (s *Server) hasLWCWorkbenchProject() bool {
	if s == nil {
		return false
	}
	p := s.Source.Project
	return len(p.LWCFiles) > 0 || len(p.LWCHTMLFiles) > 0 || len(p.LWCMetaFiles) > 0 || len(p.FlexiPageFiles) > 0 || len(p.TabFiles) > 0
}
