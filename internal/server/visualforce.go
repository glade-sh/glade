package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func (s *Server) handleVisualforcePage(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		writeSalesforceError(w, errUnknownEndpoint, "missing Visualforce page name")
		return
	}
	if pageParts, ok := visualforceRemoteObjectsPageParts(parts); ok {
		s.handleVisualforceRemoteObjects(w, r, pageParts)
		return
	}
	if pageParts, ok := visualforceRemotingPageParts(parts); ok {
		s.handleVisualforceRemoting(w, r, pageParts)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleVisualforcePageGet(w, r, parts)
	case http.MethodPost:
		s.handleVisualforcePagePost(w, r, parts)
	default:
		writeMethodNotAllowed(w, http.MethodGet, http.MethodPost)
	}
}

func visualforceRemotingPageParts(parts []string) ([]string, bool) {
	if len(parts) < 2 || !strings.EqualFold(parts[len(parts)-1], "remoting") {
		return nil, false
	}
	return parts[:len(parts)-1], true
}

func visualforceRemoteObjectsPageParts(parts []string) ([]string, bool) {
	if len(parts) < 2 || !strings.EqualFold(parts[len(parts)-1], "remoteObjects") {
		return nil, false
	}
	return parts[:len(parts)-1], true
}

func (s *Server) handleVisualforceRemoteObjects(w http.ResponseWriter, r *http.Request, pageParts []string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(visualforce.MaxVisualforceRemotingRequestBytes)))
	if err != nil {
		writeSalesforceError(w, errRequestLimitExceeded, err.Error())
		return
	}
	if err := visualforce.ValidateRemotingRequest(body); err != nil {
		writeSalesforceError(w, errRequestLimitExceeded, err.Error())
		return
	}
	var request visualforce.RemoteObjectCRUDRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&request); err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return
	}
	if _, err := s.verifyVisualforceRequestViewState(pageParts, request.ViewState, request.CSRF); err != nil {
		if writeVisualforceSecurityError(w, err) {
			return
		}
		writeJSON(w, http.StatusOK, visualforce.RemoteObjectCRUDResult{
			Success: false,
			Errors:  []visualforce.RemoteObjectCRUDError{{Message: err.Error(), StatusCode: "UNSUPPORTED_FEATURE"}},
		})
		return
	}
	var user storage.Record
	if s.hasPermissionFiles() {
		user, err = s.visualforceHTMLExecutionUser()
		if err != nil {
			writeSalesforceError(w, errUnknownRecord, nativeRESTResourceNotFoundMessage)
			return
		}
	}
	descriptor, api, err := s.visualforceRemoteObjectsDescriptor(pageParts)
	if err != nil {
		writeJSON(w, http.StatusOK, visualforce.RemoteObjectCRUDResult{
			Success: false,
			Errors:  []visualforce.RemoteObjectCRUDError{{Message: err.Error(), StatusCode: "UNSUPPORTED_FEATURE"}},
		})
		return
	}
	org := s.Org
	if s.Store != nil && request.Writes() {
		workingOrg := org.CloneCopyOnWrite()
		org = &workingOrg
	}
	a := s.accessForUser(user, api)
	data := visualforce.RemoteObjectData{Org: org, Access: a, Zone: userZone(user, org), Engine: func() visualforce.RemoteObjectEngine {
		engine := s.wireDML(r, org, a)
		// Triggers run as the user of the page, as its other actions do.
		if pageUser, err := s.visualforceHTMLExecutionUser(); err == nil {
			engine.user = pageUser
		}
		return engine
	}}
	result := data.Dispatch(descriptor, request)
	if org != s.Org && result.Success && len(result.IDs) != 0 {
		if err := s.commitApexCall(*org, s.persistApexCallOrg); err != nil {
			writeSalesforceError(w, errStoreFailure, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) visualforceRemoteObjectsDescriptor(pageParts []string) (visualforce.RemoteObjectsDescriptor, string, error) {
	pageName := strings.TrimSpace(strings.Join(pageParts, "/"))
	page, ok, err := lookupPageForRender(s.Source.Project, pageName)
	if err != nil {
		return visualforce.RemoteObjectsDescriptor{}, "", err
	}
	if !ok {
		return visualforce.RemoteObjectsDescriptor{}, "", errVisualforceUnknownPage
	}
	source, err := page.ReadMarkup()
	if err != nil {
		return visualforce.RemoteObjectsDescriptor{}, "", err
	}
	tree, err := visualforce.ParseMarkupTree(source)
	if err != nil {
		return visualforce.RemoteObjectsDescriptor{}, "", err
	}
	schema := visualforce.RemoteObjectSchemaFromOrg(s.Org)
	descriptor, err := visualforce.BuildRemoteObjectsDescriptor(tree, schema)
	if err != nil && schema != nil {
		descriptor, err = visualforce.BuildRemoteObjectsDescriptor(tree, nil)
	}
	return descriptor, page.APIVersion, err
}

func (s *Server) handleVisualforceRemoting(w http.ResponseWriter, r *http.Request, pageParts []string) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w, http.MethodPost)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(visualforce.MaxVisualforceRemotingRequestBytes)))
	if err != nil {
		writeSalesforceError(w, errRequestLimitExceeded, err.Error())
		return
	}
	if err := visualforce.ValidateRemotingRequest(body); err != nil {
		writeSalesforceError(w, errRequestLimitExceeded, err.Error())
		return
	}
	requests, err := decodeVisualforceRemotingRequests(body)
	if err != nil {
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return
	}
	if err := s.verifyVisualforceRemotingViewState(pageParts, requests); err != nil {
		if writeVisualforceSecurityError(w, err) {
			return
		}
		writeJSON(w, http.StatusOK, visualforceRemotingFailures(requests, err.Error()))
		return
	}
	pageName := strings.TrimSpace(strings.Join(pageParts, "/"))
	vfIndex, err := visualforce.LoadProjectForPageRender(s.Source.Project, pageName, true)
	if err != nil {
		writeJSON(w, http.StatusOK, visualforceRemotingFailures(requests, err.Error()))
		return
	}
	page, ok := vfIndex.Page(pageName)
	if !ok {
		writeSalesforceError(w, errUnknownEndpoint, "unknown Visualforce page")
		return
	}
	if s.Index == nil {
		writeJSON(w, http.StatusOK, visualforceRemotingFailures(requests, "Visualforce remoting requires a local Apex project index; start the server with --project to load local Apex sources"))
		return
	}
	metadata, err := visualforce.BuildRemotingMetadataFromIndex(page, *s.Index)
	if err != nil {
		writeJSON(w, http.StatusOK, visualforceRemotingFailures(requests, err.Error()))
		return
	}
	executionUser, err := s.visualforceHTMLExecutionUser()
	if err != nil {
		writeJSON(w, http.StatusOK, visualforceRemotingFailures(requests, err.Error()))
		return
	}
	// Each invocation owns its pending events, mail and callbacks. A later
	// success in the batch must not commit anything from a failed call.
	responses := visualforce.DispatchRemotingRequests(metadata, requests, func(invocation visualforce.RemotingInvocation) (any, error) {
		working := s.Org.CloneCopyOnWrite()
		machine, err := s.visualforceRequestRuntimeForOrg(w, &working)
		if err != nil {
			return nil, err
		}
		if s.LimitMode != "" {
			machine.SetLimitMode(s.LimitMode)
		}
		if s.LimitCaps != (vm.LimitCaps{}) {
			machine.SetLimitCaps(s.LimitCaps)
		}
		machine.SetCurrentUser(executionUser)
		machine.SetServerBaseURL(requestBaseURL(r))
		visualforce.SetVMRenderEnvironment(machine, s.Source.Project)
		defer visualforce.ClearVMRenderEnvironment(machine)
		args, err := visualforceRemotingVMArgs(machine, invocation.Action.ClassName, invocation.Arguments, invocation.Action.ParameterTypes)
		if err != nil {
			return nil, err
		}
		call := s.beginApexAction(machine, s.Source.Project.ListViewFiles)
		value, result, handled, err := machine.CallRemotingAction(invocation.Action.Action, args)
		if err != nil {
			if commitErr := call.finish(true); commitErr != nil {
				return nil, commitErr
			}
			var exception *vm.RuntimeError
			if errors.As(err, &exception) {
				return nil, errors.New(exception.ExceptionMessage())
			}
			return nil, err
		}
		if err := call.finish(false); err != nil {
			return nil, err
		}
		if err := call.commit(s.persistApexCallOrgWithRetry); err != nil {
			return nil, err
		}
		defer call.drain()
		if value.Kind == vm.ValueDecimal && math.IsNaN(value.Decimal) && (strings.EqualFold(value.Static, "Double") || strings.EqualFold(value.Runtime, "Double")) {
			return "NaN", nil
		}
		if handled {
			return result, nil
		}
		return s.apexRestJSONValue(value), nil
	})
	writeJSON(w, http.StatusOK, responses)
}

func decodeVisualforceRemotingRequests(body []byte) ([]visualforce.RemotingRequest, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil, errors.New("empty Visualforce remoting request")
	}
	if trimmed[0] == '[' {
		var requests []visualforce.RemotingRequest
		if err := json.Unmarshal(trimmed, &requests); err != nil {
			return nil, err
		}
		return requests, nil
	}
	var request visualforce.RemotingRequest
	if err := json.Unmarshal(trimmed, &request); err != nil {
		return nil, err
	}
	return []visualforce.RemotingRequest{request}, nil
}

func (s *Server) verifyVisualforceRemotingViewState(pageParts []string, requests []visualforce.RemotingRequest) error {
	if len(requests) == 0 {
		return nil
	}
	for _, request := range requests {
		viewState, _ := remotingCTXString(request.CTX, "viewState")
		csrf, _ := remotingCTXString(request.CTX, "csrf")
		if _, err := s.verifyVisualforceRequestViewState(pageParts, viewState, csrf); err != nil {
			return err
		}
	}
	return nil
}

func remotingCTXString(ctx map[string]any, key string) (string, bool) {
	if len(ctx) == 0 {
		return "", false
	}
	value, ok := ctx[key]
	if !ok {
		return "", false
	}
	text, ok := value.(string)
	return text, ok
}

func visualforceRemotingFailures(requests []visualforce.RemotingRequest, message string) []visualforce.RemotingResponse {
	responses := make([]visualforce.RemotingResponse, 0, len(requests))
	for _, request := range requests {
		responses = append(responses, visualforce.RemotingResponse{
			Action:  strings.TrimSpace(request.Action),
			Method:  strings.TrimSpace(request.Method),
			Type:    request.Type,
			TID:     request.TID,
			Status:  false,
			Message: message,
			Errors:  []visualforce.RemotingError{{Message: message}},
		})
	}
	return responses
}

func visualforceRemotingVMArgs(machine *vm.VM, className string, rawArgs []json.RawMessage, parameterTypes []string) ([]vm.Value, error) {
	args := make([]vm.Value, 0, len(rawArgs))
	for i, raw := range rawArgs {
		if i < len(parameterTypes) {
			value, handled, err := machine.DecodeRemotingArgument(className, parameterTypes[i], raw)
			if err != nil {
				return nil, err
			}
			if handled {
				args = append(args, value)
				continue
			}
		}
		value, err := visualforceRemotingVMValue(raw)
		if err != nil {
			return nil, err
		}
		args = append(args, value)
	}
	return args, nil
}

func visualforceRemotingVMValue(raw json.RawMessage) (vm.Value, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return vm.Null, err
	}
	return visualforceRemotingDecodedVMValue(decoded)
}

func visualforceRemotingDecodedVMValue(decoded any) (vm.Value, error) {
	switch value := decoded.(type) {
	case nil:
		return vm.Null, nil
	case string:
		return vm.String(value), nil
	case bool:
		return vm.Bool(value), nil
	case json.Number:
		text := value.String()
		if !strings.ContainsAny(text, ".eE") {
			if parsed, err := strconv.ParseInt(text, 10, 64); err == nil {
				return vm.Int(parsed), nil
			}
		}
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return vm.Null, err
		}
		out := vm.Decimal(parsed)
		out.Text = text
		return out, nil
	case []any:
		items := make([]vm.Value, 0, len(value))
		for _, item := range value {
			converted, err := visualforceRemotingDecodedVMValue(item)
			if err != nil {
				return vm.Null, err
			}
			items = append(items, converted)
		}
		return vm.List(items...), nil
	case map[string]any:
		out := vm.Map()
		out.Type = "Map<String,Object>"
		out.Static = "Map<String,Object>"
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			converted, err := visualforceRemotingDecodedVMValue(value[key])
			if err != nil {
				return vm.Null, err
			}
			mapKey := visualforceRemotingStringMapKey(key)
			out.Coll.GetMap()[mapKey] = converted
			out.Coll.GetMapKeys()[mapKey] = vm.String(key)
			out.AddMapOrder(mapKey)
		}
		return out, nil
	default:
		return vm.Null, fmt.Errorf("unsupported Visualforce remoting JSON value %T", decoded)
	}
}

func visualforceRemotingStringMapKey(key string) string {
	return string(vm.ValueString) + ":" + key
}

func (s *Server) handleVisualforcePageGet(w http.ResponseWriter, r *http.Request, parts []string) {
	s.renderVisualforceResponse(r.Context(), w, r.URL.RequestURI(), parts, nil, "", nil, visualforceRequestWantsPDF(r), r.Header)
}

func (s *Server) handleVisualforcePagePost(w http.ResponseWriter, r *http.Request, parts []string) {
	if writeStagedRejection(w, r) {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
		return
	}
	formValues, err := s.visualforcePostFormValues(w, r, parts)
	if err != nil {
		writeSalesforceError(w, errMalformedJSON, "failed to parse Visualforce form: "+err.Error())
		return
	}
	payload, err := s.verifyVisualforceRequestViewState(parts, formValues[visualforce.ViewStateFormFieldName()], formValues["__vf_csrf"])
	ajaxPayload := visualforce.ParseAjaxPayload(formValues)
	if errors.Is(err, errViewStateBeforeRestart) || errors.Is(err, visualforce.ErrViewStateTampered) {
		if !ajaxPayload.IsAjax && strings.Contains(r.Header.Get("Accept"), "text/html") {
			writeRefusedVisualforceForm(w, err, formValues)
			return
		}
	}
	if err != nil {
		writeVisualforcePostViewStateError(w, err)
		return
	}
	action := ajaxPayload.Action
	if ajaxPayload.IsAjax {
		s.renderVisualforceAjaxResponse(r.Context(), w, r.URL.RequestURI(), parts, payload, ajaxPayload, r.Header)
		return
	}
	s.renderVisualforceResponse(r.Context(), w, r.URL.RequestURI(), parts, payload, action, formValues, false, r.Header)
}

func writeVisualforcePostViewStateError(w http.ResponseWriter, err error) {
	if !writeVisualforceSecurityError(w, err) {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
	}
}

func (s *Server) verifyVisualforceRequestViewState(pageParts []string, encoded string, csrf string) (*visualforce.ViewStatePayload, error) {
	pageName := strings.TrimSpace(strings.Join(pageParts, "/"))
	if strings.TrimSpace(encoded) == "" {
		return nil, errors.New("missing Visualforce view state")
	}
	secret, err := s.visualforceViewStateSecretBytes()
	if err != nil {
		return nil, err
	}
	decoded, err := visualforce.DecodeViewState(encoded, secret)
	if err != nil {
		if s.openedBeforeRestart(encoded) {
			return nil, errViewStateBeforeRestart
		}
		return nil, err
	}
	if !strings.EqualFold(strings.TrimSpace(decoded.PageName), pageName) {
		return nil, errors.New("view state page mismatch")
	}
	if err := visualforce.VerifyViewStateCSRF(decoded, csrf); err != nil {
		return nil, err
	}
	return &decoded, nil
}

func (s *Server) visualforcePostFormValues(w http.ResponseWriter, r *http.Request, parts []string) (map[string]string, error) {
	if visualforceIsMultipartForm(r) {
		return s.visualforceMultipartPostFormValues(w, r, parts, true)
	}
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	return latestFormValues(r.PostForm), nil
}

func visualforceIsMultipartForm(r *http.Request) bool {
	if r == nil {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return false
	}
	return strings.EqualFold(mediaType, "multipart/form-data")
}

func (s *Server) visualforceMultipartPostFormValues(w http.ResponseWriter, r *http.Request, parts []string, cleanup bool) (map[string]string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(visualforce.MaxVisualforceUploadBytes+visualforce.MaxVisualforceHeaderBytes))
	err := r.ParseMultipartForm(int64(visualforce.MaxVisualforceHeaderBytes))
	if cleanup && r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		return nil, err
	}
	formValues := latestFormValues(r.PostForm)
	bindings, err := s.visualforceUploadBindings(parts)
	if err != nil {
		return nil, err
	}
	if len(bindings) == 0 {
		return formValues, nil
	}
	assignments, err := visualforce.BindInputFileUploadAssignments(r, bindings)
	if err != nil {
		return nil, err
	}
	for key, value := range assignments {
		if strings.TrimSpace(key) == "" {
			continue
		}
		formValues[key] = visualforceUploadAssignmentString(value)
	}
	return formValues, nil
}

func latestFormValues(values map[string][]string) map[string]string {
	formValues := make(map[string]string, len(values))
	for key, items := range values {
		value, ok := latestVisualforceFormValue(key, items)
		if ok {
			formValues[key] = value
		}
	}
	return formValues
}

func latestVisualforceFormValue(key string, items []string) (string, bool) {
	if len(items) == 0 {
		return "", false
	}
	if visualforceFormKeyUsesLastValue(key, items) {
		return items[len(items)-1], true
	}
	return strings.Join(items, ";"), true
}

func visualforceFormKeyUsesLastValue(key string, items []string) bool {
	switch key {
	case visualforce.ViewStateActionFieldName(), visualforce.ViewStateFormFieldName(), "__vf_csrf", "__vf_ajax", "__vf_rerender":
		return true
	}
	return len(items) == 2 && strings.EqualFold(strings.TrimSpace(items[0]), "false") && strings.EqualFold(strings.TrimSpace(items[1]), "true")
}

func (s *Server) visualforceUploadBindings(parts []string) ([]visualforce.InputFileUploadBinding, error) {
	pageName := strings.TrimSpace(strings.Join(parts, "/"))
	page, ok, err := lookupPageForRender(s.Source.Project, pageName)
	if err != nil || !ok {
		return nil, err
	}
	source, err := page.ReadMarkup()
	if err != nil {
		return nil, err
	}
	return visualforce.InputFileUploadBindingsFromMarkup(source)
}

func visualforceUploadAssignmentString(value any) string {
	switch typed := value.(type) {
	case []byte:
		return string(typed)
	case string:
		return typed
	case int64:
		return strconv.FormatInt(typed, 10)
	case int:
		return strconv.Itoa(typed)
	default:
		return fmt.Sprint(typed)
	}
}

func (s *Server) renderVisualforceResponse(ctx context.Context, w http.ResponseWriter, pageURL string, parts []string, viewState *visualforce.ViewStatePayload, action string, formValues map[string]string, forcePDF bool, requestHeaders ...http.Header) {
	w.Header().Del("Content-Type")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	result, err := s.renderVisualforceResult(ctx, w, pageURL, parts, viewState, action, formValues, false, requestHeaders...)
	if err != nil {
		writeVisualforceRenderError(w, err, result)
		return
	}
	if result.RedirectURL != "" {
		applyVisualforceRequestResponse(w, result)
		status := http.StatusFound
		if !result.Redirect {
			status = http.StatusSeeOther
		}
		w.Header().Set("Location", result.RedirectURL)
		w.WriteHeader(status)
		return
	}
	var headerOptions visualforce.VisualforcePageHeaderOptions
	if result.HeaderOptions != nil {
		headerOptions = *result.HeaderOptions
	} else {
		headerOptions, err = s.visualforcePageHeaderOptions(parts)
		if err != nil {
			writeVisualforceRenderError(w, err, result)
			return
		}
	}
	if forcePDF || strings.EqualFold(strings.TrimSpace(result.RenderAs), "pdf") {
		if err := visualforce.CheckVisualforcePDFHTMLResponseSize(len(result.HTML)); err != nil {
			writeVisualforceRenderError(w, err, result)
			return
		}
		render := func(w http.ResponseWriter) {
			pdf, err := visualforce.RenderPDFContent(ctx, result.HTML, "/apex/"+strings.TrimSpace(strings.Join(parts, "/")))
			if err != nil {
				writeVisualforceRenderError(w, err, result)
				return
			}
			if err := visualforce.CheckVisualforcePDFSize(len(pdf)); err != nil {
				writeVisualforceRenderError(w, err, result)
				return
			}
			contentType := "application/pdf"
			if strings.EqualFold(strings.TrimSpace(result.RenderAs), "pdf") {
				contentType += ";charset=utf-8"
			}
			applyVisualforcePageHeaders(w.Header(), headerOptions, contentType)
			applyVisualforceRequestResponse(w, result)
			_, _ = w.Write(pdf)
		}
		if reply, ok := w.(*pendingResponse); ok {
			reply.render = render
		} else {
			render(w)
		}
		return
	}
	contentType := "text/html; charset=utf-8"
	if result.Error == nil && strings.TrimSpace(result.RenderAs) == "" {
		contentType = "text/html;charset=utf-8"
	}
	applyVisualforcePageHeaders(w.Header(), headerOptions, contentType)
	applyVisualforceRequestResponse(w, result)
	secret, err := s.visualforceViewStateSecretBytes()
	if err != nil {
		writeVisualforceSecurityError(w, err)
		return
	}
	htmlOut := injectVisualforceCSRF(result.HTML, result.ViewState, secret)
	if err := visualforce.CheckVisualforceResponseSize(len(htmlOut)); err != nil {
		writeVisualforceRenderError(w, err, result)
		return
	}
	fmt.Fprint(w, s.withReloadNotice(htmlOut))
}

func visualforceRequestWantsPDF(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("renderAs")), "pdf")
}

func (s *Server) visualforcePageHeaderOptions(parts []string) (visualforce.VisualforcePageHeaderOptions, error) {
	pageName := strings.TrimSpace(strings.Join(parts, "/"))
	page, ok, err := lookupPageForPreview(s.Source.Project, pageName)
	if err != nil || !ok {
		return visualforce.VisualforcePageHeaderOptions{}, err
	}
	source, err := page.ReadMarkup()
	if err != nil {
		return visualforce.VisualforcePageHeaderOptions{}, err
	}
	return visualforce.VisualforcePageHeaderOptionsFromMarkup(source)
}

func applyVisualforcePageHeaders(header http.Header, options visualforce.VisualforcePageHeaderOptions, defaultContentType string) {
	header.Del("Content-Type")
	if strings.TrimSpace(defaultContentType) != "" {
		header.Set("Content-Type", defaultContentType)
	}
	options.Apply(header, time.Now())
}

// Controller header writes override the markup's defaults. These two cache
// values are the exact native authorization and request context response controls; other values retain the
// controller's text rather than guessing a wider native cache policy.
func applyVisualforceRequestResponse(w http.ResponseWriter, result visualforce.PageRenderResult) {
	for name, value := range result.Headers {
		if strings.EqualFold(name, "Cache-Control") {
			switch value {
			case "no-store":
				value = "no-cache,must-revalidate,max-age=0,no-store,private"
			case "private, max-age=0":
				value = "private,max-age=0"
			}
		}
		w.Header().Set(name, value)
	}
	for _, value := range result.Cookies {
		cookie := &http.Cookie{
			Name:     "apex__" + value.Name,
			Value:    value.Value,
			Path:     value.Path,
			Secure:   value.Secure,
			HttpOnly: value.HTTPOnly,
		}
		if value.MaxAge > 0 {
			cookie.MaxAge = value.MaxAge
		} else if value.MaxAge == 0 {
			// Native request control cookie_zero_age removes the browser cookie.
			// net/http uses a negative MaxAge to emit Max-Age=0.
			cookie.MaxAge = -1
		}
		http.SetCookie(w, cookie)
	}
}

func (s *Server) renderVisualforceAjaxResponse(ctx context.Context, w http.ResponseWriter, pageURL string, parts []string, viewState *visualforce.ViewStatePayload, payload visualforce.AjaxPayload, requestHeaders ...http.Header) {
	w.Header().Del("Content-Type")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	result, err := s.renderVisualforceResult(ctx, w, pageURL, parts, viewState, payload.Action, payload.SubmittedFields, true, requestHeaders...)
	var response visualforce.PartialResponse
	if err != nil {
		var actionError *vm.UIActionError
		if !errors.As(err, &actionError) {
			writeVisualforceRenderError(w, err, result)
			return
		}
		response = visualforce.NewPartialResponse("", "", nil)
		response.Error = actionError.Message
		if location, _, _ := strings.Cut(actionError.StackTraceString(), "\n"); location != "" {
			// Captured AJAX action exceptions retain the originating Apex
			// line with column 1 in the page caption, independently of the
			// VM's statement column. Keep the message on its own display line.
			if column := strings.LastIndex(location, ", column "); column >= 0 {
				location = location[:column] + ", column 1"
			}
			response.Error = fmt.Sprintf("%s\nError is in expression '%s' in page %s: %s",
				actionError.Message, payload.Action, strings.ToLower(strings.Join(parts, "/")), location)
		}
	} else {
		response = visualforce.NewPartialResponse(result.HTML, result.ViewState, payload.RerenderTargets)
	}
	if result.RedirectURL != "" {
		response.Redirect = result.RedirectURL
	}
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(response); err != nil {
		writeSalesforceError(w, errUnsupportedFeature, err.Error())
		return
	}
	if err := visualforce.CheckVisualforceResponseSize(body.Len()); err != nil {
		writeVisualforceRenderError(w, err, result)
		return
	}
	applyVisualforceRequestResponse(w, result)
	_, _ = w.Write(body.Bytes())
}

var errVisualforceUnknownPage = errors.New("unknown Visualforce page")

func (s *Server) renderVisualforceResult(ctx context.Context, w http.ResponseWriter, pageURL string, parts []string, viewState *visualforce.ViewStatePayload, action string, formValues map[string]string, htmlFragment bool, requestHeaders ...http.Header) (visualforce.PageRenderResult, error) {
	pageName := strings.TrimSpace(strings.Join(parts, "/"))
	page, ok, err := lookupPageForPreview(s.Source.Project, pageName)
	if err != nil {
		return visualforce.PageRenderResult{}, err
	}
	if !ok {
		return visualforce.PageRenderResult{}, errVisualforceUnknownPage
	}
	executionUser, err := s.visualforceHTMLExecutionUser()
	if err != nil {
		return visualforce.PageRenderResult{}, err
	}
	if diag := visualforceExpressionDiagnostic(page); diag != nil {
		return visualforce.PageRenderResult{HTML: visualforceRenderErrorOverlay(diag), Error: diag}, nil
	}

	// A controller can submit work from its constructor as well as an action.
	org := s.Org.CloneCopyOnWrite()
	machine, setupErr := s.visualforceRequestRuntimeForOrg(w, &org)
	if setupErr != nil {
		return visualforce.PageRenderResult{}, setupErr
	}
	machine.SetCurrentUser(executionUser)
	machine.SetRequestAccess(true)
	vfIndex, err := visualforce.LoadProjectForPageRender(s.Source.Project, pageName, true)
	if err != nil {
		return visualforce.PageRenderResult{}, err
	}
	visualforce.SetVMRenderEnvironment(machine, s.Source.Project)
	defer visualforce.ClearVMRenderEnvironment(machine)

	secret, err := s.visualforceViewStateSecretBytes()
	if err != nil {
		return visualforce.PageRenderResult{}, err
	}
	var remoteAccess *vm.DataAccess
	req := visualforce.PageRenderRequest{
		RemoteAccess: func() *vm.DataAccess {
			if remoteAccess == nil {
				remoteAccess = s.accessForUser(executionUser, page.APIVersion)
			}
			return remoteAccess
		},
		Project:         s.Source.Project,
		VFIndex:         vfIndex,
		ProjectViews:    &s.projectViews,
		Org:             machine.Org,
		Machine:         machine,
		PageName:        pageName,
		PageURL:         strings.TrimSpace(pageURL),
		ViewState:       viewState,
		FormValues:      formValues,
		Action:          action,
		HTMLFragment:    htmlFragment,
		Debug:           true,
		ViewStateSecret: secret,
	}
	if len(requestHeaders) != 0 {
		req.RequestHeaders = make(map[string]string, len(requestHeaders[0]))
		for name := range requestHeaders[0] {
			req.RequestHeaders[name] = requestHeaders[0].Get(name)
		}
	}
	if req.PageURL == "" {
		req.PageURL = "/apex/" + pageName
	}
	lightningUnavailable := false
	if cfg, ok, err := s.lightningBootstrapConfigLocked(ctx); err != nil {
		lightningUnavailable = true
	} else if ok {
		cfg.PageReference = visualforcePageReference(pageName, req.PageURL)
		req.LightningBootstrap = cfg
	}
	// RenderPage stages its own views, including on nested renders.
	call := s.beginApexAction(machine, nil)
	result, err := visualforce.RenderPage(req)
	// An action exception ends the transaction. Keep the existing behavior
	// for diagnostics produced later by the local HTML renderer.
	var actionErr *vm.UIActionError
	var apexErr *vm.RuntimeError
	failed := errors.As(err, &actionErr) || errors.As(err, &apexErr)
	if commitErr := call.finish(failed); commitErr != nil {
		return result, commitErr
	}
	if !failed {
		if s.Store == nil && viewState == nil && !machine.HasPendingAsyncWork() && s.Org.SameLocalJobs(machine.Org) {
			s.installOrg(*machine.Org)
		} else if commitErr := call.commit(s.persistApexCallOrg); commitErr != nil {
			return result, &visualforceSaveError{commitErr}
		} else {
			call.drain()
		}
	}
	if err != nil && result.Error != nil {
		enrichVisualforceRenderError(result.Error, page)
		if result.HTML != "" {
			result.HTML = visualforceRenderErrorOverlay(result.Error)
		}
	}
	if err != nil && result.HTML == "" {
		if result.Error != nil {
			return result, result.Error
		}
		return result, err
	}
	if result.HTML == "" {
		return result, errors.New("empty Visualforce render result")
	}
	if lightningUnavailable && result.Metrics.ComponentCounts["apex:includelightning"] > 0 {
		result.HTML = injectLocalLightningUnavailableNotice(result.HTML)
	}
	return result, nil
}

func (s *Server) visualforceHTMLExecutionUser() (storage.Record, error) {
	if s == nil || s.Org == nil {
		return storage.Record{}, errors.New("Visualforce HTML requires a configured execution user and org")
	}
	userID := storage.ID(strings.TrimSpace(string(s.VisualforceHTMLUserID)))
	if userID == "" {
		return storage.Record{}, errors.New("Visualforce HTML execution user is not configured")
	}
	users, ok := s.Org.Objects["User"]
	if !ok {
		return storage.Record{}, errors.New("Visualforce HTML execution user is unknown")
	}
	user, ok := users.Records[userID]
	if !ok || user.ID != userID || (user.Object != "" && !strings.EqualFold(user.Object, "User")) {
		return storage.Record{}, errors.New("Visualforce HTML execution user is unknown")
	}
	for fieldName := range user.Fields {
		if fieldName == "Id" {
			continue
		}
		if strings.EqualFold(strings.SplitN(fieldName, ".", 2)[0], "Id") {
			return storage.Record{}, errors.New("Visualforce HTML execution user has conflicting identity")
		}
	}
	for fieldName, isNull := range user.ExplicitNulls {
		if isNull && strings.EqualFold(fieldName, "Id") {
			return storage.Record{}, errors.New("Visualforce HTML execution user has conflicting identity")
		}
	}
	for relationship := range user.Children {
		if strings.EqualFold(relationship, "Id") {
			return storage.Record{}, errors.New("Visualforce HTML execution user has conflicting identity")
		}
	}
	if fieldID, ok := user.GetField("Id"); ok {
		storedFieldID := storage.ID("")
		switch fieldID.Kind {
		case storage.ValueID:
			storedFieldID = fieldID.ID
		case storage.ValueString:
			storedFieldID = storage.ID(fieldID.String)
		default:
			return storage.Record{}, errors.New("Visualforce HTML execution user has conflicting identity")
		}
		if storedFieldID != user.ID {
			return storage.Record{}, errors.New("Visualforce HTML execution user has conflicting identity")
		}
	}
	return user, nil
}

func injectLocalLightningUnavailableNotice(htmlText string) string {
	if strings.Contains(htmlText, "Lightning Out is not available in local Visualforce preview") {
		return htmlText
	}
	notice := localLightningUnavailableNotice()
	if idx := strings.Index(strings.ToLower(htmlText), "<body>"); idx >= 0 {
		insertAt := idx + len("<body>")
		return htmlText[:insertAt] + notice + htmlText[insertAt:]
	}
	return notice + htmlText
}

func visualforcePageReference(pageName, pageURL string) map[string]any {
	return map[string]any{
		"type": "standard__webPage",
		"attributes": map[string]any{
			"url": pageURL,
		},
		"state": map[string]string{
			"pageName": pageName,
		},
	}
}

func localLightningUnavailableNotice() string {
	return `<div class="glade-vf-lightning-notice" style="margin:1rem;padding:0.75rem 1rem;border:1px solid #c9c9c9;background:#fff8e6;font:14px/1.4 system-ui,sans-serif;">` +
		"Lightning Out is not available in local Visualforce preview. The page markup renders, but $Lightning components will not boot." +
		`</div>`
}

type visualforceSaveError struct{ error }

func writeVisualforceRenderError(w http.ResponseWriter, err error, result visualforce.PageRenderResult) {
	var saveErr *visualforceSaveError
	if errors.As(err, &saveErr) {
		writeSalesforceError(w, errStoreFailure, saveErr.Error())
		return
	}
	var controllerFailure *vm.StandardControllerPageError
	if errors.As(err, &controllerFailure) {
		// API59/67 r_add_ctor_null_member exposes only this generic page
		// failure, with HTTP500; do not infer or publish an Apex exception.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "<!DOCTYPE html><html><body><h1>"+html.EscapeString(controllerFailure.Error())+"</h1></body></html>")
		return
	}
	if writeVisualforceSecurityError(w, err) {
		return
	}
	var serviceError *visualforce.PageRenderingServiceError
	if errors.As(err, &serviceError) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<html><body>"+html.EscapeString(serviceError.Error())+"</body></html>")
		return
	}
	var flowError *visualforce.FlowInputBindingError
	if errors.As(err, &flowError) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `<html><body><div id="errorBody">`+html.EscapeString(flowError.Error())+`</div></body></html>`)
		return
	}
	if errors.Is(err, errVisualforceUnknownPage) {
		writeSalesforceError(w, errUnknownEndpoint, "unknown Visualforce page")
		return
	}
	if result.Error != nil {
		writeSalesforceError(w, errUnsupportedFeature, result.Error.Error())
		return
	}
	writeSalesforceError(w, errUnsupportedFeature, err.Error())
}

func visualforceExpressionDiagnostic(page visualforce.Page) *visualforce.RenderError {
	source, err := page.ReadMarkup()
	if err != nil {
		return nil
	}
	tree, err := visualforce.ParseMarkupTree(source)
	if err != nil {
		return &visualforce.RenderError{Message: "parse Visualforce markup: " + err.Error(), File: page.File}
	}
	return firstVisualforceExpressionDiagnostic(tree, page.File)
}

func enrichVisualforceRenderError(renderErr *visualforce.RenderError, page visualforce.Page) {
	if renderErr == nil {
		return
	}
	if strings.TrimSpace(renderErr.File) == "" {
		renderErr.File = page.File
	}
	if strings.TrimSpace(renderErr.Expr) != "" {
		return
	}
	if diag := visualforceExpressionDiagnostic(page); diag != nil {
		renderErr.Expr = diag.Expr
		if renderErr.Line == 0 {
			renderErr.Line = diag.Line
		}
		if renderErr.Column == 0 {
			renderErr.Column = diag.Column
		}
	}
}

func firstVisualforceExpressionDiagnostic(node *visualforce.MarkupNode, pageFile string) *visualforce.RenderError {
	if node == nil {
		return nil
	}
	for _, raw := range node.Attributes {
		if diag := expressionDiagnosticFromTemplate(raw, pageFile, node.Line, node.Column); diag != nil {
			return diag
		}
	}
	if node.Type == visualforce.MarkupNodeText {
		if diag := expressionDiagnosticFromTemplate(node.Text, pageFile, node.Line, node.Column); diag != nil {
			return diag
		}
	}
	for _, child := range node.Children {
		if diag := firstVisualforceExpressionDiagnostic(child, pageFile); diag != nil {
			return diag
		}
	}
	return nil
}

func expressionDiagnosticFromTemplate(raw string, pageFile string, line int, column int) *visualforce.RenderError {
	for _, expr := range visualforceExpressions(raw) {
		if msg := incompleteVisualforceExpressionMessage(expr); msg != "" {
			return &visualforce.RenderError{Message: msg, File: pageFile, Line: line, Column: column, Expr: expr}
		}
		if _, err := visualforce.EvaluateExpression(expr, &visualforce.ExpressionContext{}); err != nil {
			return &visualforce.RenderError{Message: "malformed Visualforce expression: " + err.Error(), File: pageFile, Line: line, Column: column, Expr: expr}
		}
	}
	return nil
}

func visualforceExpressions(raw string) []string {
	expressions := []string{}
	for offset := 0; offset < len(raw); {
		start := strings.Index(raw[offset:], "{!")
		if start < 0 {
			break
		}
		start += offset
		end := visualforceExpressionEnd(raw, start+2)
		if end < 0 {
			break
		}
		if expr := strings.TrimSpace(raw[start+2 : end]); expr != "" {
			expressions = append(expressions, expr)
		}
		offset = end + 1
	}
	return expressions
}

func visualforceExpressionEnd(raw string, offset int) int {
	var quote byte
	escaped := false
	for i := offset; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			continue
		}
		if ch == '}' {
			return i
		}
	}
	return -1
}

func incompleteVisualforceExpressionMessage(expr string) string {
	expr = strings.TrimSpace(expr)
	for _, op := range []string{"&&", "||", "==", "!=", ">=", "<=", "+", "-", "*", "/", ">", "<"} {
		if strings.HasSuffix(expr, op) {
			return "malformed Visualforce expression: missing right operand after " + op
		}
	}
	return ""
}

func visualforceRenderErrorOverlay(err *visualforce.RenderError) string {
	if err == nil {
		return ""
	}
	msg := html.EscapeString(err.Message)
	file := html.EscapeString(err.File)
	expr := html.EscapeString(err.Expr)
	loc := ""
	if err.Line > 0 {
		loc = fmt.Sprintf(":%d", err.Line)
		if err.Column > 0 {
			loc += fmt.Sprintf(":%d", err.Column)
		}
	}
	return `<!DOCTYPE html><html><head><title>Visualforce Error</title><style>body{font-family:system-ui;background:#1e1e1e;color:#eee;margin:0;padding:1rem}.overlay{border:1px solid #c00;background:#2a1212;padding:1rem;border-radius:4px}code{color:#ffb4b4}</style></head><body><div class="overlay"><h1>Visualforce render error</h1><p>` + msg + `</p>` +
		func() string {
			if file == "" {
				return ""
			}
			return `<p><code>` + file + html.EscapeString(loc) + `</code></p>`
		}() +
		func() string {
			if expr == "" {
				return ""
			}
			return `<p>Expression: <code>` + expr + `</code></p>`
		}() +
		`</div></body></html>`
}

func injectVisualforceCSRF(htmlText, encodedViewState string, secret []byte) string {
	if strings.TrimSpace(encodedViewState) == "" || strings.Contains(htmlText, `name="__vf_csrf"`) {
		return htmlText
	}
	payload, err := visualforce.DecodeViewState(encodedViewState, secret)
	if err != nil || strings.TrimSpace(payload.CSRF) == "" {
		return htmlText
	}
	field := `<input type="hidden" name="__vf_csrf" value="` + htmlAttrEscape(payload.CSRF) + `" />`
	return visualforce.InjectFormFields(htmlText, field)
}

var errVisualforceViewStateKey = errors.New("Visualforce view-state key unavailable")

func writeVisualforceSecurityError(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, errVisualforceViewStateKey) && !errors.Is(err, visualforce.ErrViewStateEntropy) {
		return false
	}
	writeSalesforceError(w, errStoreFailure, "failed to initialize Visualforce view-state security")
	return true
}

func newVisualforceViewStateSecret(reader io.Reader) ([]byte, error) {
	secret := make([]byte, 32)
	if _, err := io.ReadFull(reader, secret); err != nil {
		return nil, fmt.Errorf("%w: %v", errVisualforceViewStateKey, err)
	}
	return secret, nil
}

func (s *Server) visualforceViewStateSecretBytes() ([]byte, error) {
	// ServeHTTP already holds s.mu. Use a separate mutex to avoid reentrant
	// locking and to keep direct test/renderer callers safe too.
	s.visualforceViewStateMu.Lock()
	defer s.visualforceViewStateMu.Unlock()
	if len(s.visualforceViewStateSecret) > 0 {
		return s.visualforceViewStateSecret, nil
	}
	secret, err := newVisualforceViewStateSecret(rand.Reader)
	if err != nil {
		return nil, err
	}
	s.visualforceViewStateSecret = secret
	return s.visualforceViewStateSecret, nil
}

func htmlAttrEscape(raw string) string {
	raw = strings.ReplaceAll(raw, "&", "&amp;")
	raw = strings.ReplaceAll(raw, `"`, "&quot;")
	return raw
}

func (s *Server) visualforceRuntime() (*vm.VM, error) {
	working := s.ensureLocalOrg().CloneCopyOnWrite()
	return s.visualforceRuntimeForOrg(&working)
}

func (s *Server) visualforceRuntimeForOrg(org *storage.OrgState) (*vm.VM, error) {
	if s.runtimeErr != nil {
		return nil, fmt.Errorf("Visualforce runtime setup failed: %w", s.runtimeErr)
	}
	var machine *vm.VM
	if s.runtime != nil {
		machine = s.runtime.CloneRuntime(nil)
	} else if s.Index != nil {
		var err error
		machine, err = apextest.NewProjectRuntimeForRequest(*s.Index)
		if err != nil {
			return nil, fmt.Errorf("Visualforce runtime setup failed: %w", err)
		}
	} else {
		machine = vm.New(nil)
	}
	if org == nil {
		empty := storage.NewOrgState()
		org = &empty
		s.Org = org
	}
	machine.SetOrg(org)
	namespace := ""
	if s.Source.Project.Namespace != "" {
		namespace = s.Source.Project.Namespace
	} else if s.Index != nil {
		namespace = s.Index.Project.Namespace
	} else {
		namespace = org.Namespace
	}
	if strings.TrimSpace(namespace) != "" {
		machine.SetCurrentNamespace(namespace)
	}
	return machine, nil
}

func lookupPageForRender(p project.Project, name string) (visualforce.Page, bool, error) {
	return lookupVisualforcePage(p, name, func(p project.Project) (visualforce.Index, error) {
		return visualforce.LoadProjectForPageRender(p, name, true)
	})
}

// Only preview diagnostics and response headers defer expression validation.
// Dispatch and upload callers use the strict lookupPageForRender path.
func lookupPageForPreview(p project.Project, name string) (visualforce.Page, bool, error) {
	return lookupVisualforcePage(p, name, func(p project.Project) (visualforce.Index, error) {
		return visualforce.LoadProjectForPageRender(p, name, false)
	})
}

func lookupVisualforcePage(p project.Project, name string, load func(project.Project) (visualforce.Index, error)) (visualforce.Page, bool, error) {
	if name == "" {
		return visualforce.Page{}, false, nil
	}
	idx, err := load(p)
	if err != nil {
		return visualforce.Page{}, false, err
	}
	page, ok := idx.Page(name)
	return page, ok, nil
}
