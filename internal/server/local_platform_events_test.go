package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/storage"
)

func TestLocalPlatformEventJournalTransport(t *testing.T) {
	host := newAsyncDrainHost(t, "67.0")
	action := func(method, tag string) *lwcbrowser.WireError {
		t.Helper()
		data, err := json.Marshal(map[string]string{"tag": tag})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "http://localhost/lightning/apex/AsyncCtrl/"+method, bytes.NewReader(data))
		req.RemoteAddr = "127.0.0.1:10001"
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		host.handler.ServeHTTP(resp, req)
		var body lwcbrowser.WireResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
			t.Fatalf("publish status %d body %s: %v", resp.Code, resp.Body.String(), err)
		}
		return body.Error
	}
	poll := func(channel, after, peer string) *httptest.ResponseRecorder {
		t.Helper()
		query := url.Values{"channel": {channel}, "after": {after}}
		req := httptest.NewRequest(http.MethodGet, "http://localhost/lightning/local/emp.json?"+query.Encode(), nil)
		req.RemoteAddr = peer
		resp := httptest.NewRecorder()
		host.handler.ServeHTTP(resp, req)
		return resp
	}
	channel := "/event/AsyncEvt__e"
	const localPeer = "127.0.0.1:10002"
	for _, tc := range []struct {
		channel, after, peer string
		status               int
	}{
		{"/topic/AsyncEvt__e", "-1", localPeer, http.StatusBadRequest},
		{channel, "-3", localPeer, http.StatusBadRequest},
		{"/event/Unknown__e", "-1", localPeer, http.StatusNotFound},
		{channel, "-1", "192.0.2.1:10002", http.StatusForbidden},
	} {
		if resp := poll(tc.channel, tc.after, tc.peer); resp.Code != tc.status {
			t.Errorf("poll %q after %q from %q = %d, want %d", tc.channel, tc.after, tc.peer, resp.Code, tc.status)
		}
	}

	if err := action("pubEvent", "stored"); err != nil {
		t.Fatalf("publish failed: %+v", err)
	}
	if err := action("enqFailingEventJob", "failed-job"); err != nil {
		t.Fatalf("action that queued a failing publication = %+v", err)
	}
	failedAfterPublish := false
	for _, job := range host.org.Objects["AsyncApexJob"].Records {
		if job.Fields["Status"].String == "Failed" && strings.Contains(job.Fields["ExtendedStatus"].String, "event-job-fail") {
			failedAfterPublish = true
		}
	}
	if !failedAfterPublish {
		t.Fatal("queueable did not reach its controlled exception after publishing")
	}
	host.handler.Store = &failingStore{}
	if err := action("pubEvent", "store-failed"); err == nil || err.Type != "StoreFailure" {
		t.Fatalf("publish against failing store = %+v", err)
	}
	read := func(after string) localPlatformEventPoll {
		t.Helper()
		resp := poll(channel, after, localPeer)
		if resp.Code != http.StatusOK {
			t.Fatalf("poll status %d body %s", resp.Code, resp.Body.String())
		}
		var body localPlatformEventPoll
		if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body
	}
	replay := read("-2")
	if len(replay.Events) != 1 || replay.Latest != 1 || replay.Events[0].Data.Payload["Tag__c"] != "stored" {
		t.Fatalf("committed event replay = %+v", replay)
	}
	if events := read("-1").Events; len(events) != 0 {
		t.Fatalf("subscribe from tip replayed events: %+v", events)
	}

	for range localEventHistorySize {
		host.handler.recordLocalPlatformEvent(storage.Record{Object: "AsyncEvt__e", Fields: map[string]storage.Value{"Tag__c": storage.StringValue("bounded")}})
	}
	bounded := read("-2")
	if len(bounded.Events) != localEventHistorySize || bounded.Events[0].Data.Event.ReplayID != 2 {
		t.Fatalf("retained event history length %d with tip %d", len(bounded.Events), bounded.Latest)
	}
	field := host.org.Objects["AsyncEvt__e"].Definition.Fields["Tag__c"]
	field.Accessible = storage.BoolFlag(false)
	host.org.Objects["AsyncEvt__e"].Definition.Fields["Tag__c"] = field
	if payload := read("-2").Events[0].Data.Payload; payload["Tag__c"] != nil {
		t.Fatalf("unreadable event field appeared in payload: %+v", payload)
	}
}
