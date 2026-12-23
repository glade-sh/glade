package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/visualforce"
)

type case339CountBody struct {
	remaining, read int64
	prefix          string
}

func (b *case339CountBody) Read(p []byte) (int, error) {
	if b.remaining == 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > b.remaining {
		p = p[:b.remaining]
	}
	for i := range p {
		p[i] = ' '
	}
	if b.read < int64(len(b.prefix)) {
		copy(p, b.prefix[b.read:])
	}
	b.remaining -= int64(len(p))
	b.read += int64(len(p))
	return len(p), nil
}
func (b *case339CountBody) Close() error { return nil }

func TestCase339ReviewRouteStagingLimits(t *testing.T) {
	for _, version := range []string{"62.0", "67.0"} {
		prefix := "/services/data/v" + version
		for _, tc := range []struct {
			method, path, contentType string
			limit                     int64
		}{
			{"POST", prefix + "/composite/batch", "", maxLocalRequestBodyBytes},
			{"POST", prefix + "/glade/db-manager/objects/Account/records", "", maxLocalRequestBodyBytes},
			{"PATCH", prefix + "/glade/db-manager/objects/Account/records/123", "", maxLocalRequestBodyBytes},
			{"POST", prefix + "/glade/fixture", "", maxFixtureRequestBodyBytes},
			{"POST", prefix + "/glade/reset", "", maxLocalRequestBodyBytes},
			{"POST", prefix + "/tooling/executeAnonymous", "", maxLocalRequestBodyBytes},
			{"PUT", prefix + "/jobs/ingest/synthetic/batches", "text/csv", 32 << 20},
			{"POST", prefix + "/jobs/ingest", "application/json", 64 << 10},
			{"PATCH", prefix + "/jobs/ingest/synthetic", "application/json", 64 << 10},
			{"POST", "/services/apexrest/Synthetic", "", maxLocalRequestBodyBytes},
			{"POST", "/apex/Synthetic/remoting", "", visualforce.MaxVisualforceRemotingRequestBytes},
			{"POST", "/apex/Synthetic/remoteObjects", "", visualforce.MaxVisualforceRemotingRequestBytes},
			{"POST", "/apex/Synthetic", "multipart/form-data; boundary=x", visualforce.MaxVisualforceUploadBytes + visualforce.MaxVisualforceHeaderBytes},
			{"POST", "/lightning/wire/getRecord", "", 1 << 20},
			{"POST", "/lightning/apex/Synthetic/method", "", 1 << 20},
		} {
			t.Run(version+tc.path, func(t *testing.T) {
				b := &case339CountBody{remaining: tc.limit + 65536}
				req := httptest.NewRequest(tc.method, tc.path, nil)
				req.Body = b
				req.ContentLength = -1
				req.Header.Set("Content-Type", tc.contentType)
				s := &Server{}
				cleanup, ok := s.stageRequestBody(httptest.NewRecorder(), req)
				if !ok {
					t.Fatal("staging failed")
				}
				defer cleanup()
				if b.read > tc.limit+1 {
					t.Fatalf("staged %d bytes; route limit is %d", b.read, tc.limit)
				}
			})
		}
	}
}

func TestCase339ReviewRouteDeclaredOversize(t *testing.T) {
	for _, path := range []string{"/composite", "/composite/batch", "/glade/db-manager/objects/Account/records", "/tooling/executeAnonymous"} {
		t.Run(path, func(t *testing.T) {
			org := testOrg()
			s := New(&org)
			b := &case339CountBody{remaining: maxLocalRequestBodyBytes + 100}
			req := httptest.NewRequest(http.MethodPost, serverTestDataPath+path, nil)
			req.Body = b
			req.ContentLength = maxLocalRequestBodyBytes + 100
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != http.StatusRequestEntityTooLarge || b.read != 0 {
				t.Fatalf("status %d; read %d bytes, want 413 without reading: %s", rec.Code, b.read, rec.Body.String())
			}
		})
	}
}

const case339BulkPath = "/services/data/v67.0/jobs/ingest/synthetic/batches"

func checkCase339Body(t *testing.T, method, path string, size int64, known, public bool) {
	t.Helper()
	body := &case339CountBody{remaining: size, prefix: "{}"}
	req := httptest.NewRequest(method, path, nil)
	req.Body = body
	req.ContentLength = -1
	if known {
		req.ContentLength = size
	}
	rec := httptest.NewRecorder()
	org := testOrg()
	if path == "/lightning/wire/getRecord" {
		const id = "001000000000001AAA"
		addAccountForTest(&org, id, "Fixture")
		body.prefix = `{"recordId":"` + id + `","fields":["Account.Name"]}`
	}
	server := New(&org)
	server.PublicDemo = public
	cleanup, ok := server.stageRequestBody(rec, req)
	if ok {
		defer cleanup()
	}
	if public && size > 32<<20 {
		wantRead := int64(32<<20) + 1
		if known {
			wantRead = 0
		}
		if ok || rec.Code != http.StatusRequestEntityTooLarge || body.read != wantRead {
			t.Fatalf("%s %s (declared %d): status %d, read %d, want 413 after %d bytes", method, path, req.ContentLength, rec.Code, body.read, wantRead)
		}
		return
	}
	if !ok || body.read > (32<<20)+1 {
		t.Fatalf("%s %s (declared %d): status %d, staged %d", method, path, req.ContentLength, rec.Code, body.read)
	}
	if n, err := io.Copy(io.Discard, req.Body); err != nil || n != size {
		t.Fatalf("read %d of %d: %v", n, size, err)
	}
}

func TestCase339ReviewRouteBulkWireLimit(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, case339BulkPath, nil)
	if limit, declared, _ := (&Server{}).requestBodyLimits(req, &stagedRequestBody{}); limit != 112_500_000 || !declared {
		t.Fatalf("Bulk wire limit %d, declared check %t", limit, declared)
	}
	for _, known := range []bool{false, true} {
		for _, public := range []bool{false, true} {
			checkCase339Body(t, http.MethodPut, case339BulkPath, (32<<20)+100, known, public)
		}
	}
}

func TestCase339ReviewLocalModePreservesLargeBodies(t *testing.T) {
	for _, path := range []string{"/unknown", "/services/data/v62.0/composite/tree/Account", "/services/data/v67.0/composite/graph", case339BulkPath, "/services/async/67.0/job/synthetic/batch", "/services/data/v67.0/sobjects/Account"} {
		for _, known := range []bool{false, true} {
			for _, public := range []bool{false, true} {
				checkCase339Body(t, http.MethodPost, path, (32<<20)+100, known, public)
			}
		}
	}
}

func TestCase339ReviewGenericCompositePreservesLargeBody(t *testing.T) {
	for _, version := range []string{"60.0", "62.0", "65.0", "67.0"} {
		for _, known := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/known=%t", version, known), func(t *testing.T) {
				org := testOrg()
				server := New(&org)
				body := `{"ignored":"` + strings.Repeat("x", maxLocalRequestBodyBytes) + `","compositeRequest":[]}`
				req := httptest.NewRequest(http.MethodPost, "/services/data/v"+version+"/composite", strings.NewReader(body))
				if !known {
					req.ContentLength = -1
				}
				rec := httptest.NewRecorder()
				server.ServeHTTP(rec, req)
				if known {
					if rec.Code != http.StatusRequestEntityTooLarge {
						t.Fatalf("declared length: got %d: %s", rec.Code, rec.Body.String())
					}
				} else if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "compositeRequest is required") {
					t.Fatalf("unknown length: got %d: %s", rec.Code, rec.Body.String())
				}
			})
		}
	}
}

func TestCase339ReviewRouteVisualforceURLEncodedLimit(t *testing.T) {
	const limit = 10 << 20 // net/http.Request.ParseForm's default form limit.
	body := &case339CountBody{remaining: limit + 65536}
	req := httptest.NewRequest(http.MethodPost, "/apex/Synthetic", nil)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Body = body
	req.ContentLength = -1
	s := &Server{}
	cleanup, ok := s.stageRequestBody(httptest.NewRecorder(), req)
	if !ok {
		t.Fatal("staging failed")
	}
	defer cleanup()
	if body.read > limit+1 {
		t.Fatalf("staged %d bytes; form limit is %d", body.read, limit)
	}
}

func TestPublicDemoRequestBodyLimitRejectsDeclaredRoutes(t *testing.T) {
	for _, path := range []string{
		"/unknown", "/services/data/v67.0/composite/tree/Account", "/services/data/v67.0/composite/graph",
		case339BulkPath, "/services/async/67.0/job/synthetic/batch", "/services/data/v67.0/sobjects/Account",
		"/services/Soap/s/67.0/ignored",
	} {
		checkCase339Body(t, http.MethodPost, path, (32<<20)+100, true, true)
	}
}

func TestPublicDemoRequestBodyLimitRejectsUnknownLength(t *testing.T) {
	checkCase339Body(t, http.MethodPost, "/lightning/wire/getRecord", (32<<20)+100, false, true)
	checkCase339Body(t, http.MethodPost, "/services/data/v67.0/composite/tree/Account", (32<<20)+100, false, true)
}

func TestPublicDemoBulkJobRejectsAtRouteLimit(t *testing.T) {
	org := testOrg()
	s := New(&org)
	s.PublicDemo = true
	s.bulkIngestJobs = map[string]bulkIngestJob{"existing": {version: "61.0", operation: "update", state: "Open"}}
	for _, tc := range []struct {
		method, path string
		limit        int64
		status       int
		code, prefix string
	}{
		{http.MethodPost, "/services/data/v67.0/jobs/ingest", maxBulkIngestJobBodyBytes, 413, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPatch, "/services/data/v62.0/jobs/ingest/missing", maxBulkIngestJobBodyBytes, 413, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPatch, "/services/data/v61.0/jobs/ingest/existing", maxBulkIngestJobBodyBytes, 413, "REQUEST_LIMIT_EXCEEDED", ""},
		// Historical record-write routes now admit job updates at every captured API, so 61.0 meets the route limit like 62.0.
		{http.MethodPatch, "/services/data/v61.0/jobs/ingest/missing", maxBulkIngestJobBodyBytes, 413, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPost, "/apex/Synthetic/remoting", visualforce.MaxVisualforceRemotingRequestBytes, 400, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPost, "/apex/Synthetic/remoteObjects", visualforce.MaxVisualforceRemotingRequestBytes, 400, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPost, "/services/data/v67.0/ui-api/records", maxLocalRequestBodyBytes, 413, "REQUEST_LIMIT_EXCEEDED", ""},
		{http.MethodPost, "/lightning/wire/getPicklistValues", 1 << 20, 400, "MISSING_ARGUMENT", "{}"},
		{http.MethodPost, "/services/data/v67.0/glade/fixture", maxFixtureRequestBodyBytes, 400, "INVALID_FIXTURE", `{"objects":[{"name":"Account","records":[{"id":"invalid"}]}]}`},
		{http.MethodPost, "/services/data/v67.0/glade/fixture", 32 << 20, 413, "REQUEST_LIMIT_EXCEEDED", "{}"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			body := &case339CountBody{remaining: tc.limit + 1, prefix: tc.prefix}
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.ProtoMajor, req.ContentLength = 2, -1
			req.Body = io.NopCloser(io.MultiReader(body, iotest.ErrReader(context.DeadlineExceeded)))
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.code) || body.read != tc.limit+1 {
				t.Fatalf("got %d %s after %d bytes", rec.Code, rec.Body, body.read)
			}
		})
	}
	t.Run("complete invalid fixture with unavailable tail", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/glade/fixture", nil)
		req.ContentLength = -1
		value := strings.NewReader(`{"objects":[{"name":"Account","records":[{"id":"invalid"}]}]}`)
		req.Body = io.NopCloser(io.MultiReader(value, iotest.ErrReader(io.ErrUnexpectedEOF)))
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_FIXTURE") {
			t.Fatalf("got %d %s", rec.Code, rec.Body)
		}
	})
}

func TestPublicDemoRejectsUnfinishedHTTP1Body(t *testing.T) {
	local := httptest.NewServer(&Server{PublicDemo: true})
	defer local.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	reader, writer := io.Pipe()
	defer writer.Close()
	stop := context.AfterFunc(ctx, func() { _ = writer.CloseWithError(ctx.Err()) })
	defer stop()
	// Leave the upload open after the first byte over the public limit.
	body := io.MultiReader(&case339CountBody{remaining: (32 << 20) + 1}, reader)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, local.URL+"/unknown", body)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := local.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.ProtoMajor != 1 || resp.StatusCode != http.StatusRequestEntityTooLarge || ctx.Err() != nil {
		t.Fatalf("unfinished upload: %s %s, context %v", resp.Proto, resp.Status, ctx.Err())
	}
}

func TestPublicDemoRouteErrorWithUnreadUpload(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.PublicDemo = true
	defer handler.Close()
	server := httptest.NewServer(handler)
	defer server.Close()

	conn, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// The declared length exceeds the Slack preview limit. Hold back the
	// upload tail until the missing-app response is available.
	if _, err := fmt.Fprintf(conn, "POST /services/data/v67.0/glade/slack/Missing HTTP/1.1\r\nHost: localhost\r\nContent-Length: %d\r\n\r\n{}", slackRequestLimit+1); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatalf("read route error with an unfinished upload: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusNotFound || strings.TrimSpace(string(body)) != `[{"errorCode":"NOT_FOUND","message":"No local Slack app named Missing"}]` {
		t.Fatalf("response = %d %q (%v), want the missing Slack app error", resp.StatusCode, body, err)
	}
}

func TestPublicDemoRequestBodyLimitAllowsBoundaryBody(t *testing.T) {
	for _, known := range []bool{false, true} {
		checkCase339Body(t, http.MethodPost, case339BulkPath, 32<<20, known, true)
		checkCase339Body(t, http.MethodPut, case339BulkPath, 32<<20, known, true)
		checkCase339Body(t, http.MethodPut, case339BulkPath, (32<<20)+1, known, true)
	}
}

func TestPublicDemoPreservesPrefixErrors(t *testing.T) {
	for _, tc := range []struct {
		method, path, contentType, prefix string
		limit                             int64
		status                            int
		message                           string
	}{
		{"POST", "/lightning/wire/getObjectInfo", "", `{"objectApiName":"Account.Name"}`, 1 << 20, 403, "INSUFFICIENT_ACCESS"},
		{"POST", "/lightning/wire/getPicklistValues", "", "{}", 1 << 20, 400, "MISSING_ARGUMENT"},
		{"POST", "/lightning/wire/getPicklistValues", "", `{"fieldApiName":"Account.Name"}`, 1 << 20, 400, "INVALID_FIELD"},
		{"POST", "/lightning/wire/getRecordCreateDefaults", "", `{"objectApiName":"Account","optionalFields":["Name"]}`, 1 << 20, 400, "ILLEGAL_QUERY_PARAMETER_VALUE"},
		{"POST", "/lightning/wire/createListInfo", "", "{}", 1 << 20, 200, "INSUFFICIENT_ACCESS"},
		{"POST", "/lightning/wire/updateListInfoByName", "", "{}", 1 << 20, 200, "INSUFFICIENT_ACCESS"},
		{"POST", "/lightning/wire/updateListPreferences", "", "{}", 1 << 20, 200, "INSUFFICIENT_ACCESS"},
		{"POST", "/lightning/wire/getListInfoByName", "", `{"objectApiName":"Account","listViewApiName":"Missing"}`, 1 << 20, 200, "NOT_FOUND"},
		{"POST", "/lightning/wire/apex", "", `{"className":"Synthetic","method":"action","params":[]}`, 1 << 20, 200, "InvalidParameterValueException"},
		{"POST", "/lightning/apex/Synthetic/action", "", `{"params":[]}`, 1 << 20, 200, "InvalidParameterValueException"},
		{"POST", "/apex/Synthetic", "multipart/form-data; boundary=x", "--x\r\nContent-Disposition: form-data; name=\"" + visualforce.ViewStateFormFieldName() + "\"\r\n\r\ninvalid\r\n--x--\r\n", visualforce.MaxVisualforceUploadBytes + visualforce.MaxVisualforceHeaderBytes, 501, "invalid view state"},
		{"POST", "/lightning/wire/deleteListInfo", "", "{}", 1 << 20, 200, "INSUFFICIENT_ACCESS"},
		{"POST", "/apex/Synthetic", "multipart/form-data; boundary=x", "--x--\r\n", visualforce.MaxVisualforceUploadBytes + visualforce.MaxVisualforceHeaderBytes, 501, "missing Visualforce view state"},
		{"POST", "/services/data/v67.0/glade/fixture", "", `{"objects":[{"name":"Account","records":[{"id":"invalid"}]}]}`, maxFixtureRequestBodyBytes, 400, "INVALID_FIXTURE"},
		{"POST", "/lightning/wire/getRecord", "", "{", 1 << 20, 200, "invalid getRecord wire request"},
		{"POST", "/lightning/wire/getRecord", "", "", 1 << 20, 200, "invalid getRecord wire request"},
		{"POST", "/lightning/wire/getRecord", "", "[]", 1 << 20, 200, "invalid getRecord wire request"},
		{"POST", "/apex/Synthetic", "multipart/form-data", "", visualforce.MaxVisualforceUploadBytes + visualforce.MaxVisualforceHeaderBytes, 400, "no multipart boundary"},
		{"DELETE", "/services/data/v67.0/composite/sobjects", "", "", maxLocalRequestBodyBytes, 400, "ids query parameter is required"},
		{"POST", "/services/data/v67.0/glade/fixture?mode=invalid", "", "", maxFixtureRequestBodyBytes, 400, "unknown fixture load mode"},
		{"POST", "/lightning/wire/getObjectInfo", "", `{"objectApiName":"Missing__c"}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/getObjectInfos", "", `{"objectApiNames":["Missing__c"]}`, 1 << 20, 200, `"statusCode":404`},
		{"POST", "/lightning/wire/getPicklistValuesByRecordType", "", `{"objectApiName":"Missing__c"}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/getRecord", "", `{"recordId":"001000000000999AAA","fields":["Account.Name"]}`, 1 << 20, 200, "NOT_FOUND"},
		{"POST", "/lightning/wire/getRecordUi", "", `{"recordIds":["001000000000999AAA"]}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/recordPickerSearch", "", `{"objectApiName":"Missing__c"}`, 1 << 20, 200, "object not found"},
		{"POST", "/lightning/wire/getRecords", "", `{"records":[{"recordIds":["001000000000999AAA"],"fields":["Account.Name"]}]}`, 1 << 20, 200, `"statusCode":404`},
		{"POST", "/lightning/wire/getLayout", "", `{"objectApiName":"Missing__c"}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/createRecord", "", `{"apiName":"Missing__c"}`, 1 << 20, 200, "object not found"},
		{"POST", "/lightning/wire/updateRecord", "", `{"fields":{"Id":"001000000000999AAA"}}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/deleteRecord", "", `{"recordId":"001000000000999AAA"}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/wire/unknownAdapter", "", "{}", 1 << 20, 404, "unknown lightning wire endpoint"},
		{"POST", "/lightning/wire/apex", "", `{"className":"Synthetic","method":"action"}`, 1 << 20, 200, "error"},
		{"POST", "/lightning/apex/Synthetic/action", "", "{}", 1 << 20, 200, "error"},
		{"DELETE", "/services/data/v67.0/composite/sobjects?ids=001000000000999AAA", "", "", maxLocalRequestBodyBytes, 200, `"success":false`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			send := func(public bool) (*httptest.ResponseRecorder, int64) {
				org := testOrg()
				s := New(&org)
				s.PublicDemo = public
				req := httptest.NewRequest(tc.method, tc.path, nil)
				req.Header.Set("Content-Type", tc.contentType)
				req.ContentLength = -1
				body := &case339CountBody{remaining: tc.limit + 2, prefix: tc.prefix}
				req.Body = io.NopCloser(io.MultiReader(body, iotest.ErrReader(context.DeadlineExceeded)))
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, req)
				return rec, body.read
			}
			want, _ := send(false)
			got, read := send(true)
			if want.Code != tc.status || !strings.Contains(want.Body.String(), tc.message) {
				t.Fatalf("local mode returned %d %s, want %s", want.Code, want.Body, tc.message)
			}
			if got.Code != want.Code || got.Body.String() != want.Body.String() || read > tc.limit+1 {
				t.Fatalf("got %d %s after %d bytes, want %d %s", got.Code, got.Body, read, want.Code, want.Body)
			}
		})
	}
}

func TestPublicDemoAcceptsCompleteDeclaredBody(t *testing.T) {
	org := testOrg()
	s := New(&org)
	s.PublicDemo = true
	req := httptest.NewRequest(http.MethodPost, "/lightning/wire/getListInfosByName", strings.NewReader("{}"))
	req.Body = io.NopCloser(io.MultiReader(req.Body, iotest.ErrReader(io.ErrUnexpectedEOF)))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"results":[]`) {
		t.Fatalf("complete declared JSON: got %d %s", rec.Code, rec.Body)
	}
}

func TestPublicDemoShortBodyKeepsCompletedRouteError(t *testing.T) {
	org := testOrg()
	s := New(&org)
	s.PublicDemo = true
	for _, tc := range []struct{ value, code string }{
		{`{"fieldApiName":"Account.Name"}`, "INVALID_FIELD"},
		{`{"fieldApiName":`, "JSON_PARSER_ERROR"},
	} {
		req := httptest.NewRequest(http.MethodPost, "/lightning/wire/getPicklistValues", nil)
		req.ContentLength = -1
		req.Body = io.NopCloser(io.MultiReader(strings.NewReader(tc.value), iotest.ErrReader(io.ErrUnexpectedEOF)))
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.code) {
			t.Fatalf("got %d %s, want %s", rec.Code, rec.Body, tc.code)
		}
	}
}

func TestPublicFixtureCountsTailBeforeSaving(t *testing.T) {
	for _, size := range []int64{maxFixtureRequestBodyBytes, maxFixtureRequestBodyBytes + 1, 32 << 20, (32 << 20) + 1} {
		org := testOrg()
		store := &memoryStore{}
		s := NewWithStore(&org, store)
		s.PublicDemo = true
		req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture", nil)
		req.ContentLength = -1
		req.Body = &case339CountBody{remaining: size, prefix: "{}"}
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		wantStatus, wantSaves := http.StatusOK, 1
		if size > maxFixtureRequestBodyBytes {
			wantStatus, wantSaves = http.StatusRequestEntityTooLarge, 0
		}
		if rec.Code != wantStatus || store.saves != wantSaves {
			t.Fatalf("%d bytes: status %d, saves %d", size, rec.Code, store.saves)
		}
	}
}

func TestPublicRecordValidationDoesNotWaitForOpenTail(t *testing.T) {
	for _, known := range []bool{false, true} {
		t.Run(fmt.Sprint(known), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				org := testOrg()
				s := New(&org)
				s.PublicDemo = true
				reader, writer := io.Pipe()
				defer writer.Close()
				req := httptest.NewRequest(http.MethodPost, "/lightning/wire/getRecord", reader)
				req.ProtoMajor, req.ContentLength = 2, -1
				if known {
					req.ContentLength = 1024
				}
				rec := httptest.NewRecorder()
				done := make(chan struct{})
				go func() { s.ServeHTTP(rec, req); close(done) }()
				if _, err := io.WriteString(writer, `{"recordId":"001000000000999AAA","fields":["Account.Name"]}`); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				select {
				case <-done:
					if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "NOT_FOUND") {
						t.Fatalf("missing record response = %d %s", rec.Code, rec.Body)
					}
				default:
					t.Fatal("missing record waited for the open tail")
				}
			})
		})
	}
}

func TestPublicValidMutationCountsTailBeforeCommit(t *testing.T) {
	const id = "001000000000001AAA"
	for _, tc := range []struct{ method, path, value string }{
		{http.MethodPost, "/lightning/wire/deleteRecord", `{"recordId":"` + id + `"}`},
		{http.MethodDelete, "/services/data/v67.0/composite/sobjects?ids=" + id, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			for _, size := range []int64{maxRequestBodyBytes, maxRequestBodyBytes + 1} {
				org := testOrg()
				addAccountForTest(&org, id, "Fixture")
				s := New(&org)
				s.PublicDemo = true
				req := httptest.NewRequest(tc.method, tc.path, nil)
				req.ContentLength = -1
				body := &case339CountBody{remaining: size, prefix: tc.value}
				req.Body = body
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, req)
				wantStatus := http.StatusOK
				if size > maxRequestBodyBytes {
					wantStatus = http.StatusRequestEntityTooLarge
				}
				record := s.Org.Objects["Account"].Records[id]
				if rec.Code != wantStatus || record.System.IsDeleted != (size == maxRequestBodyBytes) || body.read != size {
					t.Fatalf("size %d: status %d, deleted %v, consumed %d", size, rec.Code, record.System.IsDeleted, body.read)
				}
			}
		})
	}
}
