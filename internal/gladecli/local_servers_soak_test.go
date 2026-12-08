package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/server"
)

const soakCompletionPrefix = "    return MathUtil."
const soakDraft = "public class SoakDraft {\n" +
	"  public Integer revision() {\n" +
	soakCompletionPrefix + "add(%d, 2);\n" +
	"  }\n" +
	"}\n"

// Run with GLADE_SOAK=1 go test ./internal/gladecli -run '^TestLocalServersSoak$' -count=1 -v.
func TestLocalServersSoak(t *testing.T) {
	if os.Getenv("GLADE_SOAK") != "1" {
		t.Skip("set GLADE_SOAK=1 to run the three-minute soak")
	}

	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))

	// Check shutdown with diagnostics in flight before running the mixed load.
	if !t.Run("shutdown-waiting-for-index", soakShutdownWaitingForIndex) {
		return
	}
	if !t.Run("shutdown-waiting-for-disk", soakShutdownWaitingForDisk) {
		return
	}

	t.Run("mixed-traffic", func(t *testing.T) {
		soakMixedTraffic(t, root)
	})
}

func soakMixedTraffic(t *testing.T, root string) {
	projectRoot := filepath.Join(root, "project")
	writeTestProject(t, projectRoot)
	draft := filepath.Join(projectRoot, "force-app/main/classes/SoakDraft.cls")
	initialDraft := fmt.Sprintf(soakDraft, 1)
	writeTestFile(t, draft, initialDraft)
	loader, err := newLSPProjectLoader(projectRoot)
	if err != nil {
		t.Fatal(err)
	}

	handler := lsp.NewPendingHandler()
	handler.SetRefresher(loader.refresh)
	handler.SetGenerationValidator(loader.valid)
	handler.SetBase(loader.base())
	editor := startSoakEditor(t, handler)
	var initialized lsp.InitializeResult
	if err := editor.request("initialize", lsp.InitializeParams{}, &initialized); err != nil {
		t.Fatal(err)
	}
	if initialized.ServerInfo == nil || initialized.ServerInfo.Name != "glade" {
		t.Fatal("expected glade LSP initialization")
	}
	doc := lsp.TextDocumentIdentifier{URI: lsp.DocumentURI((&url.URL{Scheme: "file", Path: draft}).String())}
	if err := editor.openDocument(doc.URI, initialDraft); err != nil {
		t.Fatal(err)
	}
	if err := editor.diagnostics(doc.URI); err != nil {
		t.Fatal(err)
	}

	index := loader.index
	org := apextest.OrgFromIndex(index)
	api := server.New(&org)
	api.SetProjectIndex(index)
	t.Cleanup(func() {
		if err := api.Close(); err != nil {
			t.Error(err)
		}
	})
	httpServer := httptest.NewServer(api)
	t.Cleanup(httpServer.Close)
	client := httpServer.Client()
	client.Timeout = 15 * time.Second
	const dataPath = "/services/data/v67.0"
	restAndTest := func() error {
		var describe struct {
			Name   string
			Fields []struct{ Name string }
		}
		if err := soakREST(client, http.MethodGet, httpServer.URL+dataPath+"/sobjects/Account/describe", "", &describe); err != nil {
			return err
		}
		foundName := false
		for _, field := range describe.Fields {
			foundName = foundName || field.Name == "Name"
		}
		if describe.Name != "Account" || !foundName {
			return fmt.Errorf("expected Account describe with Name field")
		}

		var execution struct {
			Compiled, Success bool
		}
		if err := soakREST(client, http.MethodPost, httpServer.URL+dataPath+"/tooling/executeAnonymous",
			`{"anonymousBody":"System.assertEquals(3, MathUtil.add(1, 2));"}`, &execution); err != nil {
			return err
		}
		if !execution.Compiled || !execution.Success {
			return fmt.Errorf("anonymous Apex failed (compiled=%t success=%t)", execution.Compiled, execution.Success)
		}

		// Tooling runTestsSynchronous is unsupported. Use the local Apex runner
		// for real test runs alongside the REST traffic.
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		run := apextest.RunContext(ctx, index, apextest.Options{
			SelectedClasses: []string{"MathUtilTest"}, Parallelism: 1, RuntimeRESTAPIVersion: "67.0",
		})
		if summary := run.Summary(); !summary.OK() || summary.Total != 1 || summary.Passed != 1 {
			return fmt.Errorf("expected one passing Apex test, got %+v", summary)
		}
		return nil
	}

	version := 1
	runRound := func() {
		t.Helper()
		done := make(chan error, 1)
		go func() { done <- restAndTest() }()
		version++
		editorErr := editor.editAndComplete(doc, version)
		restErr := <-done
		if editorErr != nil {
			t.Fatal(editorErr)
		}
		if restErr != nil {
			t.Fatal(restErr)
		}
	}

	// Warm lazy schema, runtime and editor caches before taking a baseline.
	for range 10 {
		runRound()
	}
	before := measureSoak()
	start := time.Now()
	rounds := 0
	for time.Since(start) < 3*time.Minute {
		runRound()
		rounds++
	}
	if rounds < 10 {
		t.Fatalf("insufficient load: %d completed rounds", rounds)
	}

	// Measure with both servers still alive to expose retained per-request state.
	// Allow transient workers and GC finalizers a bounded interval to settle.
	const goroutineTolerance = 2
	heapTolerance := max(uint64(8<<20), before.heap/20)
	after := measureSoak()
	for deadline := time.Now().Add(5 * time.Second); !after.within(before, goroutineTolerance, heapTolerance) && time.Now().Before(deadline); {
		time.Sleep(250 * time.Millisecond)
		after = measureSoak()
	}
	t.Logf("%d mixed rounds in %s, goroutines %d -> %d (allow +%d), live heap %d -> %d bytes (allow +%d)",
		rounds, time.Since(start).Round(time.Second), before.goroutines, after.goroutines, goroutineTolerance,
		before.heap, after.heap, heapTolerance)
	if !after.within(before, goroutineTolerance, heapTolerance) {
		var stacks strings.Builder
		_ = pprof.Lookup("goroutine").WriteTo(&stacks, 1)
		t.Log(stacks.String())
		t.Error("retained resource growth exceeded soak tolerance")
	}
	if err := editor.shutdown(); err != nil {
		t.Fatal(err)
	}
}

func soakShutdownWaitingForIndex(t *testing.T) {
	uri := lsp.DocumentURI((&url.URL{Scheme: "file", Path: filepath.Join(t.TempDir(), "Draft.cls")}).String())
	synctest.Test(t, func(t *testing.T) {
		editor := startSoakEditor(t, lsp.NewPendingHandler())
		if err := editor.openDocument(uri, "public class Draft {}"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if err := editor.closeDocument(uri); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()

		// Keep the index pending. The bubble detects diagnostic goroutines
		// that remain blocked on readiness after Serve returns.
		if err := editor.shutdown(); err != nil {
			t.Fatal(err)
		}
	})
}

type soakSample struct {
	heap       uint64
	goroutines int
}

func measureSoak() soakSample {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return soakSample{heap: stats.HeapAlloc, goroutines: runtime.NumGoroutine()}
}

func (s soakSample) within(before soakSample, goroutines int, heap uint64) bool {
	return s.goroutines <= before.goroutines+goroutines && s.heap <= before.heap+heap
}

func soakREST(client *http.Client, method, endpoint, body string, out any) error {
	req, err := http.NewRequest(method, endpoint, strings.NewReader(body))
	if err != nil {
		return err
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s %s: status %d", method, req.URL.Path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%s %s: %w", method, req.URL.Path, err)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

type soakEditor struct {
	conn   net.Conn
	reader *lsp.ProtocolReader
	done   chan error
	id     int
}

type soakLSPMessage struct {
	ID     int
	Method string
	Params json.RawMessage
	Result json.RawMessage
	Error  *lsp.ResponseError
}

func startSoakEditor(t *testing.T, handler *lsp.Handler) *soakEditor {
	t.Helper()
	client, pipe := net.Pipe()
	done := make(chan error, 1)
	go func() {
		defer pipe.Close()
		done <- lsp.Serve(pipe, pipe, handler)
	}()
	t.Cleanup(func() { client.Close() })
	return &soakEditor{conn: client, reader: lsp.NewProtocolReader(client), done: done}
}

func (e *soakEditor) send(method string, params any, id int) error {
	if err := e.conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	return lsp.WriteMessage(e.conn, struct {
		JSONRPC string `json:"jsonrpc"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
		ID      int    `json:"id,omitempty"`
	}{"2.0", method, params, id})
}

func (e *soakEditor) read() (soakLSPMessage, error) {
	var message soakLSPMessage
	data, err := e.reader.Read()
	if err == nil {
		err = json.Unmarshal(data, &message)
	}
	return message, err
}

func (e *soakEditor) request(method string, params, result any) error {
	e.id++
	if err := e.send(method, params, e.id); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	for {
		message, err := e.read()
		if err != nil {
			return fmt.Errorf("%s: %w", method, err)
		}
		if message.ID != e.id {
			continue
		}
		if message.Error != nil {
			return fmt.Errorf("%s: RPC error %d: %s", method, message.Error.Code, message.Error.Message)
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(message.Result, result)
	}
}

func (e *soakEditor) shutdown() error {
	if err := e.request("shutdown", nil, nil); err != nil {
		return err
	}
	if err := e.send("exit", nil, 0); err != nil {
		return err
	}
	select {
	case err := <-e.done:
		return err
	case <-time.After(15 * time.Second):
		return fmt.Errorf("LSP did not shut down")
	}
}

func (e *soakEditor) openDocument(uri lsp.DocumentURI, text string) error {
	return e.send("textDocument/didOpen", lsp.DidOpenTextDocumentParams{
		TextDocument: lsp.TextDocumentItem{URI: uri, LanguageID: "apex", Version: 1, Text: text},
	}, 0)
}

func (e *soakEditor) closeDocument(uri lsp.DocumentURI) error {
	return e.send("textDocument/didClose", lsp.DidCloseTextDocumentParams{
		TextDocument: lsp.TextDocumentIdentifier{URI: uri},
	}, 0)
}

func (e *soakEditor) diagnostics(uri lsp.DocumentURI) error {
	diagnostics, err := e.readDiagnostics(uri)
	if err != nil {
		return err
	}
	if len(diagnostics) != 0 {
		return fmt.Errorf("unexpected draft diagnostics: %+v", diagnostics)
	}
	return nil
}

func (e *soakEditor) readDiagnostics(uri lsp.DocumentURI) ([]lsp.Diagnostic, error) {
	for {
		message, err := e.read()
		if err != nil {
			return nil, fmt.Errorf("publishDiagnostics: %w", err)
		}
		if message.Method != "textDocument/publishDiagnostics" {
			continue
		}
		var params lsp.PublishDiagnosticsParams
		if err := json.Unmarshal(message.Params, &params); err != nil {
			return nil, err
		}
		if params.URI == uri {
			return params.Diagnostics, nil
		}
	}
}

func (e *soakEditor) editAndComplete(doc lsp.TextDocumentIdentifier, version int) error {
	if err := e.send("textDocument/didChange", lsp.DidChangeTextDocumentParams{
		TextDocument: lsp.VersionedTextDocumentIdentifier{URI: doc.URI, Version: version},
		ContentChanges: []lsp.TextDocumentContentChangeEvent{
			{Text: fmt.Sprintf(soakDraft, version)},
		},
	}, 0); err != nil {
		return err
	}
	if err := e.diagnostics(doc.URI); err != nil {
		return err
	}
	var completions lsp.CompletionList
	if err := e.request("textDocument/completion", lsp.CompletionParams{
		TextDocument: doc,
		Position:     lsp.Position{Line: 2, Character: len(soakCompletionPrefix)},
	}, &completions); err != nil {
		return err
	}
	for _, item := range completions.Items {
		if item.Label == "add" && item.Detail == "MathUtil.add" {
			return nil
		}
	}
	return fmt.Errorf("completion omitted MathUtil.add")
}
