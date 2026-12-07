package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestToolingExecuteAnonymousPreservesDebugMessages(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	recorder := httptest.NewRecorder()
	source := "{\"anonymousBody\":\"Integer total = 0; for (Integer i = 0; i < 3; i++) { total += i; System.debug(total); } System.debug(Limits.getQueries());\"}"
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(source))
	handler.ServeHTTP(recorder, req)
	const response = "{\"column\":-1,\"compileProblem\":null,\"compiled\":true,\"exceptionMessage\":null,\"exceptionStackTrace\":null,\"line\":-1,\"logs\":\"0\\n1\\n3\\n0\",\"success\":true}\n"
	if recorder.Code != http.StatusOK || recorder.Body.String() != response {
		t.Fatalf("status = %d, response = %q", recorder.Code, recorder.Body.String())
	}
}

func BenchmarkToolingExecuteAnonymous(b *testing.B) {
	for _, workload := range []struct {
		name       string
		iterations int
	}{
		{"short", 1},
		{"loop", 2000},
	} {
		b.Run(workload.name, func(b *testing.B) {
			org := testOrg()
			handler := New(&org)
			source := "{\"anonymousBody\":\"Integer total = 0; for (Integer i = 0; i < " +
				strconv.Itoa(workload.iterations) +
				"; i++) { total += i; } System.debug(total);\"}"
			b.ReportAllocs()
			for b.Loop() {
				recorder := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(source))
				handler.ServeHTTP(recorder, req)
				if recorder.Code != http.StatusOK || !bytes.Contains(recorder.Body.Bytes(), []byte("\"success\":true")) {
					b.Fatal("Apex did not execute successfully")
				}
			}
		})
	}
}
