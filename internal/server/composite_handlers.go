package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func requireWellFormedJSONBody(w http.ResponseWriter, r *http.Request) bool {
	var body any
	return decodeCompositeJSONBody(w, r, &body)
}

func decodeCompositeJSONBody(w http.ResponseWriter, r *http.Request, dest any) bool {
	if rejectOversizeRequestBody(w, r) {
		return false
	}
	if err := decodeRESTJSONDocument(r, r.Body, dest); err != nil {
		if writeRequestBodyLimitError(w, err) {
			return false
		}
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return false
	}
	return true
}

type compositeSubrequestEnvelope struct {
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	ReferenceID string            `json:"referenceId"`
	Body        json.RawMessage   `json:"body,omitempty"`
	HTTPHeaders map[string]string `json:"httpHeaders,omitempty"`
}

type compositeRequestEnvelope struct {
	AllOrNone        bool                          `json:"allOrNone"`
	CompositeRequest []compositeSubrequestEnvelope `json:"compositeRequest"`
}

type compositeBatchEnvelope struct {
	BatchRequests []compositeSubrequestEnvelope `json:"batchRequests"`
	HaltOnError   bool                          `json:"haltOnError"`
}

func requireCompositeRequestEnvelope(w http.ResponseWriter, r *http.Request) bool {
	_, ok := decodeCompositeRequestEnvelope(w, r)
	return ok
}

func decodeCompositeRequestEnvelope(w http.ResponseWriter, r *http.Request) (compositeRequestEnvelope, bool) {
	var body struct {
		AllOrNone        bool                           `json:"allOrNone"`
		CompositeRequest *[]compositeSubrequestEnvelope `json:"compositeRequest"`
	}
	if !decodeCompositeJSONBody(w, r, &body) {
		return compositeRequestEnvelope{}, false
	}
	if body.CompositeRequest == nil || len(*body.CompositeRequest) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "compositeRequest is required and must contain at least one subrequest")
		return compositeRequestEnvelope{}, false
	}
	if !validateCompositeSubrequests(w, *body.CompositeRequest, "compositeRequest", true) {
		return compositeRequestEnvelope{}, false
	}
	return compositeRequestEnvelope{AllOrNone: body.AllOrNone, CompositeRequest: *body.CompositeRequest}, true
}

func requireCompositeBatchEnvelope(w http.ResponseWriter, r *http.Request) bool {
	_, ok := decodeCompositeBatchEnvelope(w, r)
	return ok
}

func decodeCompositeBatchEnvelope(w http.ResponseWriter, r *http.Request) (compositeBatchEnvelope, bool) {
	var body struct {
		BatchRequests *[]compositeSubrequestEnvelope `json:"batchRequests"`
		HaltOnError   bool                           `json:"haltOnError"`
	}
	if !decodeCompositeJSONBody(w, r, &body) {
		return compositeBatchEnvelope{}, false
	}
	if body.BatchRequests == nil || len(*body.BatchRequests) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "batchRequests is required and must contain at least one subrequest")
		return compositeBatchEnvelope{}, false
	}
	if len(*body.BatchRequests) > 25 {
		writeSalesforceError(w, errRequestLimitExceeded, "batchRequests cannot contain more than 25 subrequests")
		return compositeBatchEnvelope{}, false
	}
	if !validateCompositeSubrequests(w, *body.BatchRequests, "batchRequests", false) {
		return compositeBatchEnvelope{}, false
	}
	return compositeBatchEnvelope{BatchRequests: *body.BatchRequests, HaltOnError: body.HaltOnError}, true
}

func requireCompositeTreeEnvelope(w http.ResponseWriter, r *http.Request) bool {
	var body struct {
		Records *[]map[string]json.RawMessage `json:"records"`
	}
	if !decodeCompositeJSONBody(w, r, &body) {
		return false
	}
	if body.Records == nil || len(*body.Records) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "records is required and must contain at least one tree record")
		return false
	}
	for i, record := range *body.Records {
		attrsRaw, ok := record["attributes"]
		if !ok {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.referenceId is required", i))
			return false
		}
		var attrs struct {
			ReferenceID string `json:"referenceId"`
		}
		if err := json.Unmarshal(attrsRaw, &attrs); err != nil {
			writeSalesforceError(w, errMalformedJSON, "attributes must be a JSON object")
			return false
		}
		if strings.TrimSpace(attrs.ReferenceID) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.referenceId is required", i))
			return false
		}
	}
	return true
}

func requireCompositeGraphEnvelope(w http.ResponseWriter, r *http.Request) bool {
	var body struct {
		Graphs *[]struct {
			GraphID          string                         `json:"graphId"`
			CompositeRequest *[]compositeSubrequestEnvelope `json:"compositeRequest"`
		} `json:"graphs"`
	}
	if !decodeCompositeJSONBody(w, r, &body) {
		return false
	}
	if body.Graphs == nil || len(*body.Graphs) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "graphs is required and must contain at least one graph")
		return false
	}
	for i, graph := range *body.Graphs {
		if strings.TrimSpace(graph.GraphID) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("graphs[%d].graphId is required", i))
			return false
		}
		if graph.CompositeRequest == nil || len(*graph.CompositeRequest) == 0 {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("graphs[%d].compositeRequest is required and must contain at least one subrequest", i))
			return false
		}
		if !validateCompositeSubrequests(w, *graph.CompositeRequest, fmt.Sprintf("graphs[%d].compositeRequest", i), true) {
			return false
		}
	}
	return true
}

func validateCompositeSubrequests(w http.ResponseWriter, requests []compositeSubrequestEnvelope, field string, requireReferenceID bool) bool {
	for i, request := range requests {
		prefix := fmt.Sprintf("%s[%d]", field, i)
		if strings.TrimSpace(request.Method) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, prefix+".method is required")
			return false
		}
		if strings.TrimSpace(request.URL) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, prefix+".url is required")
			return false
		}
		if requireReferenceID && strings.TrimSpace(request.ReferenceID) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, prefix+".referenceId is required")
			return false
		}
	}
	return true
}

func methodAllowed(r *http.Request, allowed ...string) bool {
	for _, method := range allowed {
		if r.Method == method {
			return true
		}
	}
	return false
}

func hasServerModifier(modifiers []string, expected string) bool {
	for _, modifier := range modifiers {
		normalized := strings.TrimPrefix(strings.TrimSpace(modifier), "@")
		if idx := strings.IndexByte(normalized, '('); idx >= 0 {
			normalized = normalized[:idx]
		}
		if strings.EqualFold(normalized, expected) {
			return true
		}
	}
	return false
}

type anonymousRoute int

const (
	anonymousTooling anonymousRoute = iota
	legacyAnonymousSOAP
	nativeAnonymousSOAP
	debugAnonymousSOAP
)

func (s *Server) handleExecuteAnonymous(w http.ResponseWriter, r *http.Request, apiVersion string, route anonymousRoute, debugOnly bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
		return
	}
	if route == anonymousTooling && toolingAnonymousQueryPOST(r, apiVersion) {
		w.Header().Set("Allow", "HEAD,GET")
		writeSalesforceError(w, errMethodNotAllowed, "HTTP Method 'POST' not allowed. Allowed are HEAD,GET")
		return
	}
	toolingGET := route == anonymousTooling && toolingExecuteAnonymousGETWindow(r, apiVersion)
	legacyToolingGET := toolingGET && capturedRESTMajor(apiVersion) < 60
	capturedToolingGET := toolingGET && capturedRESTMajor(apiVersion) != 0
	writeResult := func(payload map[string]any) {
		if !capturedToolingGET {
			writeJSON(w, http.StatusOK, payload)
			return
		}
		// Keep Glade debug output when the execution has log messages.
		if payload["logs"] == "" {
			delete(payload, "logs")
		}
		writeJSONContentType(w, http.StatusOK, "application/json;charset=UTF-8", payload)
	}
	if toolingGET {
		w.Header().Set("Cache-Control", "no-cache,must-revalidate,max-age=0,no-store,private")
	}
	source := r.URL.Query().Get("anonymousBody")
	if source == "" && r.Method == http.MethodPost {
		if rejectOversizeRequestBody(w, r) {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes)
		var err error
		source, err = executeAnonymousBodySource(r)
		if err != nil {
			if writeRequestBodyLimitError(w, err) {
				return
			}
			writeResult(executeAnonymousFailure(false, err.Error(), nil))
			return
		}
	}
	if source == "" {
		problem := "anonymousBody is required"
		if capturedToolingGET {
			problem = "Unexpected token '<EOF>'."
		}
		writeResult(executeAnonymousFailure(false, problem, nil))
		return
	}
	// REST and SOAP routing have already admitted the endpoint version.
	// Tooling GET and native SOAP use their own source windows.
	apiVersion = storage.NormalizeRESTAPIVersion(apiVersion)
	nativeSOAP := route == nativeAnonymousSOAP || route == debugAnonymousSOAP
	soapWindow := route != anonymousTooling && nativeExecuteAnonymousVersion(apiVersion)
	if !toolingGET && !soapWindow {
		var err error
		apiVersion, err = apexversion.ResolveSource(apiVersion)
		if err != nil {
			writeResult(executeAnonymousFailure(false, err.Error(), nil))
			return
		}
	}
	index := s.anonymousIndex()
	// The endpoint keeps its own number for the response and the log. The body
	// runs as every other source does, at the floor when its version is below.
	sourceVersion := apexversion.Execution(apiVersion)
	index.Project.SourceAPIVersion = sourceVersion
	prepared, err := apextest.PrepareToolingAnonymousSource(source, index)
	if err != nil {
		failure := executeAnonymousFailure(false, err.Error(), nil)
		var declarationError *apextest.AnonymousDeclarationCompileError
		var analysisError *apextest.AnonymousDeclarationAnalysisError
		switch {
		case errors.As(err, &declarationError):
			failure["compileProblem"] = declarationError.Problem
			failure["line"] = declarationError.Position.Line
			failure["column"] = declarationError.Position.Column
		case errors.As(err, &analysisError):
			failure = executeAnonymousDiagnosticFailure(analysisError.Diagnostic, true)
		}
		writeResult(failure)
		return
	}
	defer prepared.Close()
	submittedSource := source
	source = prepared.Body
	index = apextest.MergeAnonymousIndex(index, prepared.Index)
	currentUser := s.currentUser(r, "")
	probe := vm.New(nil)
	probe.Org = new(s.Org.CloneObjectsShallow(0))
	probe.SetCurrentUser(currentUser)
	communityCaseDeleteDenied := false
	if userString(currentUser, "UserType", "") == "CspLitePortal" && strings.Contains(strings.ToLower(source), "delete") {
		communityCaseDeleteDenied = probe.AnonymousCommunityCaseDeleteCompileDenied(sourceVersion)
	}
	// Native SOAP captures include custom-field constructor visibility.
	// Tooling GET captures exercise the Developer Contact preference fields.
	visibleIndex := index
	if (apiVersion == "62.0" || apiVersion == "67.0") && (nativeSOAP || toolingGET) {
		hidden := probe.AnonymousPolicyHiddenFields(apiVersion, source)
		for object := range hidden {
			if !strings.EqualFold(object, "Contact") && !(nativeSOAP && strings.HasSuffix(strings.ToLower(object), "__c")) {
				delete(hidden, object)
			}
		}
		visibleIndex = sema.WithoutAnonymousHiddenFields(index, hidden)
	}
	analysis := sema.AnalyzeAnonymousSavedAt(visibleIndex, source, sourceVersion, apiVersion, communityCaseDeleteDenied, probe.AnonymousConstructorFieldHidden)
	if len(analysis.Diagnostics) > 0 {
		first := analysis.Diagnostics[0]
		// The API 50 Tooling GET response starts the FIELDS query excerpt on its own line.
		if toolingGET && apiVersion == "50.0" && first.Code == "GLADESEMA_QUERY_CONTRACT" &&
			strings.Contains(first.NativeMessage, "\nERROR at Row:") &&
			strings.HasSuffix(first.NativeMessage, "The SOQL FIELDS function is not supported in this version of the API") {
			first.NativeMessage = "\n" + first.NativeMessage
		}
		writeResult(executeAnonymousDiagnosticFailure(first, analysis.ReceiverTriviaDiagnostic || first.HasNativeTokenRange))
		return
	}
	if toolingGET {
		if problem := s.savedClassValidity.CheckAnonymousDependentClass(s.Index, index, source); problem != nil &&
			(capturedToolingGET || problem.Code == "GLADESEMA009" && apexversion.AtLeast(apiVersion, 60)) {
			writeResult(executeAnonymousDiagnosticFailure(*problem, true))
			return
		}
	} else if nativeSOAP && apexversion.AtLeast(apiVersion, 62) && nativeExecuteAnonymousVersion(apiVersion) {
		if problem := apextest.CheckAnonymousDependentClass(index, source, nil); problem != nil {
			writeResult(executeAnonymousDiagnosticFailure(*problem, true))
			return
		}
	}
	approved := sema.ApprovedAnonymousPrefixStatements(index, source, sourceVersion)
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: sourceVersion, ApprovedPrefixStatements: approved})
	if err != nil {
		writeResult(executeAnonymousFailure(false, err.Error(), nil))
		return
	}
	if s.runtimeErr != nil {
		writeResult(executeAnonymousFailure(false, "project runtime setup failed: "+s.runtimeErr.Error(), nil))
		return
	}
	// Anonymous Apex runs against the project's classes in the org namespace,
	// as glade exec does (native: namespace_anonymous_owner rows).
	machine := vm.New(nil)
	if s.runtime != nil {
		machine = s.runtime.CloneRuntime(nil)
	} else if s.Index != nil {
		if err := apextest.RegisterProjectRuntimeForRequest(machine, *s.Index); err != nil {
			writeResult(executeAnonymousFailure(false, "project runtime setup failed: "+err.Error(), nil))
			return
		}
	}
	if len(prepared.Index.Types) > 0 {
		// Passive platform classes in the transient runtime are fallbacks.
		// Preserve definitions already registered by the project runtime.
		loadedClasses := make(map[string]bool)
		for name := range machine.ClassHeaderEntries() {
			loadedClasses[strings.ToLower(name)] = true
		}
		prepared.Runtime.Classes = slices.DeleteFunc(prepared.Runtime.Classes, func(class vm.Class) bool {
			return class.PlatformType && loadedClasses[strings.ToLower(class.Name)]
		})
		if err := prepared.RegisterRuntime(machine); err != nil {
			writeResult(executeAnonymousFailure(false, err.Error(), nil))
			return
		}
	}
	visualforce.SetVMRenderEnvironment(machine, s.Source.Project)
	defer visualforce.ClearVMRenderEnvironment(machine)
	var logTime time.Time
	if debugOnly {
		logTime = time.Now()
	}
	machine.SetTraceEnabled(route == debugAnonymousSOAP)
	machine.SetToolingExecuteAnonymous(true)
	machine.EnableDeferredFutures()
	machine.SetSOAPExecuteAnonymous(nativeSOAP)
	if sourceVersion != apiVersion {
		machine.AnonymousSavedAPIVersion = apiVersion
	}
	machine.OrderedGroupFields = toolingGET && apexversion.AtLeast(apiVersion, 51)
	next := s.Org.Clone()
	machine.SetOrg(&next)
	machine.SetCurrentNamespace(next.Namespace)
	machine.SetCurrentUser(currentUser)
	machine.SetRequestAccess(true)
	if s.LimitMode != "" {
		machine.SetLimitMode(s.LimitMode)
	}
	if strings.TrimSpace(s.LimitProfile) != "" {
		caps, ok := vm.LimitCapsForProfile(s.LimitProfile)
		if !ok {
			writeResult(executeAnonymousFailure(false, "unsupported limit profile "+s.LimitProfile, nil))
			return
		}
		machine.SetLimitCaps(caps)
	}
	if s.LimitCaps != (vm.LimitCaps{}) {
		machine.SetLimitCaps(s.LimitCaps)
	}
	if debugOnly {
		machine.SetLogCodeUnitTracing(&s.Source.ToolingOrg)
	}
	call := s.newApexAction(machine)
	// Runs after the last drain has added its output, on every way out.
	var logged *vm.Result
	defer func() {
		if logged != nil {
			_, jobs := logged.SplitJobLogs()
			s.keepJobLogs(jobs, apiVersion, currentUser)
		}
	}()
	defer call.drainSubscribers()
	restore := call.stageMetadata(s.Source.Project.ListViewFiles)
	result, err := machine.Execute(program)
	if route == debugAnonymousSOAP {
		logged, call.result = &result, &result
	}
	var usage vm.Limits
	var caps vm.LimitCaps
	if debugOnly {
		usage, caps = machine.ProfilingLimits()
		machine.SetLogCodeUnitTracing(nil)
	}
	responseLogs := func(runErr error) []string {
		// A SOAP log is the submitting transaction's alone (soap_job_logs).
		if debugOnly {
			profile, _ := result.SplitJobLogs()
			profile.Limits = usage
			var zone, offset string
			switch apiVersion {
			case "50.0", "62.0", "67.0", "68.0":
				zone, offset = machine.CurrentUserLogTimeZone(logTime)
			}
			return []string{apexlog.Format(&profile, runErr, apexlog.Options{
				APIVersion:      apiVersion,
				UserID:          storage.IDIdentityKey(currentUser.ID).String(),
				Username:        userString(currentUser, "Username", ""),
				AnonymousSource: submittedSource,
				LimitCaps:       &caps,
				TimeZone:        zone,
				GMTOffset:       offset,
			})}
		}
		if route == debugAnonymousSOAP {
			caller, _ := result.SplitJobLogs()
			return []string{apexlog.Format(&caller, runErr, apexlog.Options{APIVersion: apiVersion})}
		}
		return result.Debug
	}
	if err != nil {
		logPermissionHint(machine, err)
		failure := executeAnonymousFailure(true, err.Error(), responseLogs(err))
		toolingGET68 := toolingGET && apiVersion == "68.0"
		var runtimeErr *vm.RuntimeError
		if errors.As(err, &runtimeErr) {
			if runtimeErr.ExactChildAliasFault() {
				if route == anonymousTooling && r.Method == http.MethodPost {
					w.Header().Set("Allow", "HEAD,GET")
					writeSalesforceError(w, errMethodNotAllowed, "HTTP Method 'POST' not allowed. Allowed are HEAD,GET")
					return
				}
				writeJSON(w, http.StatusInternalServerError, []salesforceError{{
					ErrorCode: "UNKNOWN_EXCEPTION", Message: "An unexpected error occurred",
				}})
				return
			}
			// Tooling GET retains the type on the UserRecordAccess cursor fault.
			typedCursorFault := toolingGET && runtimeErr.Type == "System.UnexpectedException" && runtimeErr.ReportsPlatformFaultType()
			if runtimeErr.PlatformFault && !typedCursorFault {
				failure["exceptionMessage"] = runtimeErr.ExceptionMessage()
			} else if runtimeErr.Type == "System.QueryException" || typedCursorFault {
				failure["exceptionMessage"] = runtimeErr.Type + ": " + runtimeErr.ExceptionMessage()
			} else if toolingGET && capturedAnonymousCalloutException(apiVersion, program, runtimeErr) {
				failure["exceptionMessage"] = "System." + runtimeErr.Error()
			}
			if nativeSOAP {
				if fault := runtimeErr.CapturedSOAPException(apiVersion); fault != nil {
					failure["exceptionMessage"] = fault.Error()
				}
			}
			if message, line := runtimeErr.CapturedAnonymousFailure(); line > 0 {
				failure["exceptionMessage"] = message
				failure["line"] = line
				if toolingGET {
					failure["exceptionStackTrace"] = fmt.Sprintf("AnonymousBlock: line %d, column 1", line)
				}
			}
			assertionFailure := runtimeErr.Type == "System.AssertException" && !runtimeErr.ExceptionFromClassInstance()
			directAssertion := assertionFailure && (toolingGET || nativeSOAP)
			if stack, ok := runtimeErr.CapturedAnonymousStackTrace(); ok {
				failure["exceptionStackTrace"] = stack
			} else if toolingGET68 || legacyToolingGET || directAssertion || (toolingGET && runtimeErr.Type == "System.ListException") {
				if line, stack := runtimeErr.DirectAnonymousFailure(); line > 0 {
					failure["line"] = line
					failure["exceptionStackTrace"] = stack
				}
			}
			if runtimeErr.AnonymousFailureUnlocated() {
				failure["line"], failure["column"] = -1, -1
			}
		}
		if toolingGET {
			if line, stack := vm.AnonymousCollectionMutationLocation(err); line > 0 {
				failure["line"], failure["exceptionStackTrace"] = line, stack
			}
		}
		if toolingGET68 {
			if message, line, stack := vm.AnonymousSystemMethodFault(err); line > 0 {
				failure["exceptionMessage"] = message
				failure["line"] = line
				failure["exceptionStackTrace"] = stack
			}
		}
		writeResult(failure)
		return
	}
	// The restricted users with rows may not enqueue here (Author Apex), so no
	// row covers the jobs of anonymous Apex.
	machine.SetRequestAccess(false)
	if machine.HasPendingCommittedAsyncWork() {
		var subscriber *storage.Record
		if toolingGET && (apiVersion == "62.0" || (apexversion.Range{Since: 65, Until: 69}).Allows(apiVersion)) {
			actor := projectedEventSubscriber(next.Objects["User"])
			subscriber = &actor
		}
		if err := machine.DrainAsyncBeforeCommit(&result, subscriber, apiVersion); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	} else if _, err := machine.DrainDeferredFutures(&result); err != nil {
		writeResult(executeAnonymousFailure(true, err.Error(), responseLogs(err)))
		return
	}
	restore()
	if err := s.commitOrg(next); err != nil {
		writeSalesforceError(w, errStoreFailure, err.Error())
		return
	}
	call.result = &result
	call.drainSubscribers()
	writeResult(map[string]any{
		"compiled":            true,
		"success":             true,
		"compileProblem":      nil,
		"exceptionMessage":    nil,
		"exceptionStackTrace": nil,
		"line":                -1,
		"column":              -1,
		"logs":                strings.Join(responseLogs(nil), "\n"),
	})
}

// NATIVE uncaught_builtin internal/apextest/testdata/conformance/s043_anon_exception_pipe/org.tsv:26 anonymous 50.0
// Rows 26–31 qualify the builtin type for a direct throw with a pipe-delimited message.
func capturedAnonymousCalloutException(apiVersion string, program ir.Program, fault *vm.RuntimeError) bool {
	if fault.Type != "CalloutException" || fault.ExceptionFromClassInstance() || !strings.Contains(fault.Message, "|") {
		return false
	}
	switch apiVersion {
	case "50.0", "51.0", "52.0", "53.0", "54.0", "67.0":
	default:
		return false
	}
	if len(program.Instructions) != 1 || len(program.LocalMethods) != 0 {
		return false
	}
	statement := program.Instructions[0]
	constructor := statement.Expr
	return statement.Op == ir.OpThrow && constructor.Kind == ir.ExprCall && strings.EqualFold(constructor.Callee, "new:CalloutException") &&
		len(constructor.Args) == 1 && len(constructor.NamedArgs) == 0 &&
		constructor.Args[0].Kind == ir.ExprLiteral && strings.HasPrefix(constructor.Args[0].Value, "'")
}

func (s *Server) anonymousIndex() typesys.Index {
	index := typesys.Index{Project: typesys.ProjectInfo{
		Root:             s.Source.Project.Root,
		Namespace:        s.Source.Project.Namespace,
		SourceAPIVersion: s.Source.Project.SourceAPIVersion,
	}}
	if s.Index != nil {
		index = *s.Index
	} else if s.Org != nil {
		// Without a project, the live org is the only schema. Its fields are
		// not in the index, so open each org object instead of rejecting
		// fields that the org defines.
		for name := range s.Org.Objects {
			index.Objects = append(index.Objects, schema.Object{Name: name, Partial: true})
		}
		sort.Slice(index.Objects, func(i, j int) bool { return index.Objects[i].Name < index.Objects[j].Name })
	}
	// Anonymous execution targets the live org, which can differ from the
	// project scratch definition. Keep the shared project index immutable.
	if s.Org != nil {
		index.OrgShapeFeatures = append([]string(nil), s.Org.Features...)
	}
	return index
}

func executeAnonymousBodySource(r *http.Request) (string, error) {
	contentType := requestContentType(r)
	switch contentType {
	case "application/json":
		return executeAnonymousJSONSource(r)
	case "application/x-www-form-urlencoded":
		return executeAnonymousFormSource(r)
	default:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return "", err
		}
		if len(strings.TrimSpace(string(body))) == 0 {
			return "", nil
		}
		source, formErr := executeAnonymousFormEncodedSource(string(body))
		if source != "" {
			return source, nil
		}
		source, err = executeAnonymousJSONBytesSource(body)
		if err != nil {
			if formErr != nil {
				return "", formErr
			}
			return "", err
		}
		return source, nil
	}
}

func requestContentType(r *http.Request) string {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return ""
	}
	return strings.ToLower(contentType)
}

func executeAnonymousJSONSource(r *http.Request) (string, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	return executeAnonymousJSONBytesSource(body)
}

func executeAnonymousJSONBytesSource(body []byte) (string, error) {
	var payload struct {
		AnonymousBody string `json:"anonymousBody"`
		Source        string `json:"source"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", err
	}
	if payload.AnonymousBody != "" {
		return payload.AnonymousBody, nil
	}
	return payload.Source, nil
}

func executeAnonymousFormSource(r *http.Request) (string, error) {
	if err := r.ParseForm(); err != nil {
		return "", err
	}
	if source := r.PostForm.Get("anonymousBody"); source != "" {
		return source, nil
	}
	return r.PostForm.Get("source"), nil
}

func executeAnonymousFormEncodedSource(body string) (string, error) {
	form, err := url.ParseQuery(body)
	if err != nil {
		return "", err
	}
	if source := form.Get("anonymousBody"); source != "" {
		return source, nil
	}
	return form.Get("source"), nil
}

func executeAnonymousDiagnosticFailure(d diagnostic.Diagnostic, showLocalRange bool) map[string]any {
	message := d.Message
	if d.NativeMessage != "" {
		message = d.NativeMessage
	}
	failure := executeAnonymousFailure(false, message, nil)
	if d.NativePosition != nil {
		failure["line"] = d.NativePosition.Line
		failure["column"] = d.NativePosition.Column
	} else if d.Range != nil && (showLocalRange || d.NativeMessage != "" || d.NativeLine != nil) {
		failure["line"] = d.Range.Start.Line
		failure["column"] = d.Range.Start.Column
	}
	if d.NativeLine != nil {
		failure["line"] = *d.NativeLine
	}
	return failure
}

func executeAnonymousFailure(compiled bool, message string, logs []string) map[string]any {
	payload := map[string]any{
		"compiled":            compiled,
		"success":             false,
		"line":                1,
		"column":              1,
		"logs":                strings.Join(logs, "\n"),
		"exceptionStackTrace": nil,
	}
	if compiled {
		payload["compileProblem"] = nil
		payload["exceptionMessage"] = message
	} else {
		payload["compileProblem"] = message
		payload["exceptionMessage"] = nil
	}
	return payload
}

func (s *Server) handleComposite(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if r.Body != nil && r.Method != http.MethodGet {
		if rejectOversizeRequestBody(w, r) {
			return
		}
		if writeStagedRejection(w, r) {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes)
	}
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
	if len(parts) >= 1 && parts[0] == "sobjects" {
		s.handleCompositeSObjects(w, r, version, parts)
		return
	}
	if len(parts) >= 1 && parts[0] == "batch" {
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		body, ok := decodeCompositeBatchEnvelope(w, r)
		if !ok {
			return
		}
		s.handleCompositeBatch(w, r, version, body)
		return
	}
	if len(parts) >= 1 && parts[0] == "tree" {
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			writeSalesforceError(w, errRequiredFieldMissing, "object name is required for Composite tree")
			return
		}
		if !requireCompositeTreeEnvelope(w, r) {
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Composite tree is not implemented in the local server")
		return
	}
	if len(parts) >= 1 && parts[0] == "graph" {
		if r.Method != http.MethodPost {
			writeMethodNotAllowed(w, http.MethodPost)
			return
		}
		if !requireCompositeGraphEnvelope(w, r) {
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Composite graph is not implemented in the local server")
		return
	}
	writeSalesforceError(w, errUnknownComposite)
}

func compositeDiscoveryPayload(version string) map[string]string {
	base := "/services/data/" + version + "/composite"
	return map[string]string{
		"batch":    base + "/batch",
		"graph":    base + "/graph",
		"sobjects": base + "/sobjects",
		"tree":     base + "/tree",
	}
}

type compositeSubresponse struct {
	Body           any               `json:"body"`
	HTTPHeaders    map[string]string `json:"httpHeaders,omitzero"`
	HTTPStatusCode int               `json:"httpStatusCode"`
	ReferenceID    string            `json:"referenceId"`
}

type compositeBatchSubresponse struct {
	Result     any `json:"result"`
	StatusCode int `json:"statusCode"`
}

func (s *Server) compositeChild(org *storage.OrgState) Server {
	return Server{
		Org:                    org,
		generation:             s.generation,
		Source:                 s.Source,
		LimitProfile:           s.LimitProfile,
		LimitMode:              s.LimitMode,
		LimitCaps:              s.LimitCaps,
		Index:                  s.Index,
		runtime:                s.runtime,
		runtimeErr:             s.runtimeErr,
		queryLocators:          maps.Clone(s.queryLocators),
		nextQueryID:            s.nextQueryID,
		earlierCursors:         s.earlierCursors,
		bulkQueryJobs:          cloneBulkQueryJobs(s.bulkQueryJobs),
		nextBulkJobID:          s.nextBulkJobID,
		lightning:              s.lightning,
		metadataJobs:           cloneMetadataJobs(s.metadataJobs),
		nextMetadataDeployID:   s.nextMetadataDeployID,
		nextMetadataRetrieveID: s.nextMetadataRetrieveID,
		queryOrder: queryLocatorOrder{
			expiries:  s.queryOrder.expiries.clone(),
			active:    append([]string(nil), s.queryOrder.active...),
			completed: append([]string(nil), s.queryOrder.completed...),
		},
	}
}

// keepHandles takes over the query pages and jobs that child's answers name.
func (s *Server) keepHandles(child *Server) {
	s.queryLocators = child.queryLocators
	s.queryOrder = child.queryOrder
	s.bulkQueryJobs = child.bulkQueryJobs
	s.skipHandles(child)
}

// skipHandles drops what child stored but never issues its ids again. The
// client already has them, and one must not open the page of a later query.
func (s *Server) skipHandles(child *Server) {
	s.nextQueryID = child.nextQueryID
	s.nextBulkJobID = child.nextBulkJobID
}

func cloneBulkQueryJobs(jobs map[string]bulkQueryJob) map[string]bulkQueryJob {
	if jobs == nil {
		return nil
	}
	cloned := make(map[string]bulkQueryJob, len(jobs))
	for id, job := range jobs {
		job.fields = append([]string(nil), job.fields...)
		job.records = cloneQueryRecords(job.records)
		cloned[id] = job
	}
	return cloned
}

func cloneMetadataJobs(jobs map[string]metadataLocalJob) map[string]metadataLocalJob {
	if jobs == nil {
		return nil
	}
	cloned := make(map[string]metadataLocalJob, len(jobs))
	for id, job := range jobs {
		job.Components = append([]metadataComponent(nil), job.Components...)
		job.Failures = slices.Clone(job.Failures)
		cloned[id] = job
	}
	return cloned
}

func (s *Server) handleCompositeBatch(w http.ResponseWriter, r *http.Request, version string, body compositeBatchEnvelope) {
	next := s.Org.Clone()
	child := s.compositeChild(&next)
	responses := make([]compositeBatchSubresponse, 0, len(body.BatchRequests))
	hasFailure := false
	hasMutation := false
	for _, subrequest := range body.BatchRequests {
		if isCompositeMutationMethod(subrequest.Method) {
			hasMutation = true
		}
		response := child.executeCompositeSubrequest(r, version, subrequest, false)
		if response.HTTPStatusCode >= 400 {
			hasFailure = true
		}
		responses = append(responses, compositeBatchSubresponse{
			Result:     response.Body,
			StatusCode: response.HTTPStatusCode,
		})
		if body.HaltOnError && response.HTTPStatusCode >= 400 {
			break
		}
	}
	s.keepHandles(&child)
	if hasMutation {
		if err := s.commitOrg(next); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hasErrors": hasFailure,
		"results":   responses,
	})
}

func (s *Server) handleGenericComposite(w http.ResponseWriter, r *http.Request, version string, body compositeRequestEnvelope) {
	next := s.Org.Clone()
	child := s.compositeChild(&next)
	references := make(map[string]any, len(body.CompositeRequest))
	responses := make([]compositeSubresponse, 0, len(body.CompositeRequest))
	hasFailure := false
	hasMutation := false
	for _, subrequest := range body.CompositeRequest {
		resolved, err := resolveCompositeSubrequest(subrequest, references)
		if err != nil {
			hasFailure = true
			responses = append(responses, compositeReferenceErrorResponse(subrequest.ReferenceID, err))
			references[subrequest.ReferenceID] = failedCompositeReference{}
			continue
		}
		if isCompositeMutationMethod(resolved.Method) {
			hasMutation = true
		}
		response := child.executeCompositeSubrequest(r, version, resolved, body.AllOrNone)
		if response.HTTPStatusCode >= 400 {
			hasFailure = true
			references[resolved.ReferenceID] = failedCompositeReference{}
		} else {
			references[resolved.ReferenceID] = response.Body
		}
		responses = append(responses, response)
	}
	if !body.AllOrNone || !hasFailure || !hasMutation {
		s.keepHandles(&child)
	} else {
		s.skipHandles(&child)
		// The other pages of a query go with the request, and so does their link.
		for i := range responses {
			dropQueryLinks(responses[i].Body)
		}
	}
	if hasMutation && (!body.AllOrNone || !hasFailure) {
		if err := s.commitOrg(next); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	if body.AllOrNone && hasFailure {
		haltSubresponses(body.CompositeRequest, responses)
		orderHaltedSubresponses(body.CompositeRequest, responses)
	}
	writeJSON(w, http.StatusOK, map[string]any{"compositeResponse": responses})
}

func (s *Server) executeCompositeSubrequest(parent *http.Request, version string, subrequest compositeSubrequestEnvelope, atomic bool) compositeSubresponse {
	var body io.Reader
	if len(subrequest.Body) > 0 {
		body = bytes.NewReader(subrequest.Body)
	}
	req, err := newCompositeHTTPRequest(parent, strings.ToUpper(subrequest.Method), subrequest.URL, body, atomic)
	if err != nil {
		return compositeReferenceErrorResponse(subrequest.ReferenceID, err)
	}
	// The envelope's content type describes the parent body. Give the
	// synthesized request one JSON default before applying child overrides.
	req.Header.Set("Content-Type", "application/json")
	for name, value := range parent.Header {
		if strings.EqualFold(name, "Content-Type") {
			continue
		}
		for _, item := range value {
			req.Header.Add(name, item)
		}
	}
	for name, value := range subrequest.HTTPHeaders {
		if strings.EqualFold(name, "Authorization") || strings.EqualFold(name, "X-GLADE-User-Id") {
			continue
		}
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	if laterSubrequestVersion(req.URL, version) {
		writeSalesforceError(rec, errUnknownEndpoint, nativeRESTResourceNotFoundMessage)
	} else if !compositeSubrequestRouteSupported(req.URL, version) {
		writeSalesforceError(rec, errUnsupportedFeature, "Composite subrequest route is not supported by the local generic Composite orchestrator")
	} else {
		s.serveHTTPLocked(rec, req, splitPath(req.URL.EscapedPath()))
	}
	result := rec.Result()
	defer result.Body.Close()
	rawBody, _ := io.ReadAll(result.Body)
	decodedBody := decodeCompositeSubresponseBody(rawBody)
	headers := compositeResponseHeaders(result.Header)
	if headers == nil && isCompositeMutationMethod(req.Method) {
		headers = s.savedRecordHeaders(req, result.StatusCode, decodedBody)
	}
	if headers == nil {
		// NATIVE testdata/conformance/request_values_routes/org.tsv composite,
		// upsert_single_parent/org.tsv composite.*.patchId.* and
		// collection_versions/org.tsv "composite, ...": a part without a header of
		// its own has an empty list.
		headers = map[string]string{}
	}
	return compositeSubresponse{
		Body:           decodedBody,
		HTTPHeaders:    headers,
		HTTPStatusCode: result.StatusCode,
		ReferenceID:    subrequest.ReferenceID,
	}
}

// compositeSubrequestKey marks a request inside a composite one. Its value says
// whether one failure undoes the others.
type compositeSubrequestKey struct{}

func newCompositeHTTPRequest(parent *http.Request, method, target string, body io.Reader, atomic bool) (*http.Request, error) {
	if strings.TrimSpace(method) == "" {
		return nil, fmt.Errorf("Composite subrequest method is required")
	}
	if strings.TrimSpace(target) == "" {
		return nil, fmt.Errorf("Composite subrequest url is required")
	}
	requestURL := target
	if strings.HasPrefix(target, "/") {
		requestURL = "http://local.glade.test" + target
	}
	req, err := http.NewRequest(method, requestURL, body)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(context.WithValue(parent.Context(), compositeSubrequestKey{}, atomic))
	req.RequestURI = ""
	req.Host = parent.Host
	req.RemoteAddr = parent.RemoteAddr
	return req, nil
}

// laterSubrequestVersion reports a part of a composite request whose URL names a later
// version than the request.
// NATIVE testdata/conformance/collection_versions/org.tsv "composite, inner v...".
func laterSubrequestVersion(u *url.URL, version string) bool {
	parts := splitPath(u.EscapedPath())
	if len(parts) < 4 || parts[0] != "services" || parts[1] != "data" {
		return false
	}
	inner, outer := capturedRESTMajor(parts[2]), capturedRESTMajor(version)
	return inner != 0 && outer != 0 && inner > outer
}

func compositeSubrequestRouteSupported(u *url.URL, version string) bool {
	parts := splitPath(u.EscapedPath())
	if len(parts) < 4 || parts[0] != "services" || parts[1] != "data" || parts[2] != version && capturedRESTMajor(parts[2]) == 0 {
		return false
	}
	rest := parts[3:]
	switch {
	case len(rest) >= 1 && rest[0] == "sobjects":
		return true
	case len(rest) >= 1 && (rest[0] == "query" || rest[0] == "queryAll"):
		return true
	case len(rest) == 1 && rest[0] == "limits":
		return true
	case len(rest) >= 2 && rest[0] == "composite" && rest[1] == "sobjects":
		return true
	default:
		return false
	}
}

func resolveCompositeSubrequest(request compositeSubrequestEnvelope, references map[string]any) (compositeSubrequestEnvelope, error) {
	url, err := substituteCompositeReferences(request.URL, references)
	if err != nil {
		return compositeSubrequestEnvelope{}, err
	}
	request.URL = url
	if len(request.Body) > 0 {
		body, err := substituteCompositeReferences(string(request.Body), references)
		if err != nil {
			return compositeSubrequestEnvelope{}, err
		}
		request.Body = json.RawMessage(body)
	}
	return request, nil
}

type failedCompositeReference struct{}

var errCompositeReferenceFailed = errors.New("A referenced Composite request failed.")

func substituteCompositeReferences(input string, references map[string]any) (string, error) {
	var out strings.Builder
	for {
		start := strings.Index(input, "@{")
		if start < 0 {
			out.WriteString(input)
			return out.String(), nil
		}
		end := strings.Index(input[start+2:], "}")
		if end < 0 {
			return "", fmt.Errorf("unclosed Composite reference starting with %q", input[start:])
		}
		end += start + 2
		out.WriteString(input[:start])
		expr := input[start+2 : end]
		ref, field, ok := strings.Cut(expr, ".")
		if !ok || strings.TrimSpace(ref) == "" || strings.TrimSpace(field) == "" {
			return "", fmt.Errorf("invalid Composite reference %q", expr)
		}
		body := references[strings.TrimSpace(ref)]
		if _, failed := body.(failedCompositeReference); failed {
			return "", errCompositeReferenceFailed
		}
		value, ok := compositeReferenceValue(body, strings.Split(strings.TrimSpace(field), "."))
		if !ok {
			return "", fmt.Errorf("Composite reference %s could not be resolved", expr)
		}
		out.WriteString(fmt.Sprint(value))
		input = input[end+1:]
	}
}

func compositeReferenceValue(body any, fields []string) (any, bool) {
	current := body
	for _, field := range fields {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		next, ok := object[field]
		if !ok {
			for key, value := range object {
				if strings.EqualFold(key, field) {
					next = value
					ok = true
					break
				}
			}
		}
		if !ok {
			return nil, false
		}
		current = next
	}
	return current, true
}

func decodeCompositeSubresponseBody(raw []byte) any {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var body any
	if err := json.Unmarshal(raw, &body); err == nil {
		return body
	}
	return string(raw)
}

// savedRecordHeaders gives the headers of a save inside a composite request: the
// address of a record that a POST added, and none for a change.
//
// NATIVE testdata/conformance/request_values_routes/org.tsv composite and
// upsert_single_parent/org.tsv composite.*.partial
func (s *Server) savedRecordHeaders(r *http.Request, status int, body any) map[string]string {
	if status == http.StatusNoContent {
		return map[string]string{}
	}
	parts := splitPath(r.URL.Path)
	saved, _ := body.(map[string]any)
	id, _ := saved["id"].(string)
	if status != http.StatusCreated || r.Method != http.MethodPost || id == "" || len(parts) != 5 || parts[3] != "sobjects" {
		return nil
	}
	name, ok := storage.ResolveObjectName(*s.Org, parts[4])
	if !ok {
		return nil
	}
	return map[string]string{"Location": "/services/data/" + parts[2] + "/sobjects/" + name + "/" + id}
}

// dropQueryLinks removes the links to further pages from an answer.
func dropQueryLinks(value any) {
	switch value := value.(type) {
	case map[string]any:
		delete(value, "nextRecordsUrl")
		for _, member := range value {
			dropQueryLinks(member)
		}
	case []any:
		for _, item := range value {
			dropQueryLinks(item)
		}
	}
}

func compositeResponseHeaders(headers http.Header) map[string]string {
	out := make(map[string]string)
	for name, values := range headers {
		if strings.EqualFold(name, "Content-Type") || len(values) == 0 {
			continue
		}
		out[name] = strings.Join(values, ",")
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func compositeReferenceErrorResponse(referenceID string, err error) compositeSubresponse {
	code := salesforceErrorCode(errInvalidField)
	if errors.Is(err, errCompositeReferenceFailed) {
		code = "PROCESSING_HALTED"
	}
	return compositeSubresponse{
		Body: []salesforceError{{
			ErrorCode: code,
			Message:   err.Error(),
		}},
		HTTPStatusCode: http.StatusBadRequest,
		ReferenceID:    referenceID,
	}
}

// haltSubresponses answers for the saves that the failure of another one undid.
// NATIVE testdata/conformance/request_values_routes/org.tsv composite allOrNone=true
func haltSubresponses(requests []compositeSubrequestEnvelope, responses []compositeSubresponse) {
	for i := range responses {
		if responses[i].HTTPStatusCode < 400 && isCompositeMutationMethod(requests[i].Method) {
			responses[i].Body = []salesforceError{{ErrorCode: "PROCESSING_HALTED", Message: "The transaction was rolled back since another operation in the same transaction failed."}}
			responses[i].HTTPHeaders, responses[i].HTTPStatusCode = map[string]string{}, http.StatusBadRequest
		}
	}
}

// orderHaltedSubresponses writes the answers of an undone composite request as
// Salesforce does: only the first failure keeps its own error, and the answers
// to POST come before those to PATCH. Other methods have no row and keep theirs.
//
// NATIVE testdata/conformance/upsert_single_parent/org.tsv composite.*.all
func orderHaltedSubresponses(requests []compositeSubrequestEnvelope, responses []compositeSubresponse) {
	if len(requests) != len(responses) {
		return
	}
	for _, request := range requests {
		if method := strings.ToUpper(strings.TrimSpace(request.Method)); method != http.MethodPost && method != http.MethodPatch {
			return
		}
	}
	failed := false
	var posts, patches []compositeSubresponse
	for i, response := range responses {
		halted, _ := response.Body.([]salesforceError)
		own := len(halted) != 1 || halted[0].ErrorCode != "PROCESSING_HALTED"
		if own && failed {
			response.Body = []salesforceError{{ErrorCode: "PROCESSING_HALTED", Message: "The transaction was rolled back since another operation in the same transaction failed."}}
			response.HTTPHeaders, response.HTTPStatusCode = map[string]string{}, http.StatusBadRequest
		}
		failed = failed || own
		if strings.EqualFold(strings.TrimSpace(requests[i].Method), http.MethodPost) {
			posts = append(posts, response)
		} else {
			patches = append(patches, response)
		}
	}
	copy(responses, append(posts, patches...))
}

func isCompositeMutationMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

func (s *Server) handleCompositeSObjects(w http.ResponseWriter, r *http.Request, version string, parts []string) {
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodPost:
			s.handleCompositeSObjectInsert(w, r, version)
			return
		case http.MethodPatch:
			s.handleCompositeSObjectUpdate(w, r, version)
			return
		case http.MethodDelete:
			s.handleCompositeSObjectDelete(w, r)
			return
		default:
			writeMethodNotAllowed(w, http.MethodPost, http.MethodPatch, http.MethodDelete)
			return
		}
	}
	switch r.Method {
	case http.MethodGet:
		if len(parts) == 2 {
			s.handleCompositeSObjectTypedRetrieve(w, r, version, parts[1])
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Composite sObject typed retrieve routes beyond object collections are not implemented in the local server")
		return
	case http.MethodPost:
		if len(parts) == 2 {
			s.handleCompositeSObjectTypedRetrieve(w, r, version, parts[1])
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Composite sObject typed collection routes are not implemented in the local server")
		return
	case http.MethodPatch:
		if len(parts) == 3 {
			s.handleCompositeSObjectTypedUpsert(w, r, version, parts[1], parts[2])
			return
		}
		writeSalesforceError(w, errUnsupportedFeature, "Composite sObject collection upsert routes are not implemented in the local server")
		return
	case http.MethodDelete:
		writeSalesforceError(w, errUnsupportedFeature, "Composite sObject collection delete routes are not implemented in the local server")
		return
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete)
		return
	}
}

func (s *Server) handleCompositeSObjectInsert(w http.ResponseWriter, r *http.Request, version string) {
	body, ok := s.decodeCompositeSObjectBody(w, r, version, false)
	if !ok {
		return
	}
	next := s.Org.CloneCopyOnWrite()
	results := body.results(s.saveCollection(r, &next, "insert", body.Records, body.AllOrNone, "", body.Mixed))
	s.writeCompositeMutationResults(w, next, compositeMutationInsert, body.AllOrNone, results, body.ReferenceIDs)
}

func (s *Server) handleCompositeSObjectUpdate(w http.ResponseWriter, r *http.Request, version string) {
	body, ok := s.decodeCompositeSObjectBody(w, r, version, true)
	if !ok {
		return
	}
	next := s.Org.CloneCopyOnWrite()
	results := body.results(s.saveCollection(r, &next, "update", body.Records, body.AllOrNone, "", body.Mixed))
	withoutRefusedIDs(version, results)
	s.writeCompositeMutationResults(w, next, compositeMutationUpdate, body.AllOrNone, results, body.ReferenceIDs)
}

func (s *Server) handleCompositeSObjectDelete(w http.ResponseWriter, r *http.Request) {
	reply, _ := s.prepareCompositeDelete(r)
	reply(w)
}

func (s *Server) prepareCompositeDelete(r *http.Request) (func(http.ResponseWriter), bool) {
	idsParam := strings.TrimSpace(r.URL.Query().Get("ids"))
	if idsParam == "" {
		return func(w http.ResponseWriter) {
			writeSalesforceError(w, errRequiredFieldMissing, "ids query parameter is required for local Composite sObject collection delete")
		}, false
	}
	allOrNone := strings.EqualFold(r.URL.Query().Get("allOrNone"), "true")
	ids := strings.Split(idsParam, ",")
	records := make([]storage.Record, 0, len(ids))
	mixed := false
	for _, rawID := range ids {
		id := storage.ID(strings.TrimSpace(rawID))
		if id == "" {
			return func(w http.ResponseWriter) {
				writeSalesforceError(w, errMalformedID, "ids query parameter contains an empty record id")
			}, false
		}
		objectName := s.objectNameForRecordID(id)
		mixed = mixed || len(records) > 0 && objectName != records[0].Object
		records = append(records, storage.Record{Object: objectName, ID: id})
	}
	next := s.Org.CloneCopyOnWrite()
	results := s.saveCollection(r, &next, "delete", records, allOrNone, "", mixed)
	for i := range results {
		if results[i].Success || results[i].StatusCode != "ENTITY_IS_DELETED" {
			continue
		}
		object, ok := s.Org.Objects[records[i].Object]
		if !ok {
			continue
		}
		if _, _, exists := storage.LookupRecordByID(object.Records, records[i].ID); exists {
			continue
		}
		results[i].StatusCode = "INVALID_CROSS_REFERENCE_KEY"
		results[i].Error = "invalid cross reference id"
		results[i].Fields = []string{}
		results[i].Errors = []dml.Error{{StatusCode: results[i].StatusCode, Message: results[i].Error, Fields: []string{}}}
	}
	for i := range results {
		if records[i].ID.HasInvalidChecksum() {
			// NATIVE testdata/conformance/collection_versions/org.tsv "delete good and
			// wrong" 50.0 to 68.0. The row has no Id at any version.
			message := "malformed id " + string(records[i].ID)
			results[i] = dml.Result{Error: message, StatusCode: "MALFORMED_ID", Errors: []dml.Error{{StatusCode: "MALFORMED_ID", Message: message, Fields: []string{}}}}
		}
	}
	if parts := splitPath(r.URL.EscapedPath()); len(parts) > 2 {
		withoutRefusedIDs(parts[2], results)
	}
	hasSuccess, hasFailure := compositeMutationOutcomes(results)
	return func(w http.ResponseWriter) {
		s.writeCompositeMutationResults(w, next, compositeMutationDelete, allOrNone, results, nil)
	}, hasSuccess && !(allOrNone && hasFailure)
}

// withoutRefusedIDs leaves out the Ids of the rows that an update or a delete of a
// collection refuses, through version 52.0. A row that only the others take back is no
// refused row yet and keeps its Id.
// NATIVE testdata/conformance/collection_versions/org.tsv "delete good and gone" and
// "delete good and never" 50.0 to 68.0, and save_ends_values/rest-org.tsv (apextest)
// collection.*.update.* 50.0 62.0.
func withoutRefusedIDs(version string, results []dml.Result) {
	if major := capturedRESTMajor(version); major == 0 || major >= 53 {
		return
	}
	for i := range results {
		if !results[i].Success {
			results[i].ID = ""
		}
	}
}

type compositeMutation int

const (
	compositeMutationInsert compositeMutation = iota
	compositeMutationUpdate
	compositeMutationDelete
)

func compositeMutationOutcomes(results []dml.Result) (hasSuccess, hasFailure bool) {
	for _, result := range results {
		if !result.Success {
			hasFailure = true
		} else {
			hasSuccess = true
		}
	}
	return hasSuccess, hasFailure
}

func (s *Server) writeCompositeMutationResults(w http.ResponseWriter, next storage.OrgState, mutation compositeMutation, allOrNone bool, results []dml.Result, referenceIDs []string) {
	hasSuccess, hasFailure := compositeMutationOutcomes(results)
	if allOrNone && hasFailure {
		rows := compositeAllOrNoneRollbackResults(results)
		withoutUnreadIDs(rows)
		// Collection mutations answer 200 with failed rows. An insert's
		// rolled-back row has no id.
		switch mutation {
		case compositeMutationInsert:
			for i := range rows {
				rows[i].ID = ""
			}
		}
		writeJSON(w, http.StatusOK, compositeResults(rows, referenceIDs))
		return
	}
	if hasSuccess {
		if err := s.commitOrg(next); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, compositeResults(results, referenceIDs))
}

// handleCompositeSObjectTypedRetrieve answers GET with ids and fields in the query, and
// POST with both in the body: a list with null for a record that is gone or another
// object's. NATIVE testdata/conformance/collection_versions/org.tsv 50.0 59.0 62.0 68.0.
func (s *Server) handleCompositeSObjectTypedRetrieve(w http.ResponseWriter, r *http.Request, version string, objectName string) {
	resolvedObjectName, ok := storage.ResolveVisibleObjectName(*s.Org, objectName)
	if !ok {
		writeSalesforceError(w, errUnknownObject, "unknown object "+objectName)
		return
	}
	object := s.Org.Objects[resolvedObjectName]
	var ids []string
	rawFields := r.URL.Query().Get("fields")
	if r.Method == http.MethodPost {
		var body struct {
			IDs    []string `json:"ids"`
			Fields []string `json:"fields"`
		}
		if !decodeCompositeJSONBody(w, r, &body) {
			return
		}
		ids, rawFields = body.IDs, strings.Join(body.Fields, ",")
	} else if idsParam := strings.TrimSpace(r.URL.Query().Get("ids")); idsParam != "" {
		ids = strings.Split(idsParam, ",")
	}
	if len(ids) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "ids is required for local Composite sObject collection retrieve")
		return
	}
	if strings.Trim(rawFields, ", ") == "" {
		writeSalesforceError(w, errRequiredFieldMissing, "At least 1 Field is required.")
		return
	}
	records := make([]map[string]any, 0, len(ids))
	a := s.dataAccess(r)
	fields, _, ok := compositeRetrieveFields(w, object.Definition, s.Org.Namespace, rawFields)
	if !ok {
		return
	}
	for _, rawID := range ids {
		id := storage.ID(strings.TrimSpace(rawID))
		if id == "" {
			writeSalesforceError(w, errMalformedID, "ids contains an empty record id")
			return
		}
		if storage.ValidateID(id) != nil {
			writeSalesforceError(w, errMalformedID, "bad id "+string(id))
			return
		}
		if id.HasInvalidChecksum() {
			writeSalesforceError(w, errMalformedID, "malformed id "+string(id))
			return
		}
		id, record, ok := storage.LookupRecordByID(object.Records, id)
		if !ok || record.System.IsDeleted {
			records = append(records, nil)
			continue
		}
		if !allowRecord(w, a, resolvedObjectName, record, fields) {
			return
		}
		records = append(records, projectedRecordPayload(record, version, resolvedObjectName, id, fields))
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) handleCompositeSObjectTypedUpsert(w http.ResponseWriter, r *http.Request, version, objectName string, externalIDField string) {
	objectName, ok := storage.ResolveVisibleObjectName(*s.Org, objectName)
	if !ok {
		writeSalesforceError(w, errUnknownObject, "unknown object "+objectName)
		return
	}
	object := s.Org.Objects[objectName]
	fieldName := externalIDField
	if canonical, ok := storage.ResolveFieldName(object.Definition, s.Org.Namespace, externalIDField); ok {
		fieldName = canonical
	}
	if !readableKey(s.dataAccess(r), objectName, fieldName) {
		writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
		return
	}
	field, ok := object.Definition.Fields[fieldName]
	if !ok {
		writeSalesforceError(w, errInvalidField, "unknown external id field "+objectName+"."+externalIDField)
		return
	}
	if !field.ExternalID {
		writeSalesforceError(w, errInvalidField, "field "+objectName+"."+fieldName+" is not an external id")
		return
	}

	var body struct {
		AllOrNone bool             `json:"allOrNone"`
		Records   *[]requestFields `json:"records"`
	}
	if !decodeCompositeJSONBody(w, r, &body) {
		return
	}
	if body.Records == nil || len(*body.Records) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "records is required and must contain at least one row")
		return
	}
	batch := compositeSObjectBody{Records: make([]storage.Record, 0, len(*body.Records))}
	referenceIDs := make([]string, 0, len(*body.Records))
	for i, raw := range *body.Records {
		referenceID := ""
		if attrsRaw, ok := raw["attributes"]; ok {
			attrs, ok := decodeCompositeSObjectAttributes(w, attrsRaw, i, false)
			if !ok {
				return
			}
			referenceID = attrs.ReferenceID
			delete(raw, "attributes")
		}
		if topLevelReferenceID, ok := decodeCompositeTopLevelReferenceID(w, raw, i); ok {
			if topLevelReferenceID != "" {
				referenceID = topLevelReferenceID
			}
			delete(raw, "referenceId")
		} else {
			return
		}
		if refused := s.unreadableRecord(objectName, raw); refused != nil {
			batch.refuse(*refused)
			referenceIDs = append(referenceIDs, referenceID)
			continue
		}
		record, err := s.recordFromRawFields(objectName, "", raw)
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return
		}
		if failure := s.resolveExternalParents(r, version, record, raw); failure != nil {
			batch.refuse(refusedParent(failure))
			referenceIDs = append(referenceIDs, referenceID)
			continue
		}
		batch.Records = append(batch.Records, record)
		referenceIDs = append(referenceIDs, referenceID)
	}

	next := s.Org.CloneCopyOnWrite()
	results := batch.results(s.saveCollection(r, &next, "upsert", batch.Records, body.AllOrNone, fieldName, false))
	hasFailure := false
	hasSuccess := false
	for _, result := range results {
		if result.Success {
			hasSuccess = true
		} else {
			hasFailure = true
		}
	}
	if body.AllOrNone && hasFailure {
		rows := compositeAllOrNoneRollbackResults(results)
		withoutUnreadIDs(rows)
		// New records are saved together, apart from the known ones. They got their
		// Ids if none of them failed.
		// NATIVE composite_rollback_routes/org.tsv upsert.new.true
		// NATIVE request_values_routes/org.tsv collection upsert allOrNone=true num_too_big
		if slices.ContainsFunc(results, func(row dml.Result) bool { return !row.Success && row.UpsertCreated }) {
			for i := range rows {
				if rows[i].UpsertCreated {
					rows[i].ID = ""
				}
			}
		}
		writeJSON(w, http.StatusOK, compositeUpsertResults(rows, referenceIDs))
		return
	}
	if hasSuccess {
		if err := s.commitOrg(next); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, compositeUpsertResults(results, referenceIDs))
}

type compositeSObjectBody struct {
	Mixed        bool
	AllOrNone    bool
	Records      []storage.Record
	ReferenceIDs []string
	failed       map[int]dml.Result
}

func (s *Server) decodeCompositeSObjectBody(w http.ResponseWriter, r *http.Request, version string, requireID bool) (compositeSObjectBody, bool) {
	var rawBody struct {
		AllOrNone bool             `json:"allOrNone"`
		Records   *[]requestFields `json:"records"`
	}
	if !decodeCompositeJSONBody(w, r, &rawBody) {
		return compositeSObjectBody{}, false
	}
	if rawBody.Records == nil || len(*rawBody.Records) == 0 {
		writeSalesforceError(w, errRequiredFieldMissing, "records is required and must contain at least one row")
		return compositeSObjectBody{}, false
	}
	body := compositeSObjectBody{AllOrNone: rawBody.AllOrNone, Records: make([]storage.Record, 0, len(*rawBody.Records)), ReferenceIDs: make([]string, 0, len(*rawBody.Records))}
	for i, raw := range *rawBody.Records {
		objectName := ""
		referenceID := ""
		if attrsRaw, ok := raw["attributes"]; ok {
			attrs, ok := decodeCompositeSObjectAttributes(w, attrsRaw, i, true)
			if !ok {
				return compositeSObjectBody{}, false
			}
			objectName = attrs.Type
			referenceID = attrs.ReferenceID
			delete(raw, "attributes")
		}
		if topLevelReferenceID, ok := decodeCompositeTopLevelReferenceID(w, raw, i); ok {
			if topLevelReferenceID != "" {
				referenceID = topLevelReferenceID
			}
			delete(raw, "referenceId")
		} else {
			return compositeSObjectBody{}, false
		}
		if objectName == "" {
			writeSalesforceError(w, errRequiredFieldMissing, "attributes.type is required")
			return compositeSObjectBody{}, false
		}
		var id storage.ID
		if requireID {
			var err error
			id, err = idFromRawRecord(raw)
			if err != nil {
				writeSalesforceError(w, errMalformedJSON, err.Error())
				return compositeSObjectBody{}, false
			}
			if id == "" {
				writeSalesforceError(w, errRequiredFieldMissing, "Id is required")
				return compositeSObjectBody{}, false
			}
		}
		if refused := s.unreadableRecord(objectName, raw); refused != nil {
			body.refuse(*refused)
			body.ReferenceIDs = append(body.ReferenceIDs, referenceID)
			continue
		}
		record, err := s.recordFromRawFields(objectName, id, raw)
		if err != nil {
			writeSalesforceError(w, errMalformedJSON, err.Error())
			return compositeSObjectBody{}, false
		}
		if failure := s.resolveExternalParents(r, version, record, raw); failure != nil {
			body.refuse(refusedParent(failure))
			body.ReferenceIDs = append(body.ReferenceIDs, referenceID)
			continue
		}
		body.Mixed = body.Mixed || len(body.Records) > 0 && record.Object != body.Records[0].Object
		body.Records = append(body.Records, record)
		body.ReferenceIDs = append(body.ReferenceIDs, referenceID)
	}
	return body, true
}

func decodeCompositeTopLevelReferenceID(w http.ResponseWriter, raw map[string]json.RawMessage, recordIndex int) (string, bool) {
	rawReferenceID, ok := raw["referenceId"]
	if !ok {
		return "", true
	}
	var referenceID string
	if err := json.Unmarshal(rawReferenceID, &referenceID); err != nil {
		writeSalesforceError(w, errMalformedJSON, fmt.Sprintf("records[%d].referenceId must be a string", recordIndex))
		return "", false
	}
	referenceID = strings.TrimSpace(referenceID)
	if referenceID == "" {
		writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].referenceId is required when provided", recordIndex))
		return "", false
	}
	return referenceID, true
}

type compositeSObjectAttributes struct {
	Type        string
	ReferenceID string
}

func decodeCompositeSObjectAttributes(w http.ResponseWriter, raw json.RawMessage, recordIndex int, requireType bool) (compositeSObjectAttributes, bool) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		writeSalesforceError(w, errMalformedJSON, fmt.Sprintf("records[%d].attributes must be a JSON object", recordIndex))
		return compositeSObjectAttributes{}, false
	}
	var attrs compositeSObjectAttributes
	if rawType, ok := fields["type"]; ok {
		if err := json.Unmarshal(rawType, &attrs.Type); err != nil {
			writeSalesforceError(w, errMalformedJSON, fmt.Sprintf("records[%d].attributes.type must be a string", recordIndex))
			return compositeSObjectAttributes{}, false
		}
		attrs.Type = strings.TrimSpace(attrs.Type)
	}
	if requireType && attrs.Type == "" {
		writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.type is required", recordIndex))
		return compositeSObjectAttributes{}, false
	}
	if rawReferenceID, ok := fields["referenceId"]; ok {
		if err := json.Unmarshal(rawReferenceID, &attrs.ReferenceID); err != nil {
			writeSalesforceError(w, errMalformedJSON, fmt.Sprintf("records[%d].attributes.referenceId must be a string", recordIndex))
			return compositeSObjectAttributes{}, false
		}
		attrs.ReferenceID = strings.TrimSpace(attrs.ReferenceID)
		if attrs.ReferenceID == "" {
			writeSalesforceError(w, errRequiredFieldMissing, fmt.Sprintf("records[%d].attributes.referenceId is required when provided", recordIndex))
			return compositeSObjectAttributes{}, false
		}
	}
	return attrs, true
}

func idFromRawRecord(raw map[string]json.RawMessage) (storage.ID, error) {
	for _, name := range []string{"Id", "id"} {
		rawID, ok := raw[name]
		if !ok {
			continue
		}
		var id string
		if err := json.Unmarshal(rawID, &id); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		delete(raw, "Id")
		delete(raw, "id")
		return storage.ID(id), nil
	}
	return "", nil
}
