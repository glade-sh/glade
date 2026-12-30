package server

import (
	"errors"
	"fmt"
	"log"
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
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

type Server struct {
	accessIndexes vm.DataAccessIndexes
	// Only request-local readers carry access and wire metadata.
	access        *vm.DataAccess
	detail        *detailView
	mu            sync.RWMutex
	bodySlotsOnce sync.Once
	bodySlots     chan struct{}
	Org           *storage.OrgState
	Store         interface {
		Save(storage.OrgState) error
	}
	// OnClose runs once, at the end of Close.
	OnClose func() error
	// unsavedWrites is set while the live org may hold records that no save
	// has written. Only a save of the whole org ends that.
	unsavedWrites     bool
	unsavedRecords    storage.UnsavedRecords
	processUsers      map[storage.ID]storage.Record
	repairedSequences map[string]uint64
	generation        uint64
	dbGeneration      uint64
	apexLogs          apexLogStore
	owner             *RestartingServer
	users             int // protected by owner.mu

	// RequireDBGeneration rejects unversioned writes on the dedicated DB UI listener.
	RequireDBGeneration bool
	// JobsWait says that this process does not run the delayed jobs of its database.
	JobsWait bool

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
	savedClassValidity    apextest.SavedClassValidity
	runtime               *vm.VM
	runtimeErr            error
	toolingSources        map[string]bool
	toolingSourceErr      error

	userRecentMu  sync.Mutex
	recentUserIDs map[storage.ID][]storage.ID

	queryLocators          map[string]queryLocatorState
	queryOrder             queryLocatorOrder
	queryExpiryTimer       *time.Timer
	queryTimerDeadline     time.Time
	nextQueryID            int
	earlierCursors         []issuedCursors // newest first
	bulkQueryJobs          map[string]bulkQueryJob
	bulkIngestJobs         map[string]bulkIngestJob
	nextBulkJobID          int
	bulkV1Jobs             map[string]bulkV1Job
	nextBulkV1JobID        int
	lightning              lightningState
	lightningObjects       map[string]bool
	projectViews           visualforce.ProjectListViews
	slackSessions          map[slackSessionKey]slackSessionEntry
	localPlatformEvents    localPlatformEventJournal
	devRunEvents           []DevRunEvent
	nextDevRunSeq          int
	metadataJobs           map[string]metadataLocalJob
	nextMetadataDeployID   int
	nextMetadataRetrieveID int

	visualforceViewStateMu     sync.Mutex
	visualforceViewStateSecret []byte
	previousViewStateSecret    []byte // of the server this one replaced
}

type queryLocatorState struct {
	creator   storage.ID
	expiresAt time.Time
	totalSize int
	// Records are copied at cursor creation. Composite children share the
	// immutable records and parsed query while copying cursor metadata.
	records        []storage.Record
	query          *soql.Query
	batchSize      int
	version        string
	nextPath       string
	terminalOffset int // Nonzero for an empty parent page following a split child result.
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

// fixtureStockOrgBytes is the room a posted fixture gets for the stock org.
// Every export carries those rows, because an import cannot tell a row left out
// from a row the user deleted. TestStockOrgFitsFixtureAllowance fails when the
// stock org outgrows it.
const fixtureStockOrgBytes = 2 * 1000 * 1000

// maxFixtureRequestBodyBytes keeps the usual request limit for the user's own
// records, whatever the stock org adds. Only the fixture import uses it.
const maxFixtureRequestBodyBytes = maxLocalRequestBodyBytes + fixtureStockOrgBytes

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
	return NewWithStoreAndSource(org, nil, SourceMetadata{})
}

func NewWithStore(org *storage.OrgState, store interface{ Save(storage.OrgState) error }) *Server {
	return NewWithStoreAndSource(org, store, SourceMetadata{})
}

func NewWithSource(org *storage.OrgState, source SourceMetadata) *Server {
	return NewWithStoreAndSource(org, nil, source)
}

func NewWithStoreAndSource(org *storage.OrgState, store interface{ Save(storage.OrgState) error }, source SourceMetadata) *Server {
	if _, stored := store.(*storage.SQLiteStore); stored {
		org.SetLocalJobClock(time.Now)
		org.AdvanceStoredIDSequences()
	}
	processUsers := removeSeededProcessUser(org)
	s := &Server{Org: org, processUsers: processUsers, dbGeneration: databaseGeneration(store, org), Store: store, Source: source, VisualforceHTMLUserID: configuredVisualforceHTMLUserID()}
	s.toolingSourceErr = s.restoreToolingRecords()
	return s
}

// SetProjectIndex reports source drift to callers that can reload the project.
// Keep serving an existing generation while the replacement is retried.
func (s *Server) SetProjectIndex(index typesys.Index) error {
	if s.installSavedToolingRuntime(index) {
		return nil
	}
	machine, index, err := apextest.NewProjectRuntimeWithSourceSnapshot(index)
	var bodyDrift *apextest.SourceSnapshotMismatchError
	var metadataDrift *typesys.SourceSnapshotMismatchError
	if errors.As(err, &bodyDrift) || errors.As(err, &metadataDrift) {
		if s.runtime != nil && s.runtimeErr == nil {
			return err
		}
		// On first installation there is no previous runtime to serve.
		machine, err = apextest.NewProjectRuntimeForRequest(index)
	}
	s.setProjectRuntime(index, machine, err)
	return nil
}

// SetProjectRuntime installs a request runtime template for Apex REST dispatch.
// Rebuild it when the database includes classes absent from the project index.
func (s *Server) SetProjectRuntime(index typesys.Index, runtime *vm.VM, runtimeErr error) {
	if s.installSavedToolingRuntime(index) {
		return
	}
	s.setProjectRuntime(index, runtime, runtimeErr)
}

func (s *Server) setProjectRuntime(index typesys.Index, runtime *vm.VM, runtimeErr error) {
	s.Index = &index
	s.savedClassValidity = apextest.UpdateSavedClassValidity(s.Index, s.savedClassValidity)
	s.Source.applyApexClassValidity(s.savedClassValidity.Invalidations)
	s.runtime = runtime
	s.runtimeErr = runtimeErr
}

// ReloadProjectState returns any validation error that prevents publication.
func (s *Server) ReloadProjectState(source SourceMetadata, index typesys.Index, runtime *vm.VM, runtimeErr error) error {
	return s.reloadProjectState(source, index, runtime, runtimeErr, nil)
}

func (s *Server) reloadProjectState(source SourceMetadata, index typesys.Index, runtime *vm.VM, runtimeErr error, refresh ProjectOrgRefresh) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshProjectOrg(index, refresh); err != nil {
		log.Printf("project reload failed: %v", err)
		return err
	}
	// Validate the project before replacing the live runtime. Saved sources
	// are overlaid below, so keep their stream positions until then.
	subscribers := s.Org
	if len(s.toolingSources) != 0 {
		candidate := s.Org.CloneObjectsShallow(1)
		subscribers = &candidate
	}
	if err := resource.ApplyProjectEventSubscribers(subscribers, index, nil); err != nil {
		log.Printf("project reload failed: %v", err)
		return err
	}
	resource.RefreshProjectPackages(s.Org, source.Project)
	resource.ApplyHierarchyAccessObjects(s.Org, source.Project.HierarchyAccessObjects)
	ownerErr := resource.RefreshProjectOwnerSharingRules(s.Org, source.Project)
	if err := s.releaseToolingSources(); err != nil {
		return err
	}
	if s.Source.Project.Root != source.Project.Root {
		s.projectViews = visualforce.ProjectListViews{}
	}
	s.Source = source
	s.toolingSourceErr = s.restoreToolingRecords()
	s.SetProjectRuntime(index, runtime, runtimeErr)
	if s.runtimeErr == nil {
		s.runtimeErr = ownerErr
	}
	s.resetLightningCacheLocked()
	s.clearPreviewState()
	return nil
}

func (s *Server) clearPreviewState() {
	s.lightningObjects = nil
	s.projectViews.Invalidate()
	s.slackSessions = nil
	// Existing subscribers can keep using their last replay ID after a reset.
	s.localPlatformEvents.entries = nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.serveHTTP(w, r, false)
}

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request, busy bool) {
	if !localRequestOriginAllowed(r) {
		http.Error(w, "cross-origin request forbidden", http.StatusForbidden)
		return
	}
	parts := splitPath(r.URL.EscapedPath())
	if busy && r.Body != nil && r.Body != http.NoBody {
		http.Error(w, "server busy", http.StatusServiceUnavailable)
		return
	}
	release, ok := s.stageRequestBody(w, r)
	if !ok {
		return
	}
	defer release()
	readOnly := canServeWithReadLock(r, parts)
	if busy {
		if !s.mu.TryLock() {
			http.Error(w, "server busy", http.StatusServiceUnavailable)
			return
		}
		defer s.mu.Unlock()
		defer s.scheduleQueryLocatorExpiry()
	} else if readOnly {
		unlock := s.lockReadRequest(parts)
		defer unlock()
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
	s.serveHTTPLocked(w, s.withRequestAccess(r), parts)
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

// A request for a cold sObject can install its schema. It must exclude
// handlers that read or iterate the object map directly.
func (s *Server) lockReadRequest(parts []string) func() {
	s.mu.RLock()
	if len(parts) >= 5 && parts[0] == "services" && parts[1] == "data" && parts[3] == "sobjects" && s.Org.StandardSpreadSourceBacked() {
		if _, cold := storage.LazyStandardObjectName(s.Org, parts[4]); cold {
			s.mu.RUnlock()
			s.mu.Lock()
			// The route rechecks the current org under the write lock.
			return s.mu.Unlock
		}
	}
	return s.mu.RUnlock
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
	if len(parts) == 1 && parts[0] == "apex" && r.Method == http.MethodGet {
		s.handleVisualforcePageList(w)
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
	if len(parts) >= 1 && parts[0] == "slack" {
		s.handleSlackPreview(w, r, parts[1:])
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
	// Salesforce CLI sessions use the native Tooling method contract. Direct
	// local clients also have a POST extension for submitting anonymous Apex.
	if r.Method == http.MethodPost && len(parts) == 5 && parts[0] == "services" && parts[1] == "data" &&
		parts[3] == "tooling" && parts[4] == "executeAnonymous" && strings.HasPrefix(parts[2], "v") &&
		capturedRESTMajor(parts[2]) != 0 &&
		r.Context().Value(sfClientSessionKey{}) == true {
		w.Header().Set("Allow", "HEAD,GET")
		writeSalesforceError(w, errMethodNotAllowed, "HTTP Method 'POST' not allowed. Allowed are HEAD,GET")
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
	if isRESTUserLookup(r.Method, parts) {
		version := parts[2]
		// An Automated Process User's own URL takes precedence over the CLI login fallback.
		if major := capturedRESTMajor(version); s.Org != nil && major >= 50 && major < 62 && strings.HasPrefix(version, "v") &&
			r.ContentLength == 0 && r.URL.RawQuery == "" && !r.URL.ForceQuery && r.URL.EscapedPath() == "/"+strings.Join(parts, "/") {
			if users, ok := s.Org.Objects["User"]; ok {
				if user, ok := platformUserByID(users, storage.ID(parts[5])); ok && string(user.ID) == parts[5] {
					s.serveRESTUserRecord(w, r, version, user.ID)
					return
				}
			}
		}
		if version == "v51.0" && !s.capturedHistoricalUserRoutes() {
			parts[2] = "v" + storage.DefaultRESTAPIVersion
		}
	}
	if len(parts) == 4 && parts[0] == "services" && parts[1] == "Soap" && parts[2] == "m" &&
		r.Method == http.MethodPost && !strings.HasPrefix(parts[3], "v") && capturedRESTMajor(parts[3]) != 0 &&
		s.serveMetadataDescribe(w, r, parts[3]) {
		return
	}
	if requested, ok := requestAPIVersion(parts); ok {
		if len(parts) == 4 && parts[1] == "data" && parts[3] == "query" &&
			s.serveCapturedInvalidFromRelationship(w, r, requested) {
			return
		}
		version, err := resolveRequestAPIVersion(r.Method, requested, parts)
		if err != nil && parts[1] == "data" {
			switch {
			case capturedRESTMajor(requested) != 0 && signedInDataRoute(r, parts) && s.hasPermissionFiles(),
				capturedCompositeLimitsRequest(r, requested), historicalRecordWriteRoute(r, parts, requested),
				historicalToolingQueryRoute(r, parts, requested), s.capturedRESTWindowRequest(r, parts, requested),
				refusedRESTQueryRoute(r, parts, requested), s.olderRESTQueryRead(r, parts, requested),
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
			version, err = apexversion.ResolveSource(requested)
			if err != nil && historicalRESTQueryVersion(requested) && parts[3] == "sobjects" &&
				parts[4] == "Account" && bodylessGET(r) && r.URL.RawQuery == "" && !r.URL.ForceQuery &&
				r.URL.EscapedPath() == "/"+strings.Join(parts, "/") {
				// Account query pages link back to the API that issued them.
				version, err = strings.TrimPrefix(requested, "v"), nil
			}
		}
		if err != nil && r.Method == http.MethodPost && parts[1] == "Soap" && isApexSOAPPath(parts[2:]) {
			switch {
			case requested == "69.0":
				writeSOAPFault(w, http.StatusInternalServerError, "sf:UNSUPPORTED_API_VERSION", "UNSUPPORTED_API_VERSION: Invalid Api version specified on URL")
				return
			case nativeExecuteAnonymousVersion(requested):
				// The Apex WSDL has its own version window. Older local SOAP
				// dialects retain the version policy of their endpoint.
				s.serveSOAPExecuteAnonymous(w, r, requested, true)
				return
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
				writeSalesforceError(w, errUnknownEndpoint, nativeRESTResourceNotFoundMessage)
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
	case isRESTDataQueryResource(rest):
		if len(rest) == 2 && rest[0] == "queryAll" && r.Method == http.MethodGet && !supportsRESTQueryAllLocator(parts[2], r.Method) {
			writeSalesforceError(w, errUnknownEndpoint)
			return
		}
		s.handleRESTDataQuery(w, r, parts[2], rest)
	case len(rest) == 1 && rest[0] == "recent":
		s.handleRecent(w, r, parts[2])
	case len(rest) == 1 && rest[0] == "search":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		s.handleSearch(w, r, parts[2])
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
	case len(rest) == 4 && rest[0] == "actions" && rest[1] == "custom" && rest[2] == "flow" && r.Method == http.MethodPost:
		s.handleFlowLookupAction(w, r, rest[3])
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
	oldestPlatformRESTAPIVersion      = 31
	nativeRetiredRESTVersionMessage   = "The requested resource no longer exists."
	nativeRESTResourceNotFoundMessage = "The requested resource does not exist"
)

// These GET resources were absent at the captured API versions even
// though Salesforce serves those versions for other resources.
func capturedRESTMissingResource(r *http.Request, parts []string) bool {
	captured := len(parts) == 4 && parts[2] == "v31.0" && parts[3] == "composite" ||
		len(parts) == 6 && parts[2] == "v59.0" && parts[3] == "ui-api" && parts[4] == "list-info"
	return captured && r.Method == http.MethodGet && r.URL.RawQuery == "" && !r.URL.ForceQuery &&
		r.URL.EscapedPath() == "/"+strings.Join(parts, "/")
}

func historicalRecordWriteRoute(r *http.Request, parts []string, version string) bool {
	if capturedRESTMajor(version) == 0 || len(parts) < 4 {
		return false
	}
	switch parts[3] {
	case "sobjects":
		return len(parts) == 5 && r.Method == http.MethodPost
	case "composite":
		return len(parts) == 4 && r.Method == http.MethodPost
	case "ui-api":
		return len(parts) == 5 && parts[4] == "records" && r.Method == http.MethodPost
	case "jobs":
		return len(parts) >= 5 && parts[4] == "ingest" && ((len(parts) == 5 && r.Method == http.MethodPost) || (len(parts) == 6 && (r.Method == http.MethodGet || r.Method == http.MethodPatch)))
	}
	return false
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

// The direct limits and Composite captures span API 50–68. PATCH of a
// collection: save_ends_values/rest-org.tsv (apextest) and
// testdata/conformance/request_values_routes/org.tsv "collection update".
func capturedCompositeLimitsRequest(r *http.Request, version string) bool {
	if capturedRESTMajor(version) == 0 {
		return false
	}
	base := "/services/data/" + version
	path := strings.TrimSuffix(r.URL.EscapedPath(), "/")
	// NATIVE testdata/conformance/collection_versions/org.tsv 50.0 59.0 62.0 68.0.
	object, typed := strings.CutPrefix(path, base+"/composite/sobjects/")
	switch {
	case r.Method == http.MethodDelete:
		return path == base+"/composite/sobjects"
	case typed && !strings.Contains(object, "/"):
		return object != "" && (r.Method == http.MethodGet || r.Method == http.MethodPost)
	}
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		return false
	}
	switch path {
	case base + "/composite":
		return bodylessGET(r) || r.Method == http.MethodPost
	case base + "/composite/batch", base + "/composite/graph":
		return r.Method == http.MethodPost
	case base + "/composite/sobjects":
		return r.Method == http.MethodPost || r.Method == http.MethodPatch
	case base + "/limits":
		return bodylessGET(r)
	}
	// NATIVE testdata/conformance/request_values_routes/org.tsv "tree" and
	// "collection upsert", 50.0 62.0 67.0 68.0.
	if object, ok := strings.CutPrefix(path, base+"/composite/tree/"); ok {
		return r.Method == http.MethodPost && object != "" && !strings.Contains(object, "/")
	}
	object, key, _ := strings.Cut(object, "/")
	return r.Method == http.MethodPatch && object != "" && key != "" && !strings.Contains(key, "/")
}

func signedInDataRoute(r *http.Request, parts []string) bool {
	if r.Method != http.MethodGet || len(parts) < 4 || parts[1] != "data" {
		return false
	}
	switch parts[3] {
	case "sobjects":
		return len(parts) == 4 || len(parts) == 6 && parts[5] == "describe"
	case "query", "queryAll", "search":
		return len(parts) == 4
	}
	return false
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

// The native record captures cover these transports at every API from
// 50.0 through 68.0. Discovery and other resources have their own windows.
func capturedRecordWriteRoute(method, requested string, parts []string) bool {
	if capturedRESTMajor(requested) == 0 {
		return false
	}
	if parts[1] == "Soap" {
		return len(parts) == 4 && parts[2] == "u" && method == http.MethodPost && !strings.HasPrefix(requested, "v")
	}
	if parts[1] != "data" || len(parts) < 4 || !strings.HasPrefix(requested, "v") {
		return false
	}
	switch parts[3] {
	case "sobjects":
		if method == http.MethodPost {
			return len(parts) == 5
		}
		if method == http.MethodGet || method == http.MethodDelete {
			// NATIVE testdata/conformance/collection_versions/org.tsv "get single" and
			// "delete single" 50.0 59.0 62.0 68.0.
			return len(parts) == 6 && storage.ValidateID(storage.ID(parts[5])) == nil
		}
		return method == http.MethodPatch && (len(parts) == 7 || len(parts) == 6 && storage.ValidateID(storage.ID(parts[5])) == nil)
	case "ui-api":
		return method == http.MethodPost && len(parts) == 5 && parts[4] == "records"
	case "composite":
		return method == http.MethodPost && len(parts) == 4
	}
	return false
}

func resolveRequestAPIVersion(method, requested string, parts []string) (string, error) {
	if capturedRecordWriteRoute(method, requested, parts) {
		return storage.NormalizeRESTAPIVersion(requested), nil
	}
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

func isRESTUserLookup(method string, parts []string) bool {
	return method == http.MethodGet && len(parts) == 6 && parts[0] == "services" && parts[1] == "data" &&
		parts[3] == "sobjects" && parts[4] == "User" &&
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
