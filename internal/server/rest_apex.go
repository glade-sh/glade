package server

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) handleOAuth(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) != 1 {
		writeSalesforceError(w, errUnknownEndpoint)
		return
	}
	switch parts[0] {
	case "userinfo":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		payload, err := s.userInfoPayload(r)
		if err != nil {
			writeSalesforceError(w, errUnknownEndpoint, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, payload)
	case "token":
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		payload, err := s.localTokenPayload(r)
		if err != nil {
			writeSalesforceError(w, errUnknownEndpoint, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, payload)
	case "revoke":
		if r.Method != http.MethodPost && r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
			return
		}
		if err := r.ParseForm(); err != nil || r.Form.Get("token") == "" || !revokeIssuedToken(s, r.Form.Get("token")) {
			http.Error(w, "invalid or expired local token", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	case "introspect":
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, localOAuthUnsupportedMessage)
	case "authorize":
		if r.Method != http.MethodGet {
			writeMethodNotAllowed(w, http.MethodGet)
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, localOAuthUnsupportedMessage)
	default:
		writeSalesforceError(w, errUnknownEndpoint)
	}
}

type apexRestRoute struct {
	ClassName string
	File      string
	Mapping   string
	Method    typesys.MemberSymbol
	PrefixLen int
	Exact     bool
}

func (s *Server) handleApexRest(w http.ResponseWriter, r *http.Request) {
	if s.Index == nil {
		writeSalesforceError(w, errUnsupportedFeature, apexRestUnsupportedMessage+"; start the server with --project to load local Apex sources")
		return
	}
	route, resource, ok := s.apexRestRoute(r)
	if !resource {
		writeSalesforceError(w, errUnknownEndpoint, "No local @RestResource route matched "+r.URL.EscapedPath())
		return
	}
	if !ok {
		writeSalesforceError(w, errMethodNotAllowed, "HTTP method "+r.Method+" has no @"+apexRestVerbAnnotation(r.Method)+" method on @RestResource "+route.ClassName)
		return
	}
	if !route.MethodStaticNoArgs() {
		writeSalesforceError(w, errUnsupportedFeature, "Apex REST method "+route.ClassName+"."+route.Method.Name+" must be static and take no parameters in the local server")
		return
	}
	if rejectOversizeRequestBody(w, r) {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes))
	if err != nil {
		if writeRequestBodyLimitError(w, err) {
			return
		}
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return
	}
	if s.runtimeErr != nil {
		writeSalesforceError(w, errUnsupportedFeature, "Apex REST runtime setup failed: "+s.runtimeErr.Error())
		return
	}
	machine := vm.New(nil)
	if s.runtime != nil {
		machine = s.runtime.CloneRuntime(nil)
	}
	visualforce.SetVMRenderEnvironment(machine, s.Source.Project)
	defer visualforce.ClearVMRenderEnvironment(machine)
	// Stage DML until the request succeeds and the backing store accepts it.
	workingOrg := s.Org.CloneCopyOnWrite()
	machine.SetOrg(&workingOrg)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if strings.TrimSpace(s.LimitProfile) != "" {
		caps, ok := vm.LimitCapsForProfile(s.LimitProfile)
		if !ok {
			writeSalesforceError(w, errMalformedQuery, "unsupported limit profile "+s.LimitProfile)
			return
		}
		machine.SetLimitCaps(caps)
	}
	if s.LimitCaps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(s.LimitCaps)
	}
	machine.SetCurrentUser(s.currentUser(r, ""))
	machine.SetRequestAccess(true)
	machine.SetServerBaseURL(requestBaseURL(r))
	if s.runtime == nil {
		if err := apextest.RegisterProjectRuntimeForRequest(machine, *s.Index); err != nil {
			writeSalesforceError(w, errUnsupportedFeature, "Apex REST runtime setup failed: "+err.Error())
			return
		}
	}
	if !route.Exact {
		if _, err := url.QueryUnescape(r.URL.RawQuery); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	request := apexRestRequestValue(r, body, route.Mapping)
	response := vm.NewRestResponseValue()
	if err := machine.SetRestContext(request, response); err != nil {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
		return
	}
	machine.EnableDeferredFutures()
	action := s.beginApexAction(machine, s.Source.Project.ListViewFiles)
	returnValue, err := machine.CallStatic(route.ClassName+"."+route.Method.Name, nil)
	if commitErr := action.finish(err != nil); commitErr != nil {
		writeSalesforceError(w, errStoreFailure, commitErr.Error())
		return
	}
	if err != nil {
		logPermissionHint(machine, err)
		var fault *vm.RuntimeError
		if errors.As(err, &fault) && fault.PlatformFault {
			writeJSON(w, http.StatusInternalServerError, []salesforceError{{ErrorCode: "UNKNOWN_EXCEPTION", Message: fault.ExceptionMessage()}})
			return
		}
		if fault != nil && fault.CharEscapeFault() {
			writeJSON(w, http.StatusInternalServerError, []salesforceError{{ErrorCode: "APEX_ERROR", Message: fault.Error() + "\n\n" + fault.ApexStackTraceString()}})
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, apexRestExecutionError(route, err))
		return
	}
	if err := action.commit(s.persistApexCallOrg); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	s.writeApexRestResponse(w, machine.RestResponse(), returnValue, strings.EqualFold(route.Method.Type, "void"))
	action.drain()
}

type apexAction struct {
	server  *Server
	machine *vm.VM
	result  *vm.Result
	finish  func(bool) error
}

// Stage project views for this call. A broken page resource must not
// prevent an independent Apex call from using the stored views.
func (action *apexAction) stageMetadata(views []string) func() {
	s, org := action.server, action.machine.Org
	restore, err := s.projectViews.Stage(org, views)
	if err != nil {
		restore = func() {}
	}
	return func() {
		restore()
		// SetOrg creates empty schemas for change-event triggers.
		// Keep stored definitions and any actual event records.
		for name, object := range org.Objects {
			if _, stored := s.Org.Objects[name]; !stored && len(object.Records) == 0 && storage.IsChangeEventObject(object.Definition) {
				storage.DeleteObject(org, name)
			}
		}
	}
}

func (s *Server) newApexAction(machine *vm.VM) *apexAction {
	if s.Store != nil && machine.Org != s.Org {
		machine.SetSubscriberSave(func(writes *storage.IsolationJournal) (bool, error) {
			next := s.Org.CloneCopyOnWrite()
			if !writes.ApplyIndependent(&next) {
				return false, nil
			}
			err := s.commitApexCall(next, s.persistApexCallOrgWithRetry)
			if err != nil {
				log.Printf("Apex subscriber save: %v", err)
			}
			return true, err
		})
	}
	return &apexAction{server: s, machine: machine}
}

// On failure only work committed by independent subscribers survives.
func (s *Server) beginApexAction(machine *vm.VM, views []string) *apexAction {
	action := s.newApexAction(machine)
	restore := action.stageMetadata(views)
	finish := machine.BeginAction()
	action.finish = func(failed bool) error {
		retained, err := finish(failed)
		restore()
		if err != nil || !retained {
			return err
		}
		if err := action.commit(s.persistApexCallOrgWithRetry); err != nil {
			return err
		}
		action.drain()
		return nil
	}
	return action
}

func (action *apexAction) commit(persist func(storage.OrgState) error) error {
	err := action.server.commitApexCall(*action.machine.Org, persist)
	if err != nil {
		action.drainSubscribers()
	}
	return err
}

// A grouped action may discard the publisher. Run only submissions
// with an independent commit, starting from the latest saved records.
func (action *apexAction) drainSubscribers() {
	if action.machine.RestoreSubscriberJobs() {
		action.drain()
	}
}

func (s *Server) commitApexCall(org storage.OrgState, persist func(storage.OrgState) error) error {
	if orgStateEqual(org, *s.Org) {
		// Publish runtime-only state such as the org cache without a disk write.
		s.installOrg(org)
		return nil
	}
	return s.commitOrgWithPersistence(org, persist)
}

func (action *apexAction) stageCallbackMetadata() func() {
	action.machine.EnsureChangeEventObjects(action.machine.Org)
	return action.stageMetadata(action.server.Source.Project.ListViewFiles)
}

func (action *apexAction) drain() {
	s, machine := action.server, action.machine
	if !machine.HasPendingAsyncWork() {
		return
	}
	// The VM updates jobs in place. Each callback starts from a detached
	// copy of the last successful commit, including after a rejected save.
	workingOrg := machine.Org
	workingOrg.Replace(s.Org.CloneCopyOnWrite())
	restore := action.stageCallbackMetadata()
	err := machine.DrainAndPersistAsyncResult(action.result, func() error {
		restore()
		err := s.commitOrgWithPersistence(*workingOrg, s.persistApexCallOrgWithRetry)
		workingOrg.Replace(s.Org.CloneCopyOnWrite())
		restore = action.stageCallbackMetadata()
		return err
	})
	restore()
	if err != nil {
		log.Printf("Apex post-commit drain: %v", err)
	}
}

func (s *Server) persistApexCallOrgWithRetry(org storage.OrgState) error {
	err := s.persistApexCallOrg(org)
	if err != nil && !errors.Is(err, storage.ErrSQLiteWriteConflict) && !errors.Is(err, storage.ErrSQLiteSnapshotStale) {
		return s.persistApexCallOrg(org)
	}
	return err
}

func (s *Server) persistApexCallOrg(org storage.OrgState) error {
	if store, ok := s.Store.(*storage.SQLiteStore); ok {
		err := store.SaveDeltaWithUnsaved(*s.Org, org, s.unsavedRecords)
		if errors.Is(err, storage.ErrSQLiteWriteConflict) {
			// Report the current failure without replaying Apex. Let later
			// requests allocate from the live counters and occupied slots.
			before := s.Org.IDSequences
			err = errors.Join(err, store.RefreshConflictingIDSequences(s.Org, org))
			for name, sequence := range s.Org.IDSequences {
				if sequence > before[name] {
					if s.repairedSequences == nil {
						s.repairedSequences = make(map[string]uint64)
					}
					s.repairedSequences[name] = sequence
				}
			}
		} else if err == nil {
			// SaveDelta writes only counters that advanced since its baseline.
			for name, repaired := range s.repairedSequences {
				if org.IDSequences[name] > s.Org.IDSequences[name] && org.IDSequences[name] >= repaired {
					delete(s.repairedSequences, name)
				}
			}
		}
		return s.foreignCommitError(err)
	}
	return s.persistOrg(org)
}

func apexRestExecutionError(route apexRestRoute, err error) string {
	message := "Apex REST execution failed in " + route.ClassName + "." + route.Method.Name
	if loc := methodLocation(route.File, route.Method.Range.Start.Line, route.Method.Range.Start.Column); loc != "" {
		message += " (" + loc + ")"
	}
	message += ": " + err.Error()
	var runtimeErr *vm.RuntimeError
	if errors.As(err, &runtimeErr) && len(runtimeErr.Stack) > 0 {
		frame := runtimeErr.Stack[0]
		frameLabel := frame.Symbol
		if frameLabel == "" {
			frameLabel = route.ClassName + "." + route.Method.Name
		}
		if loc := methodLocation(frame.File, frame.Line, frame.Column); loc != "" {
			message += "; at " + frameLabel + " (" + loc + ")"
		} else if frameLabel != "" {
			message += "; at " + frameLabel
		}
		if stack := apexRestStackSummary(runtimeErr.Stack); stack != "" {
			message += "; VM stack: " + stack
		}
	}
	return message
}

func apexRestStackSummary(stack []vm.StackFrame) string {
	frames := make([]string, 0, len(stack))
	for _, frame := range stack {
		label := frame.Symbol
		if label == "" {
			label = "<statement>"
		}
		if loc := methodLocation(frame.File, frame.Line, frame.Column); loc != "" {
			label += " (" + loc + ")"
		}
		frames = append(frames, label)
	}
	return strings.Join(frames, " <- ")
}

func methodLocation(file string, line, column int) string {
	if file == "" && line <= 0 {
		return ""
	}
	if file == "" {
		return fmt.Sprintf("line %d:%d", line, column)
	}
	if line <= 0 {
		return file
	}
	return fmt.Sprintf("%s:%d:%d", file, line, column)
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded != "" {
		if forwardedScheme := strings.ToLower(strings.TrimSpace(strings.Split(forwarded, ",")[0])); forwardedScheme == "http" || forwardedScheme == "https" {
			scheme = forwardedScheme
		}
	}
	host := r.Host
	if forwardedHost := r.Header.Get("X-Forwarded-Host"); forwardedHost != "" {
		host = strings.TrimSpace(strings.Split(forwardedHost, ",")[0])
	}
	if host == "" && r.URL != nil {
		host = r.URL.Host
	}
	if scheme == "" || host == "" {
		return ""
	}
	return scheme + "://" + host
}

func (r apexRestRoute) MethodStaticNoArgs() bool {
	return hasServerModifier(r.Method.Modifiers, "static") && len(r.Method.Parameters) == 0
}

// apexRestRoute picks the most specific @RestResource urlMapping for the
// request path before looking at the HTTP verb, as Salesforce does (glade-dx
// INT-03): resource reports whether any mapping matched, and ok whether the
// chosen resource has a method for the verb. A matched resource without the
// verb answers 405 even when a less specific mapping has a handler.
func (s *Server) apexRestRoute(r *http.Request) (route apexRestRoute, resource, ok bool) {
	resourcePath := apexRestResourcePath(r.URL.Path)
	var best apexRestRoute
	var bestMembers []typesys.MemberSymbol
	for _, typ := range s.Index.Types {
		if typ.Kind != apexast.DeclarationClass {
			continue
		}
		mapping, ok := restResourceURLMapping(typ.Modifiers)
		if !ok {
			continue
		}
		prefixLen, exact, ok := apexRestMappingMatch(mapping, resourcePath)
		if !ok {
			continue
		}
		candidate := apexRestRoute{ClassName: typ.Name, File: typ.File, Mapping: mapping, PrefixLen: prefixLen, Exact: exact}
		if candidate.betterThan(best) {
			best, bestMembers = candidate, typ.Members
		}
	}
	if best.ClassName == "" {
		return best, false, false
	}
	best.Method, ok = restResourceMethod(bestMembers, apexRestVerbAnnotation(r.Method))
	return best, true, ok
}

func (r apexRestRoute) betterThan(other apexRestRoute) bool {
	if other.ClassName == "" {
		return true
	}
	if r.Exact != other.Exact {
		return r.Exact
	}
	if r.PrefixLen != other.PrefixLen {
		return r.PrefixLen > other.PrefixLen
	}
	return r.ClassName < other.ClassName
}

func restResourceMethod(members []typesys.MemberSymbol, annotation string) (typesys.MemberSymbol, bool) {
	for _, member := range members {
		if member.Kind == apexast.DeclarationMethod && hasServerModifier(member.Modifiers, annotation) {
			return member, true
		}
	}
	return typesys.MemberSymbol{}, false
}

func restResourceURLMapping(modifiers []string) (string, bool) {
	for _, modifier := range modifiers {
		normalized := strings.TrimSpace(modifier)
		if !strings.HasPrefix(strings.ToLower(normalized), "@restresource") {
			continue
		}
		open := strings.IndexByte(normalized, '(')
		close := strings.LastIndexByte(normalized, ')')
		if open < 0 || close <= open {
			return "", false
		}
		args := normalized[open+1 : close]
		for _, part := range strings.Split(args, ",") {
			name, value, ok := strings.Cut(part, "=")
			if !ok || !strings.EqualFold(strings.TrimSpace(name), "urlMapping") {
				continue
			}
			mapping := strings.TrimSpace(value)
			mapping = strings.Trim(mapping, `"'`)
			if mapping == "" {
				return "", false
			}
			if !strings.HasPrefix(mapping, "/") {
				mapping = "/" + mapping
			}
			return mapping, true
		}
	}
	return "", false
}

func apexRestMappingMatch(mapping, path string) (int, bool, bool) {
	mapping = strings.TrimSpace(mapping)
	if mapping == "" {
		return 0, false, false
	}
	if !strings.HasPrefix(mapping, "/") {
		mapping = "/" + mapping
	}
	if strings.HasSuffix(mapping, "*") {
		prefix := strings.TrimSuffix(mapping, "*")
		return len(prefix), false, strings.HasSuffix(prefix, "/") && strings.HasPrefix(path, prefix)
	}
	return len(mapping), true, path == mapping || strings.TrimRight(path, "/") == strings.TrimRight(mapping, "/")
}

func apexRestVerbAnnotation(method string) string {
	switch method {
	case http.MethodGet:
		return "HttpGet"
	case http.MethodPost:
		return "HttpPost"
	case http.MethodPatch:
		return "HttpPatch"
	case http.MethodPut:
		return "HttpPut"
	case http.MethodDelete:
		return "HttpDelete"
	default:
		return ""
	}
}

const apexRestServicePrefix = "/services/apexrest"

func apexRestResourcePath(path string) string {
	path = strings.TrimPrefix(path, apexRestServicePrefix)
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}

func apexRestRequestValue(r *http.Request, body []byte, routePath string) vm.Value {
	request := vm.NewRestRequestValue()
	resourcePath := apexRestResourcePath(r.URL.Path)
	requestURI := r.URL.RequestURI()
	if strings.HasSuffix(routePath, "*") {
		// Skip the decoded service prefix without unescaping the resource path.
		escaped := r.URL.EscapedPath()
		if strings.HasPrefix(r.URL.Path, apexRestServicePrefix) {
			for range len(apexRestServicePrefix) {
				if escaped[0] == '%' {
					escaped = escaped[2:]
				}
				escaped = escaped[1:]
			}
		}
		requestURI = "/" + strings.TrimPrefix(escaped, "/")
		resourcePath = apexRestServicePrefix + routePath
	}
	request.Fields["requestURI"] = vm.String(requestURI)
	request.Fields["resourcePath"] = vm.String(resourcePath)
	request.Fields["httpMethod"] = vm.String(r.Method)
	request.Fields["remoteAddress"] = vm.String(r.RemoteAddr)
	request.Fields["headers"] = vm.NewStringMapValue(requestHeaders(r))
	request.Fields["params"] = vm.NewStringMapValue(queryParams(r.URL.Query()))
	request.Fields["requestBody"] = vm.NewBlobValue(string(body))
	return request
}

func requestHeaders(r *http.Request) map[string]string {
	out := make(map[string]string, len(r.Header))
	for name, values := range r.Header {
		out[strings.ToLower(name)] = strings.Join(values, ",")
	}
	return out
}

func queryParams(values url.Values) map[string]string {
	out := make(map[string]string, len(values))
	for name := range values {
		out[name] = values.Get(name)
	}
	return out
}

func (s *Server) writeApexRestResponse(w http.ResponseWriter, response, returnValue vm.Value, returnVoid bool) {
	status := http.StatusOK
	if value, ok := response.Fields["statusCode"]; ok && value.Kind == vm.ValueInt && value.Int >= 100 && value.Int <= 599 {
		status = int(value.Int)
	}
	if headers, ok := response.Fields["headers"]; ok {
		for name, value := range vm.StringMapEntries(headers) {
			w.Header().Set(name, value)
		}
	}
	body := response.Fields["responseBody"]
	if body.Kind != "" && body.Kind != vm.ValueNull {
		raw, contentType := apexRestRawBody(body)
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		} else if w.Header().Get("Content-Type") == "" {
			w.Header().Del("Content-Type")
		}
		w.WriteHeader(status)
		_, _ = w.Write(raw)
		return
	}
	if returnVoid || returnValue.Kind == vm.ValueNull || returnValue.Kind == "" {
		w.WriteHeader(status)
		return
	}
	payload := s.apexRestJSONValue(returnValue)
	writeJSON(w, status, payload)
}

func apexRestRawBody(value vm.Value) ([]byte, string) {
	switch {
	case value.Kind == vm.ValueString:
		return []byte(value.Text), "text/plain"
	case value.Kind == vm.ValueObject && value.Type == "Blob":
		if raw, ok := value.Fields["value"]; ok && raw.Kind == vm.ValueString {
			return []byte(raw.Text), ""
		}
	}
	return []byte(value.String()), "text/plain"
}

func (s *Server) apexRestJSONValue(value vm.Value) any {
	switch value.Kind {
	case vm.ValueNull:
		return nil
	case vm.ValueInt:
		return value.Int
	case vm.ValueDecimal:
		return value.Decimal
	case vm.ValueBool:
		return value.Bool
	case vm.ValueString:
		return value.Text
	case vm.ValueList:
		out := make([]any, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			out = append(out, s.apexRestJSONValue(item))
		}
		return out
	case vm.ValueSet:
		out := make([]any, 0, len(value.Coll.GetSet()))
		for _, item := range value.Coll.GetSet() {
			out = append(out, s.apexRestJSONValue(item))
		}
		return out
	case vm.ValueMap:
		out := map[string]any{}
		for key, item := range vm.StringValueMapEntries(value) {
			out[key] = s.apexRestJSONValue(item)
		}
		return out
	case vm.ValueObject:
		if value.Type == "Blob" {
			if raw, ok := value.Fields["value"]; ok {
				return raw.String()
			}
			return ""
		}
		out := map[string]any{}
		if _, ok := s.Org.Objects[value.Type]; ok {
			out["attributes"] = map[string]any{"type": value.Type}
		}
		for name, field := range value.Fields {
			out[name] = s.apexRestJSONValue(field)
		}
		return out
	default:
		return value.String()
	}
}
