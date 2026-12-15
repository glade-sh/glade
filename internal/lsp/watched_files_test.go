package lsp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

type recordingRefresher struct {
	mu       sync.Mutex
	requests []RefreshRequest
	root     string
}

func (r *recordingRefresher) refresh(_ context.Context, request RefreshRequest) (Base, error) {
	r.mu.Lock()
	r.requests = append(r.requests, request)
	r.mu.Unlock()
	p, err := project.Load(r.root)
	if err != nil {
		return Base{}, err
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema.Schema{})
	return Base{Index: index, Project: p, Artifacts: &artifacts}, nil
}

func (r *recordingRefresher) snapshot() []RefreshRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RefreshRequest(nil), r.requests...)
}

func (r *recordingRefresher) waitFor(t *testing.T, n int) []RefreshRequest {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if got := r.snapshot(); len(got) >= n {
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("refreshes = %d, want %d", len(r.snapshot()), n)
	return nil
}

func watchedServe(t *testing.T, sources map[string]string) (*Handler, *recordingRefresher, map[string]DocumentURI, *serveClient) {
	t.Helper()
	p, uris := overlayServeProject(t, sources)
	h := overlayServeHandler(t, p, plainOverlayAnalysis)
	r := &recordingRefresher{root: p.Root}
	h.SetRefresher(r.refresh)
	return h, r, uris, startServe(t, h)
}

func watchedMessage(events ...FileEvent) map[string]any {
	return map[string]any{"method": "workspace/didChangeWatchedFiles", "params": DidChangeWatchedFilesParams{Changes: events}}
}

func TestWatchedFilesRegistrationNeedsCapability(t *testing.T) {
	for _, supported := range []bool{false, true} {
		t.Run(strconv.FormatBool(supported), func(t *testing.T) {
			c := startServe(t, NewHandler(sampleIndex(t)))
			caps := map[string]any{}
			if supported {
				caps = map[string]any{"workspace": map[string]any{"didChangeWatchedFiles": map[string]any{"dynamicRegistration": true}}}
			}
			c.send(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{"capabilities": caps}})
			c.mustNext(5 * time.Second)
			c.send(map[string]any{"method": "initialized", "params": map[string]any{}})
			m, ok := c.next(300 * time.Millisecond)
			if !supported {
				if ok {
					t.Fatalf("registration sent without the capability: %v", m)
				}
				return
			}
			if !ok {
				t.Fatal("no registration request")
			}
			var method, id string
			_ = json.Unmarshal(m["method"], &method)
			_ = json.Unmarshal(m["id"], &id)
			if method != "client/registerCapability" || id != watchRegistrationID {
				t.Fatalf("registration = %v", m)
			}
			// The client's response to our request gets no reply.
			c.send(map[string]any{"id": watchRegistrationID, "result": nil})
			if m, ok := c.next(300 * time.Millisecond); ok {
				t.Fatalf("answered a client response: %v", m)
			}
		})
	}
}

func TestWatchedFilesDropSaveEchoAndRefreshExternalChange(t *testing.T) {
	_, r, uris, c := watchedServe(t, map[string]string{"First": "public class First {}"})
	path := pathFromURI(uris["First"])
	c.send(watchedMessage(FileEvent{URI: uris["First"], Type: fileChanged}, FileEvent{URI: uriFromPath(path + "-meta.xml"), Type: fileChanged}))
	time.Sleep(watchQuiet + 300*time.Millisecond)
	if got := r.snapshot(); len(got) != 0 {
		t.Fatalf("unchanged file refreshed: %#v", got)
	}
	if err := os.WriteFile(path, []byte("public class First { void added() {} }"), 0644); err != nil {
		t.Fatal(err)
	}
	c.send(watchedMessage(FileEvent{URI: uris["First"], Type: fileChanged}))
	got := r.waitFor(t, 1)
	if len(got[0].Changed) != 1 || got[0].Changed[0] != path || len(got[0].Created) != 0 || len(got[0].Deleted) != 0 {
		t.Fatalf("request = %#v", got[0])
	}
	// Ignored directories never refresh.
	c.send(watchedMessage(FileEvent{URI: uriFromPath(filepath.Join(filepath.Dir(path), ".glade", "x.cls")), Type: fileCreated}))
	time.Sleep(watchQuiet + 300*time.Millisecond)
	if got := r.snapshot(); len(got) != 1 {
		t.Fatalf("ignored path refreshed: %#v", got)
	}
}

func TestWatchedCreateAndDeleteAreClassified(t *testing.T) {
	_, r, uris, c := watchedServe(t, map[string]string{"First": "public class First {}", "Second": "public class Second {}"})
	second := pathFromURI(uris["Second"])
	created := filepath.Join(filepath.Dir(second), "Third.cls")
	if err := os.WriteFile(created, []byte("public class Third {}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(second); err != nil {
		t.Fatal(err)
	}
	c.send(watchedMessage(FileEvent{URI: uriFromPath(created), Type: fileCreated}, FileEvent{URI: uris["Second"], Type: fileDeleted}))
	got := r.waitFor(t, 1)
	if len(got) != 1 || len(got[0].Created) != 1 || got[0].Created[0] != created || len(got[0].Deleted) != 1 || got[0].Deleted[0] != second {
		t.Fatalf("requests = %#v", got)
	}
}

func TestWatchedBurstYieldsOneRefresh(t *testing.T) {
	_, r, uris, c := watchedServe(t, map[string]string{"First": "public class First {}"})
	dir := filepath.Dir(pathFromURI(uris["First"]))
	for i := 0; i < 200; i++ {
		c.send(watchedMessage(FileEvent{URI: uriFromPath(filepath.Join(dir, "Burst"+strconv.Itoa(i)+".cls")), Type: fileCreated}))
	}
	got := r.waitFor(t, 1)
	time.Sleep(watchQuiet + 300*time.Millisecond)
	if got = r.snapshot(); len(got) != 1 || len(got[0].Created) != 200 {
		t.Fatalf("burst refreshes = %d", len(got))
	}
}

func TestExternalChangeUnderDirtyBufferKeepsOverlay(t *testing.T) {
	h, r, uris, c := watchedServe(t, map[string]string{"First": "public class First {}"})
	uri := uris["First"]
	path := pathFromURI(uri)
	c.send(openMessage(uri, "public class First {}"))
	buffer := "public class First { void buffered() {} }"
	c.send(changeMessage(uri, 2, buffer))
	if err := os.WriteFile(path, []byte("public class First { void external() {} }"), 0644); err != nil {
		t.Fatal(err)
	}
	c.send(watchedMessage(FileEvent{URI: uri, Type: fileChanged}))
	r.waitFor(t, 1)
	doc := openDocument{Path: path, Text: buffer}
	doc.Digest = sha256.Sum256([]byte(buffer))
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		g := h.gen.Load()
		if g.overlay != nil && g.baseSeq == h.baseGen.Load().seq && reflects(g, doc) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("dirty buffer lost its overlay after an external change")
}

func TestWatchedDiskFixClearsCanonicalDiagnosticsWhileAliasKeepsBufferError(t *testing.T) {
	const clean = "public class App {}"
	const broken = "public class App { void run() { Integer x = 'wrong'; } }"
	_, _, uris, c := watchedServe(t, map[string]string{"App": clean})
	uri := uris["App"]
	alias := DocumentURI(strings.TrimSuffix(string(uri), "App.cls") + "%41pp.cls")
	changeDisk := func(text string) {
		t.Helper()
		if err := os.WriteFile(pathFromURI(uri), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		c.send(watchedMessage(FileEvent{URI: uri, Type: fileChanged}))
	}
	changeDisk(broken)
	diskErrors, ok := publishCount(t, c.mustNext(10*time.Second), uri)
	if !ok || diskErrors != 1 {
		t.Fatal("expected the disk error on the canonical URI")
	}
	c.send(openMessage(alias, broken))
	bufferErrors, ok := publishCount(t, c.mustNext(10*time.Second), alias)
	if !ok || bufferErrors != 1 {
		t.Fatal("expected the buffer error on the alias")
	}

	changeDisk(clean)
	if err := c.stdin.Close(); err != nil {
		t.Fatal(err)
	}
	// EOF flushes the watched-file refresh. Keep the last publish per URI,
	// just as the editor does.
	for raw := range c.out {
		var msg map[string]json.RawMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		if n, ok := publishCount(t, msg, uri); ok {
			diskErrors = n
		}
		if n, ok := publishCount(t, msg, alias); ok {
			bufferErrors = n
		}
	}
	if err := <-c.served; err != nil {
		t.Fatal(err)
	}
	if diskErrors != 0 || bufferErrors != 1 {
		t.Fatalf("after disk fix: canonical has %d diagnostics, alias has %d; want 0 and 1", diskErrors, bufferErrors)
	}
}

func TestClosingCanonicalURIUsesDiskDiagnosticsBeforeOverlayRefresh(t *testing.T) {
	const clean = "public class App {}"
	p, uris := overlayServeProject(t, map[string]string{"App": clean})
	h := overlayServeHandler(t, p, plainOverlayAnalysis)
	t.Cleanup(h.parser.Close)
	uri := uris["App"]
	alias := DocumentURI(strings.TrimSuffix(string(uri), "App.cls") + "%41pp.cls")
	overlayOpen(h, alias, clean)
	broken := "public class App { void run() { Integer x = 'wrong'; } }"
	if n := diagnosticsCount(t, overlayOpen(h, uri, broken)); n != 1 {
		t.Fatalf("open canonical URI has %d diagnostics, want 1", n)
	}
	h.applyClose(uri)
	if n := diagnosticsCount(t, h.currentDiagnostics(context.Background(), uri)); n != 0 {
		t.Fatalf("closed canonical URI has %d diagnostics, want 0", n)
	}
}

func TestWatchedDiskSyntaxErrorPublishesCanonicalURIWhileAliasIsOpen(t *testing.T) {
	const clean = "public class App {}"
	const broken = "public class App {"
	p, uris := overlayServeProject(t, map[string]string{"App": clean})
	h := overlayServeHandler(t, p, plainOverlayAnalysis)
	r := &recordingRefresher{root: p.Root}
	// Like the CLI loader, a single unparsable file keeps the semantic base.
	h.SetRefresher(func(ctx context.Context, request RefreshRequest) (Base, error) {
		if len(request.Changed) == 1 {
			if data, err := os.ReadFile(request.Changed[0]); err == nil && string(data) == broken {
				line := 1
				return Base{}, &ParseDiagnosticsError{Path: request.Changed[0], Digest: sha256.Sum256(data), Diagnostics: []diagnostic.Diagnostic{{File: request.Changed[0], Severity: diagnostic.Error, Message: "parse error", Range: &diagnostic.Range{}, NativeLine: &line}}}
			}
		}
		return r.refresh(ctx, request)
	})
	c := startServe(t, h)
	uri := uris["App"]
	alias := DocumentURI(strings.TrimSuffix(string(uri), "App.cls") + "%41pp.cls")
	c.send(openMessage(alias, clean))
	if n, ok := publishCount(t, c.mustNext(10*time.Second), alias); !ok || n != 0 {
		t.Fatal("expected a clean publish for the alias")
	}
	changeDisk := func(text string) {
		t.Helper()
		if err := os.WriteFile(pathFromURI(uri), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		c.send(watchedMessage(FileEvent{URI: uri, Type: fileChanged}))
	}
	changeDisk(broken)
	if n, ok := publishCount(t, c.mustNext(10*time.Second), uri); !ok || n == 0 {
		t.Fatal("expected the disk syntax error on the closed canonical URI")
	}
	changeDisk(clean)
	if err := c.stdin.Close(); err != nil {
		t.Fatal(err)
	}
	canonical, aliasErrors := -1, 0
	for raw := range c.out {
		var msg map[string]json.RawMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		if n, ok := publishCount(t, msg, uri); ok {
			canonical = n
		}
		if n, ok := publishCount(t, msg, alias); ok {
			aliasErrors = n
		}
	}
	if err := <-c.served; err != nil {
		t.Fatal(err)
	}
	if canonical != 0 || aliasErrors != 0 {
		t.Fatalf("after disk fix: canonical has %d diagnostics, alias has %d; want 0 and 0", canonical, aliasErrors)
	}
}

func TestWatchedFlowPublishesAndClearsDiagnostic(t *testing.T) {
	_, refresher, _, client := watchedServe(t, nil)
	manifest := `{"packageDirectories":[{"path":"classes"}],"sourceApiVersion":"50.0"}`
	if err := os.WriteFile(filepath.Join(refresher.root, "sfdx-project.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	// The Rel_EM1–EM3 captures reject this property on a Contact after-save email action.
	const prefix = "<Flow><apiVersion>50.0</apiVersion>" +
		"<start><object>Contact</object><triggerType>RecordAfterSave</triggerType></start>" +
		"<actionCalls><actionType>emailSimple</actionType>"
	for _, suffix := range []string{".FloW", ".flow-Meta.XML"} {
		path := filepath.Join(refresher.root, "classes", "Probe"+suffix)
		uri := uriFromPath(path)
		for _, property := range []string{"<flowTransactionModel>CurrentTransaction</flowTransactionModel>", ""} {
			if err := os.WriteFile(path, []byte(prefix+property+"</actionCalls></Flow>"), 0600); err != nil {
				t.Fatal(err)
			}
			client.send(watchedMessage(FileEvent{URI: uri, Type: fileChanged}))
			var published PublishDiagnosticsParams
			if err := json.Unmarshal(client.mustNext(10 * time.Second)["params"], &published); err != nil {
				t.Fatal(err)
			}
			if published.URI != uri {
				t.Fatalf("published on %s, want %s", published.URI, uri)
			}
			if property == "" {
				if len(published.Diagnostics) != 0 {
					t.Fatalf("repair left diagnostics: %+v", published.Diagnostics)
				}
				continue
			}
			point := Position{}
			if ds := published.Diagnostics; len(ds) != 1 || ds[0].Code != "GLADEFLOWPROPERTY001" || ds[0].Message != "Property 'flowTransactionModel' not valid in version 50.0" || ds[0].Range != (Range{Start: point, End: point}) {
				t.Fatalf("Flow diagnostic: %+v", ds)
			}
		}
	}
}
