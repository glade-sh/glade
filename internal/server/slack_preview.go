package server

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io"
	"mime"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/slacklocal"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const (
	slackSessionCookie = "glade_slack_preview"
	slackSessionLimit  = 64
	slackSessionTTL    = time.Hour
	slackRequestLimit  = 64 << 10
)

//go:embed slack_preview.html
var slackPreviewHTML string

//go:embed slack_preview.js
var slackPreviewJS string

//go:embed slack_preview.css
var slackPreviewCSS string

var slackPreviewTemplate = template.Must(template.New("slack-preview").Parse(slackPreviewHTML))

type slackSessionKey struct {
	browser string
	app     string
	user    storage.ID
}

type slackSessionEntry struct {
	session slacklocal.Session
	used    time.Time
}

type slackPreviewApp struct {
	Name             string                  `json:"name"`
	Description      string                  `json:"description,omitempty"`
	Commands         []slackPreviewOperation `json:"commands"`
	GlobalShortcuts  []slackPreviewOperation `json:"globalShortcuts"`
	MessageShortcuts []slackPreviewOperation `json:"messageShortcuts"`
	HasHome          bool                    `json:"hasHome"`
}

type slackPreviewOperation struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

func (s *Server) handleSlackPreview(w http.ResponseWriter, r *http.Request, parts []string) {
	if !directLoopbackRequest(r) {
		http.Error(w, "Slack preview requires a loopback connection", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w, http.MethodGet)
		return
	}
	setDevNoStore(w)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if len(parts) == 0 {
		version, err := s.advertisedRESTAPIVersion()
		if err != nil {
			writeSalesforceError(w, errUnsupportedFeature, err.Error())
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		_ = slackPreviewTemplate.Execute(w, "/services/data/v"+version+"/glade/slack")
		return
	}
	if len(parts) == 1 {
		switch parts[0] {
		case "preview.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = io.WriteString(w, slackPreviewJS)
			return
		case "preview.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = io.WriteString(w, slackPreviewCSS)
			return
		}
	}
	writeSalesforceError(w, errUnknownEndpoint)
}

func (s *Server) handleSlackPreviewAPI(w http.ResponseWriter, r *http.Request, parts []string) {
	if !directLoopbackRequest(r) {
		http.Error(w, "Slack preview requires a loopback connection", http.StatusForbidden)
		return
	}
	setDevNoStore(w)
	if len(parts) > 1 {
		writeSalesforceError(w, errUnknownGLADE)
		return
	}
	if r.Method != http.MethodGet && (len(parts) == 0 || r.Method != http.MethodPost) {
		if len(parts) == 0 {
			writeMethodNotAllowed(w, http.MethodGet)
		} else {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
		}
		return
	}
	if s.runtimeErr != nil {
		writeSalesforceError(w, errUnsupportedFeature, "Slack preview runtime setup failed: "+s.runtimeErr.Error())
		return
	}
	apps := []slacklocal.App{}
	if s.runtime != nil {
		apps = s.runtime.LocalSlackApps()
	}
	if len(parts) == 0 {
		catalog := make([]slackPreviewApp, 0, len(apps))
		for _, app := range apps {
			_, hasHome := app.Events["app_home_opened"]
			catalog = append(catalog, slackPreviewApp{
				Name: app.QualifiedName(), Description: app.Description, HasHome: hasHome,
				Commands: slackPreviewOperations(app.Commands), GlobalShortcuts: slackPreviewOperations(app.GlobalShortcuts),
				MessageShortcuts: slackPreviewOperations(app.MessageShortcuts),
			})
		}
		writeJSON(w, http.StatusOK, catalog)
		return
	}
	for _, app := range apps {
		if strings.EqualFold(parts[0], app.QualifiedName()) {
			s.handleSlackPreviewApp(w, r, app.QualifiedName())
			return
		}
	}
	writeSalesforceError(w, errUnknownGLADE, "No local Slack app named "+parts[0])
}

func slackPreviewOperations(registered map[string]slacklocal.Registration) []slackPreviewOperation {
	operations := make([]slackPreviewOperation, 0, len(registered))
	for name, operation := range registered {
		operations = append(operations, slackPreviewOperation{Name: name, Title: operation.Title, Description: operation.Description})
	}
	sort.Slice(operations, func(i, j int) bool { return operations[i].Name < operations[j].Name })
	return operations
}

func (s *Server) handleSlackPreviewApp(w http.ResponseWriter, r *http.Request, appName string) {
	user := s.currentUser(r, "")
	key := slackSessionKey{browser: slackPreviewBrowser(r), app: appName, user: user.ID}
	now := time.Now()
	session := slacklocal.Session{Messages: []slacklocal.PreviewMessage{}}
	if entry, ok := s.slackSessions[key]; ok && now.Sub(entry.used) < slackSessionTTL {
		session = entry.session
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, session)
		return
	}
	if contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); contentType != "application/json" {
		writeSalesforceError(w, errMalformedRequest, "Slack preview interactions require application/json")
		return
	}
	if r.ContentLength > slackRequestLimit {
		writeRequestBodyTooLarge(w)
		return
	}
	var interaction slacklocal.Interaction
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, slackRequestLimit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&interaction); err != nil {
		if !writeRequestBodyLimitError(w, err) {
			writeSalesforceError(w, errMalformedJSON, err.Error())
		}
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err == nil || !writeRequestBodyLimitError(w, err) {
			writeSalesforceError(w, errMalformedJSON, "expected one Slack preview interaction")
		}
		return
	}
	caps := s.LimitCaps
	if caps == (vm.LimitCaps{}) && s.LimitProfile != "" {
		var ok bool
		caps, ok = vm.LimitCapsForProfile(s.LimitProfile)
		if !ok {
			writeSalesforceError(w, errMalformedQuery, "unsupported limit profile "+s.LimitProfile)
			return
		}
	}
	newBrowser := key.browser == ""
	if newBrowser {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			writeSalesforceError(w, errStoreFailure, "could not allocate a Slack preview session")
			return
		}
		key.browser = hex.EncodeToString(raw[:])
	}
	next := s.Org.Clone()
	machine := s.runtime.CloneRuntime(nil)
	machine.SetContext(r.Context())
	machine.SetOrg(&next)
	machine.SetCurrentUser(user)
	machine.SetSynchronousActionBoundary(true)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if caps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(caps)
	}
	call := s.newApexAction(machine)
	defer call.drainSubscribers()
	restore := call.stageMetadata(s.Source.Project.ListViewFiles)
	if err := machine.DispatchLocalSlack(&session, appName, interaction); err != nil {
		writeSalesforceError(w, errMalformedRequest, err.Error())
		return
	}
	if machine.HasPendingAsyncWork() && !machine.HasRejectedAsyncAction() {
		if err := machine.DrainAsync(&vm.Result{}); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	if machine.HasRejectedAsyncAction() {
		writeSalesforceError(w, errUnsupportedFeature, "this asynchronous Apex operation cannot be committed by the local Slack preview")
		return
	}
	restore()
	if !orgStateEqual(next, *s.Org) {
		if err := s.commitOrg(next); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	s.saveSlackPreviewSession(key, session, now)
	if newBrowser {
		http.SetCookie(w, &http.Cookie{
			Name: slackSessionCookie, Value: key.browser, Path: "/services/data/",
			HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode,
		})
	}
	writeJSON(w, http.StatusOK, session)
}

func slackPreviewBrowser(r *http.Request) string {
	cookie, err := r.Cookie(slackSessionCookie)
	if err != nil || len(cookie.Value) != 32 {
		return ""
	}
	if _, err := hex.DecodeString(cookie.Value); err != nil {
		return ""
	}
	return cookie.Value
}

func (s *Server) saveSlackPreviewSession(key slackSessionKey, session slacklocal.Session, now time.Time) {
	if s.slackSessions == nil {
		s.slackSessions = make(map[slackSessionKey]slackSessionEntry)
	}
	if _, exists := s.slackSessions[key]; !exists && len(s.slackSessions) >= slackSessionLimit {
		var oldestKey slackSessionKey
		oldest := now
		for candidate, entry := range s.slackSessions {
			if !entry.used.After(oldest) {
				oldestKey, oldest = candidate, entry.used
			}
		}
		delete(s.slackSessions, oldestKey)
	}
	s.slackSessions[key] = slackSessionEntry{session: session, used: now}
}
