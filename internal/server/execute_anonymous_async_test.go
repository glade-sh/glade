package server

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestExecuteAnonymousCommittedCallbacks(t *testing.T) {
	testExecuteAnonymousAsync(t, "a_enq2_q", "a_soql201_b", "a_fsoql150_fin")
}

func TestExecuteAnonymousDeferredFutures(t *testing.T) {
	testExecuteAnonymousAsync(t, "a_getters_f", "a_soql201_f")
}

func testExecuteAnonymousAsync(t *testing.T, cases ...string) {
	t.Helper()
	const fixture = "../apextest/testdata/conformance/async_limit_messages"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	want := make(map[string]string)
	for _, line := range strings.Split(read("org.tsv"), "\n") {
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) == 4 && fields[1] == "68.0" && fields[2] == "anonymous" {
			want[fields[0]] = fields[3]
		}
	}
	const classDir = "force-app/main/default/classes"
	files := make(map[string]string)
	for _, class := range []string{"AsyncFinHost", "AsyncFin", "AsyncNoop", "AsyncProbe"} {
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			body := read(filepath.Join(classDir, class+"__A__"+suffix))
			files["classes/"+class+"68"+suffix] = strings.NewReplacer("__A__", "68", "__API__", "68.0").Replace(body)
		}
	}
	for _, id := range cases {
		for _, route := range []string{"Tooling", "SOAP"} {
			t.Run(id+"/"+route, func(t *testing.T) {
				host := newAsyncDrainHostWithFiles(t, "68.0", files)
				host.handler.LimitCaps = vm.LimitCaps{}
				storage.EnsureStandardObject(host.org, "AsyncApexJob")
				storage.EnsureStandardObject(host.org, "ApexClass")
				tooling := func(source string) string {
					t.Helper()
					query := url.Values{"anonymousBody": {source}}
					req := httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), nil)
					rec := httptest.NewRecorder()
					host.handler.ServeHTTP(rec, req)
					var result struct {
						Compiled bool
						Success  bool
						Logs     string
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.Compiled || !result.Success {
						t.Errorf("Tooling response = %d %s (%v)", rec.Code, rec.Body.String(), err)
					}
					return result.Logs
				}
				tooling(read("seeds/one.apex"))
				submit := "String obs;\n" + read("sources/"+id+".anonymous.apex") +
					"\ninsert new Account(Name = 'ASYNC-SUBMIT');"
				submit = strings.ReplaceAll(submit, "__A__", "68")
				savesBefore := host.store.saves
				if route == "Tooling" {
					tooling(submit)
				} else {
					var body bytes.Buffer
					body.WriteString("<Envelope><Body><executeAnonymous><String>")
					if err := xml.EscapeText(&body, []byte(submit)); err != nil {
						t.Fatal(err)
					}
					body.WriteString("</String></executeAnonymous></Body></Envelope>")
					rec := httptest.NewRecorder()
					host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, strings.Replace(soapApexTestPath, "65.0", "68.0", 1), &body))
					if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<success>true</success>") {
						t.Errorf("SOAP response = %d %s", rec.Code, rec.Body.String())
					}
				}
				if got := host.store.saves - savesBefore; got != 1 {
					t.Fatalf("submission saved %d times, want caller and callback in one save", got)
				}
				// Reload the store snapshot so the follow-up proves persistence.
				*host.org = host.store.last.Clone()
				post := "String obs;\n" + read("sources/"+id+".post.apex") + "\nSystem.debug(obs);"
				logs := tooling(strings.ReplaceAll(post, "__A__", "68"))
				if expected := want[id]; expected == "" || logs != expected {
					t.Errorf("follow-up observation = %q, native = %q", logs, expected)
				}
				tooling("System.assertEquals(1, [SELECT count() FROM Account WHERE Name = 'ASYNC-SUBMIT']);")
			})
		}
	}
}

func TestExecuteAnonymousMixedCallbackLogs(t *testing.T) {
	host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
		"classes/AsyncMarkers.cls": `public class AsyncMarkers implements Queueable {
			public void execute(QueueableContext ctx) { System.debug('QUEUE-MARKER'); }
			@future public static void later() { System.debug('FUTURE-MARKER'); }
		}`,
		"classes/AsyncMarkers.cls-meta.xml": `<ApexClass><apiVersion>67.0</apiVersion></ApexClass>`,
	})
	source := "System.enqueueJob(new AsyncMarkers()); AsyncMarkers.later();"
	query := url.Values{"anonymousBody": {source}}
	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/executeAnonymous?"+query.Encode(), nil))
	var result struct {
		Success bool
		Logs    string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.Success {
		t.Fatalf("Tooling response = %d %s (%v)", rec.Code, rec.Body.String(), err)
	}
	if !strings.Contains(result.Logs, "QUEUE-MARKER") || !strings.Contains(result.Logs, "FUTURE-MARKER") {
		t.Fatalf("mixed callback logs = %q, want both markers", result.Logs)
	}
}
