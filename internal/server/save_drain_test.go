package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func apexSource(name, kind, body string) map[string]string {
	folder, ext, meta := "classes", ".cls", "ApexClass"
	if kind == "trigger" {
		folder, ext, meta = "triggers", ".trigger", "ApexTrigger"
	}
	path := folder + "/" + name + ext
	return map[string]string{path: body, path + "-meta.xml": fmt.Sprintf(`<%s><apiVersion>62.0</apiVersion><status>Active</status></%s>`, meta, meta)}
}

func joinSources(sources ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, source := range sources {
		for path, body := range source {
			out[path] = body
		}
	}
	return out
}

// A save ends although its trigger starts a chain without end. The chain stops
// at the same count as one that an Apex call of the local server starts.
func TestSaveEndsWithEndlessQueueableChain(t *testing.T) {
	for _, route := range []string{"rest", "anonymous"} {
		t.Run(route, func(t *testing.T) {
			if route == "rest" {
				needsApexInSaves(t)
			}
			host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(
				apexSource("Again", "class", `public class Again implements Queueable {
					public void execute(QueueableContext c) { System.enqueueJob(new Again()); }
				}`),
				apexSource("StartChain", "trigger", `trigger StartChain on Account (after insert) { System.enqueueJob(new Again()); }`)))
			storage.EnsureStandardObject(host.org, "AsyncApexJob")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			req := httptest.NewRequest(http.MethodPost, "/services/data/v62.0/sobjects/Account/", strings.NewReader(`{"Name":"A"}`))
			if route == "anonymous" {
				req = httptest.NewRequest(http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous/?anonymousBody="+url.QueryEscape("insert new Account(Name='A');"), nil)
			}
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			host.handler.ServeHTTP(rec, req.WithContext(ctx))
			if !strings.Contains(rec.Body.String(), `"success":true`) || ctx.Err() != nil {
				t.Fatalf("save = HTTP %d, %.300s (%v)", rec.Code, rec.Body.String(), ctx.Err())
			}
			if len(host.org.Objects["Account"].Records) != 1 {
				t.Fatal("the save did not keep its record")
			}
			count := map[string]int{}
			for _, job := range host.org.Objects["AsyncApexJob"].Records {
				status := job.Fields["Status"].String
				if count[status]++; status == "Failed" && !strings.Contains(job.Fields["ExtendedStatus"].String, "100 callbacks") {
					t.Errorf("failed job says %q", job.Fields["ExtendedStatus"].String)
				}
			}
			if count["Completed"] != 100 || count["Failed"] != 1 || len(count) != 2 {
				t.Errorf("jobs %v, want 100 completed and the next one failed", count)
			}
		})
	}
}
