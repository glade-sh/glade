package server

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// Leave the most recent decoder read in the buffer until InputOffset tells
// us how much belonged to the document. Earlier chunks are fully consumed.
type jsonDocumentReader struct {
	*bufio.Reader
	pending              int
	offset, line, column int64
}

func (r *jsonDocumentReader) consume(n int) {
	data, _ := r.Peek(n)
	r.offset += int64(n)
	r.column += int64(n)
	if last := bytes.LastIndexByte(data, '\n'); last >= 0 {
		r.line += int64(bytes.Count(data, []byte{'\n'}))
		r.column = int64(n - last)
	}
	r.Discard(n)
}

func (r *jsonDocumentReader) Read(dst []byte) (int, error) {
	r.consume(r.pending)
	r.pending = 0
	if _, err := r.Peek(1); err != nil {
		return 0, err
	}
	data, _ := r.Peek(min(len(dst), r.Buffered()))
	r.pending = copy(dst, data)
	return r.pending, nil
}

type extraJSONValue struct{ line, column int64 }

func (e *extraJSONValue) Error() string {
	return fmt.Sprintf("Extra JSON in request found after deserialization at: [line:%d, column:%d]", e.line, e.column)
}

func decodeJSONReader(src io.Reader, dest any, configure func(*json.Decoder)) error {
	r := &jsonDocumentReader{Reader: bufio.NewReader(src), line: 1, column: 1}
	dec := json.NewDecoder(r)
	if configure != nil {
		configure(dec)
	}
	if err := dec.Decode(dest); err != nil {
		return err
	}
	r.consume(int(dec.InputOffset() - r.offset))
	for {
		if _, err := r.Peek(1); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		data, _ := r.Peek(r.Buffered())
		space := len(data) - len(bytes.TrimLeft(data, " \n\r\t"))
		r.consume(space)
		if space < len(data) {
			break
		}
	}

	// Delimiters, strings, and malformed tokens report their opening byte.
	// A scalar at EOF reports the native scanner's final absolute offset too.
	extra := &extraJSONValue{line: r.line, column: r.column + 1}
	suffix := json.NewDecoder(r.Reader)
	if configure != nil {
		configure(suffix)
	}
	value, err := suffix.Token()
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return err
	}
	if err == nil {
		switch value.(type) {
		case nil, bool, float64, json.Number:
			n := suffix.InputOffset()
			extra.column = r.column + n
			var tail [1]byte
			if count, _ := suffix.Buffered().Read(tail[:]); count == 0 {
				if _, err := r.Peek(1); err == io.EOF {
					extra.column += r.offset + n
				}
			}
		}
	}
	return extra
}

func decodeRequestJSONDocument(w http.ResponseWriter, r *http.Request, dest any) error {
	return decodeJSONReader(http.MaxBytesReader(w, r.Body, maxLocalRequestBodyBytes), dest, (*json.Decoder).UseNumber)
}

// The native parser diagnostic is observed on these mutation routes. Other
// handlers retain their existing single-document validation and error text.
func decodeRESTJSONDocument(r *http.Request, src io.Reader, dest any) error {
	if path, ok := strings.CutPrefix(r.URL.EscapedPath(), "/services/data/"); ok {
		version, route, found := strings.Cut(path, "/")
		if found && strings.HasPrefix(version, "v") && capturedRESTMajor(version) != 0 {
			switch r.Method {
			case http.MethodPost:
				switch route {
				case "sobjects/Account", "composite", "metadata/deployRequest", "tooling/sobjects/MetadataContainer":
					return decodeJSONReader(src, dest, nil)
				}
			case http.MethodPatch:
				if id, ok := strings.CutPrefix(route, "jobs/ingest/"); ok && id != "" && !strings.Contains(id, "/") {
					return decodeJSONReader(src, dest, nil)
				}
			}
		}
	}
	return decodeJSONDocument(json.NewDecoder(src), dest)
}

func decodeJSONDocument(decoder *json.Decoder, dest any) error {
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	_, err := decoder.Token()
	switch err {
	case io.EOF:
		return nil
	case nil:
		return errors.New("unexpected value after JSON document")
	default:
		return err
	}
}

// maxRequestBodyBytes bounds request bodies in public-demo mode.
const maxRequestBodyBytes int64 = 32 << 20

// maxStagedRequestBytes bounds the prefix read before taking the org lock.
const maxStagedRequestBytes int64 = maxRequestBodyBytes

// stageRequestBody reads bodies before taking the org lock, within either the
// route-specific limit or the global request-body limit.
func (s *Server) stageRequestBody(w http.ResponseWriter, r *http.Request) (func(), bool) {
	// HTTP/2 supplies a non-nil Body even when the stream ended with its
	// headers. That request reports ContentLength 0 and has nothing to stage;
	// HTTP/1 already gives such a request http.NoBody.
	if r.Body == nil || r.Body == http.NoBody || (!s.PublicDemo && r.Method == http.MethodHead) || (r.ProtoMajor >= 2 && r.ContentLength == 0) {
		return func() {}, true
	}
	s.bodySlotsOnce.Do(func() { s.bodySlots = make(chan struct{}, 16) })
	select {
	case s.bodySlots <- struct{}{}:
	default:
		http.Error(w, "server request capacity reached", http.StatusServiceUnavailable)
		return nil, false
	}
	releaseSlot := func() { <-s.bodySlots }
	var staged stagedRequestBody
	routeLimit, rejectDeclared, acceptsPrefix := s.requestBodyLimits(r, &staged)
	prefixOnly := routeLimit == 0 || routeLimit > maxStagedRequestBytes
	if s.PublicDemo && r.ContentLength > maxRequestBodyBytes {
		releaseSlot()
		writeRequestBodyTooLarge(w)
		return nil, false
	}
	controller := http.NewResponseController(w)
	deadline := time.Now().Add(5 * time.Second)
	if rejectDeclared && r.ContentLength > routeLimit {
		if s.PublicDemo && r.ProtoMajor == 1 && controller.SetReadDeadline(deadline) == nil {
			// Let HTTP/1 send the route response before draining the upload.
			// The transport resets the deadline if it reuses the connection.
			_ = controller.EnableFullDuplex()
		}
		// The handler checks ContentLength before reading. Keep that check and
		// its routing/error precedence, without waiting for an oversized body.
		r.Body = io.NopCloser(&emptyStagedBody{})
		return releaseSlot, true
	}
	// In local mode the handler enforces its wire limit across the prefix and tail.
	limit := routeLimit
	if prefixOnly {
		limit = maxStagedRequestBytes
	}
	deadlineSet := controller.SetReadDeadline(deadline) == nil
	clearDeadline := func() {
		if deadlineSet {
			_ = controller.SetReadDeadline(time.Time{})
			deadlineSet = false
		}
	}
	body, err := os.CreateTemp("", "glade-request-body-*")
	if err != nil {
		clearDeadline()
		releaseSlot()
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return nil, false
	}
	originalBody := r.Body
	// One extra byte distinguishes a complete body from a prefix and lets
	// the handler detect overflow on routes with a smaller limit.
	readBytes := limit + 1
	if s.PublicDemo && r.ContentLength > 0 {
		readBytes = min(readBytes, r.ContentLength)
	}
	transport := &stagingReader{Reader: originalBody}
	source := &io.LimitedReader{R: transport, N: readBytes}
	// A query-only rejection or a complete invalid JSON value can finish even
	// if the sender keeps the stream open. Preserve every byte read ahead so
	// dispatch still sees the original document and all limits include it.
	early := false
	if s.PublicDemo && staged.queryOnly {
		early = !acceptsPrefix(nil)
	}
	if s.PublicDemo && staged.jsonValue {
		reader := bufio.NewReaderSize(io.TeeReader(source, body), int(readBytes))
		var value json.RawMessage
		if json.NewDecoder(reader).Decode(&value) == nil && (r.ContentLength < 0 || readBytes-source.N < r.ContentLength) {
			early = !acceptsPrefix(io.NewSectionReader(body, 0, readBytes-source.N)) && staged.reject != nil
		}
	}
	if !early {
		_, err = io.CopyN(body, source, source.N)
	}
	n := readBytes - source.N
	// HTTP/1 may drain a partial body when writing the response. Delay that
	// drain until dispatch has finished using the request context.
	partialHTTP1 := s.PublicDemo && (n > limit || early) && r.ProtoMajor == 1 && deadlineSet
	if partialHTTP1 {
		_ = controller.EnableFullDuplex()
	} else if n <= limit {
		_ = originalBody.Close()
	}
	cleanup := func() {
		if partialHTTP1 {
			deadlineSet = controller.SetReadDeadline(time.Now()) == nil
			_ = originalBody.Close()
		}
		clearDeadline()
		_ = body.Close()
		_ = os.Remove(body.Name())
		releaseSlot()
	}
	// A transport error after a complete, invalid value does not supersede
	// its route error. A potentially successful unknown-length request still
	// needs the complete size before dispatch.
	checkTail := r.ContentLength < 0 && n > limit
	shortRead := err != nil && err != io.EOF && n > 0
	if !early && s.PublicDemo && acceptsPrefix != nil && (checkTail || shortRead) {
		// Checking a staged value may wait for org metadata. Charge the
		// transport deadline only while reading from the transport.
		remaining := time.Until(deadline)
		clearDeadline()
		accepted := acceptsPrefix(io.NewSectionReader(body, 0, n))
		if shortRead && !accepted && staged.complete {
			err = nil
		}
		if checkTail && accepted {
			deadlineSet = controller.SetReadDeadline(time.Now().Add(remaining)) == nil
			var tail int64
			tail, err = io.CopyN(io.Discard, transport, maxRequestBodyBytes+1-n)
			n += tail
		}
	}
	if s.PublicDemo && n > maxRequestBodyBytes {
		cleanup()
		writeRequestBodyTooLarge(w)
		return nil, false
	}
	if err == nil || err == io.EOF {
		_, err = body.Seek(0, io.SeekStart)
	}
	if err != nil {
		cleanup()
		writeSalesforceError(w, errMalformedJSON, err.Error())
		return nil, false
	}
	clearDeadline()
	if prefixOnly && n > limit {
		// Renew the read budget only when the handler reaches the transport tail.
		// Waiting for the org lock and reading the staged prefix consume no budget.
		tail := &stagedTailReader{reader: originalBody, start: func() {
			deadlineSet = controller.SetReadDeadline(time.Now().Add(5*time.Second)) == nil
		}}
		r.Body = io.NopCloser(io.MultiReader(body, tail))
	} else if staged.reject != nil {
		staged.ReadCloser = body
		r.Body = &staged
	} else {
		r.Body = body
	}
	return cleanup, true
}

// Preserve a rejection established against an org snapshot until normal
// dispatch has checked the caller and API version. A later change to the org
// cannot turn a request with an uncounted tail into a successful mutation.
type stagedRequestBody struct {
	io.ReadCloser
	complete  bool
	jsonValue bool
	queryOnly bool
	reject    func(http.ResponseWriter)
}

func writeStagedRejection(w http.ResponseWriter, r *http.Request) bool {
	if staged, ok := r.Body.(*stagedRequestBody); ok {
		staged.reject(w)
		return true
	}
	return false
}

// A JSON decoder can consume a value and its transport error in the same
// read. The byte counter must still see that error when it resumes the tail.
type stagingReader struct {
	io.Reader
	err error
}

func (r *stagingReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	n, err := r.Reader.Read(p)
	r.err = err
	return n, err
}

// stagedTailReader starts the transport deadline on its first read, after the
// caller has obtained the org lock and consumed the staged prefix.
type stagedTailReader struct {
	reader io.Reader
	start  func()
}

func (r *stagedTailReader) Read(p []byte) (int, error) {
	if r.start != nil {
		r.start()
		r.start = nil
	}
	return r.reader.Read(p)
}

// emptyStagedBody keeps Body non-nil for handlers that check it before their
// declared-length rejection.
type emptyStagedBody struct{}

func (*emptyStagedBody) Read([]byte) (int, error) { return 0, io.EOF }

// requestBodyLimits mirrors the handlers' wire limits. For a handler that
// accepts a prefix, check the staged input before reading its transport tail.
func (s *Server) requestBodyLimits(r *http.Request, staged *stagedRequestBody) (limit int64, rejectDeclared bool, acceptsPrefix func(io.Reader) bool) {
	parts := splitPath(r.URL.EscapedPath())
	if len(parts) >= 2 && parts[0] == "services" && parts[1] == "apexrest" {
		return maxLocalRequestBodyBytes, true, nil
	}
	if len(parts) >= 2 && parts[0] == "apex" && r.Method == http.MethodPost {
		if _, ok := visualforceRemotingPageParts(parts[1:]); ok {
			return visualforce.MaxVisualforceRemotingRequestBytes, false, nil
		}
		if _, ok := visualforceRemoteObjectsPageParts(parts[1:]); ok {
			return visualforce.MaxVisualforceRemotingRequestBytes, false, nil
		}
		contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		switch contentType {
		case "multipart/form-data":
			return visualforce.MaxVisualforceUploadBytes + visualforce.MaxVisualforceHeaderBytes, false, func(prefix io.Reader) bool {
				check := r.Clone(r.Context())
				check.MultipartForm = r.MultipartForm
				check.Body = io.NopCloser(prefix)
				s.mu.RLock()
				values, err := s.visualforceMultipartPostFormValues(nil, check, parts[1:], r.MultipartForm == nil)
				s.mu.RUnlock()
				switch {
				case err != nil:
					staged.reject = func(w http.ResponseWriter) {
						writeSalesforceError(w, errMalformedJSON, "failed to parse Visualforce form: "+err.Error())
					}
				default:
					staged.complete = true
					if _, err := s.verifyVisualforceRequestViewState(parts[1:], values[visualforce.ViewStateFormFieldName()], values["__vf_csrf"]); err != nil {
						staged.reject = func(w http.ResponseWriter) { writeVisualforcePostViewStateError(w, err) }
					}
				}
				return staged.reject == nil
			}
		case "application/x-www-form-urlencoded":
			// ParseForm applies this standard-library limit.
			return 10 << 20, false, nil
		}
	}
	if len(parts) >= 3 && parts[0] == "lightning" && r.Method == http.MethodPost {
		if parts[1] == "wire" {
			staged.jsonValue = true
			return 1 << 20, false, func(prefix io.Reader) bool {
				return s.acceptsLightningWirePrefix(r, parts[2], io.LimitReader(prefix, 1<<20), staged)
			}
		}
		if parts[1] == "apex" && len(parts) == 4 {
			staged.jsonValue = true
			return 1 << 20, false, func(prefix io.Reader) bool {
				params, err := readLightningApexParams(io.LimitReader(prefix, 1<<20))
				staged.complete = err == nil
				if err != nil {
					return false
				}
				s.mu.RLock()
				defer s.mu.RUnlock()
				return staged.acceptApex(s.bodyValidationServer(), r, parts[2], parts[3], params, false)
			}
		}
	}
	if len(parts) < 4 || parts[0] != "services" || parts[1] != "data" {
		return 0, false, nil
	}
	rest := parts[3:]
	if len(rest) >= 2 && rest[0] == "jobs" && rest[1] == "ingest" {
		switch {
		case len(rest) == 4 && rest[3] == "batches" && r.Method == http.MethodPut:
			return maxBulkIngestUploadBytes, true, nil
		case len(rest) == 2 && r.Method == http.MethodPost, len(rest) == 3 && r.Method == http.MethodPatch:
			return maxBulkIngestJobBodyBytes, true, nil
		}
	}
	if len(rest) == 2 && rest[0] == "ui-api" && rest[1] == "records" && r.Method == http.MethodPost {
		return maxLocalRequestBodyBytes, true, nil
	}
	if rest[0] == "composite" {
		// The generic decoder already rejects declared oversized bodies. Unknown
		// lengths must retain the base behavior and stream without that limit.
		if len(rest) == 1 && r.Method == http.MethodPost && r.ContentLength >= 0 {
			return maxLocalRequestBodyBytes, true, nil
		}
		// Tree and graph use different handlers and have no such limit.
		if len(rest) > 1 && rest[1] != "tree" && rest[1] != "graph" && r.Method != http.MethodGet {
			if r.Method == http.MethodDelete && len(rest) == 2 && rest[1] == "sobjects" {
				staged.queryOnly = true
				return maxLocalRequestBodyBytes, true, func(io.Reader) bool {
					s.mu.RLock()
					defer s.mu.RUnlock()
					check := s.bodyValidationServer()
					if check.Org == nil {
						org := storage.NewOrgState()
						check.Org = &org
					}
					reply, commits := check.prepareCompositeDelete(r)
					staged.complete = true // Collection DELETE takes its input from the query.
					if !commits {
						staged.reject = reply
					}
					return commits
				}
			}
			return maxLocalRequestBodyBytes, true, nil
		}
	}
	if len(rest) == 2 && rest[0] == "tooling" && rest[1] == "executeAnonymous" && r.Method == http.MethodPost && r.URL.Query().Get("anonymousBody") == "" {
		return maxLocalRequestBodyBytes, true, nil
	}
	if len(rest) >= 2 && rest[0] == "glade" {
		if len(rest) == 3 && rest[1] == "slack" && r.Method == http.MethodPost {
			return slackRequestLimit, true, nil
		}
		if r.Method == http.MethodPost && (rest[1] == "reset" || (rest[1] == "fixture" && len(rest) == 2)) {
			if rest[1] == "fixture" {
				staged.jsonValue = true
				return maxFixtureRequestBodyBytes, false, func(prefix io.Reader) bool {
					mode, err := requestedFixtureLoadMode(r)
					if err != nil {
						return false
					}
					fixture, err := storage.ReadFixture(http.MaxBytesReader(nil, io.NopCloser(prefix), maxFixtureRequestBodyBytes))
					if err != nil {
						return false
					}
					s.mu.RLock()
					staged.complete = true
					if s.Org != nil {
						_, err = s.prepareFixtureLoad(mode, fixture)
					}
					s.mu.RUnlock()
					if err != nil {
						staged.reject = func(w http.ResponseWriter) { writeSalesforceError(w, errInvalidFixture, err.Error()) }
					}
					return err == nil
				}
			}
			return maxLocalRequestBodyBytes, false, nil
		}
		if len(rest) >= 5 && rest[1] == "db-manager" && rest[2] == "objects" && rest[4] == "records" &&
			((len(rest) == 5 && r.Method == http.MethodPost) || (len(rest) == 6 && r.Method == http.MethodPatch)) {
			return maxLocalRequestBodyBytes, true, nil
		}
	}
	return 0, false, nil
}

// The caller holds the org read lock while checking the snapshot. Copy only
// the object index and detach records if a wire mutation writes to them.
func (s *Server) bodyValidationServer() *Server {
	check := &Server{Source: s.Source, Index: s.Index, runtime: s.runtime, runtimeErr: s.runtimeErr, LimitMode: s.LimitMode, LimitCaps: s.LimitCaps}
	if s.Org != nil {
		org := s.Org.CloneCopyOnWrite()
		check.Org = &org
	}
	return check
}

func (staged *stagedRequestBody) acceptApex(check *Server, r *http.Request, class, method string, params any, cacheable bool) bool {
	response := check.lightningApexResult(nil, r, class, method, params, cacheable, true)
	if response.Error != nil {
		staged.reject = func(w http.ResponseWriter) { writeWireJSON(w, response) }
	}
	return response.Error == nil
}

func (s *Server) acceptsLightningWirePrefix(r *http.Request, operation string, prefix io.Reader, staged *stagedRequestBody) bool {
	input, reject := decodeLightningWireDocument(operation, prefix)
	if reject != nil {
		return false
	}
	staged.complete = input != nil
	s.mu.RLock()
	defer s.mu.RUnlock()
	check := s.bodyValidationServer()
	// The check remembers names it looks up, under a read lock only.
	check.lightningObjects = maps.Clone(s.lightningObjects)
	if req, ok := input.(*lwcbrowser.WireApexRequest); ok {
		return staged.acceptApex(check, r, req.ClassName, req.Method, req.Params, req.Cacheable)
	}
	if input != nil {
		reply, rejected := check.lightningRecordReply(r, input)
		if rejected {
			staged.reject = reply
		}
		return !rejected
	}
	if lightningListWireHandler(operation) == nil {
		staged.complete = true
		staged.reject = func(w http.ResponseWriter) {
			writeSalesforceError(w, errUnknownEndpoint, "unknown lightning wire endpoint")
		}
		return false
	}
	var config map[string]any
	if json.NewDecoder(prefix).Decode(&config) != nil {
		return false
	}
	staged.complete = true
	var wireErr *lwcbrowser.WireError
	switch operation {
	case "deleteListInfo":
		_, _, wireErr = check.listDeleteTarget(check.Org, config)
	case "createListInfo", "updateListInfoByName", "updateListPreferences":
		_, wireErr = check.listWrite(operation, config, false)
	default:
		check.Org = check.lightningReadOrg()
		_, wireErr = check.listReadData(operation, config)
	}
	if wireErr != nil {
		staged.reject = func(w http.ResponseWriter) { writeListReadResponse(w, nil, wireErr) }
	}
	return wireErr == nil
}
