package lsp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestShutdownDoesNotParseAfterParserClose(t *testing.T) {
	var parses atomic.Int64
	previous := apexast.SetSourceObserver(func(string) { parses.Add(1) })
	t.Cleanup(func() { apexast.SetSourceObserver(previous) })

	handler := NewHandler(sampleIndex(t))
	if _, rpcErr := handler.handle("shutdown", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	before := parses.Load()
	uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
	handler.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "public class Draft {\n"}})
	if got := parses.Load(); got != before {
		t.Fatalf("parser used after Close: %d parse calls", got-before)
	}
}

func TestServeShutdownStopsPendingDiagnosticsBeforeClose(t *testing.T) {
	var parses atomic.Int64
	previous := apexast.SetSourceObserver(func(string) { parses.Add(1) })
	t.Cleanup(func() { apexast.SetSourceObserver(previous) })

	handler := NewHandler(sampleIndex(t))
	handler.SetDiagnosticsDebounce(time.Hour)
	c := startServe(t, handler)
	uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
	c.send(openMessage(uri, "public class Draft {}\n"))
	c.mustNext(2 * time.Second)
	c.send(changeMessage(uri, 2, "public class Draft {\n"))
	c.shutdownAndExit()
	if err := <-c.served; err != nil {
		t.Fatal(err)
	}
	settled := parses.Load()
	time.Sleep(50 * time.Millisecond)
	if parses.Load() != settled {
		t.Fatal("diagnostics ran after Serve returned")
	}
}

func TestServeShutdownReleasesDiagnosticsWaitingForIndex(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := NewPendingHandler()
		c := startServe(t, handler)
		uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
		c.send(openMessage(uri, "public class Draft {}"))
		synctest.Wait()
		c.send(map[string]any{"method": "textDocument/didClose", "params": DidCloseTextDocumentParams{
			TextDocument: TextDocumentIdentifier{URI: uri},
		}})
		synctest.Wait()
		c.shutdownAndExit()
		if err := <-c.served; err != nil {
			t.Fatal(err)
		}
		// The index never arrives. The bubble can exit only after both
		// the open and close diagnostic jobs release their readiness waits.
	})
}

type serveClient struct {
	t      testing.TB
	stdin  *io.PipeWriter
	out    chan json.RawMessage
	served chan error
}

func startServe(t testing.TB, handler *Handler) *serveClient {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	c := &serveClient{t: t, stdin: inW, out: make(chan json.RawMessage, 64), served: make(chan error, 1)}
	go func() {
		err := Serve(inR, outW, handler)
		inR.Close()
		outW.Close()
		c.served <- err
	}()
	go func() {
		reader := NewProtocolReader(outR)
		for {
			data, err := reader.Read()
			if err != nil {
				close(c.out)
				return
			}
			c.out <- data
		}
	}()
	t.Cleanup(func() { inW.Close() })
	return c
}

func (c *serveClient) send(message map[string]any) {
	c.t.Helper()
	message["jsonrpc"] = "2.0"
	if err := WriteMessage(c.stdin, message); err != nil {
		c.t.Fatal(err)
	}
}

func (c *serveClient) next(timeout time.Duration) (map[string]json.RawMessage, bool) {
	c.t.Helper()
	select {
	case data, ok := <-c.out:
		if !ok {
			return nil, false
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(data, &m); err != nil {
			c.t.Fatal(err)
		}
		return m, true
	case <-time.After(timeout):
		return nil, false
	}
}

func (c *serveClient) mustNext(timeout time.Duration) map[string]json.RawMessage {
	c.t.Helper()
	m, ok := c.next(timeout)
	if !ok {
		c.t.Fatal("no message before timeout")
	}
	return m
}

// shutdownAndExit requires a successful shutdown while diagnostic work may
// still be waiting, then sends the notification that terminates the session.
func (c *serveClient) shutdownAndExit() {
	c.t.Helper()
	c.send(map[string]any{"id": 9, "method": "shutdown"})
	response := c.mustNext(2 * time.Second)
	if string(response["id"]) != "9" || string(response["result"]) != "null" || response["error"] != nil {
		c.t.Fatalf("shutdown response = %v", response)
	}
	c.send(map[string]any{"method": "exit"})
}

func syntheticIndex(types int) typesys.Index {
	index := typesys.Index{}
	for i := 0; i < types; i++ {
		index.Types = append(index.Types, typesys.TypeSymbol{Name: fmt.Sprintf("Synthetic%d", i), File: fmt.Sprintf("/p/Synthetic%d.cls", i)})
	}
	return index
}

func TestServeInitializeDoesNotWaitForIndex(t *testing.T) {
	handler := NewPendingHandler()
	var indexed atomic.Bool
	release := make(chan struct{})
	go func() {
		index := syntheticIndex(20000)
		<-release
		indexed.Store(true)
		handler.SetIndex(index)
	}()
	c := startServe(t, handler)
	start := time.Now()
	c.send(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{}})
	resp := c.mustNext(2 * time.Second)
	if string(resp["id"]) != "1" || resp["error"] != nil {
		t.Fatalf("initialize response = %v", resp)
	}
	if indexed.Load() {
		t.Fatal("index finished before initialize answered; test proves nothing")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("initialize took %s", elapsed)
	}

	// A request that needs the index waits, then answers once it is ready.
	c.send(map[string]any{"id": 2, "method": "workspace/symbol", "params": map[string]any{"query": "Synthetic19999"}})
	if m, ok := c.next(150 * time.Millisecond); ok {
		t.Fatalf("workspace/symbol answered before the index was ready: %v", m)
	}
	close(release)
	resp = c.mustNext(2 * time.Second)
	if string(resp["id"]) != "2" || resp["error"] != nil {
		t.Fatalf("workspace/symbol response = %v", resp)
	}
	var symbols []SymbolInformation
	if err := json.Unmarshal(resp["result"], &symbols); err != nil || len(symbols) != 1 {
		t.Fatalf("symbols = %v err=%v", symbols, err)
	}
}

func TestServeEOFDrainsRequestWaitingForIndex(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := NewPendingHandler()
		defer handler.Close()
		var in, out bytes.Buffer
		if err := WriteMessage(&in, map[string]any{
			"jsonrpc": "2.0", "id": 1, "method": "workspace/symbol",
			"params": map[string]string{"query": "Synthetic0"},
		}); err != nil {
			t.Fatal(err)
		}
		served := make(chan error, 1)
		go func() { served <- Serve(&in, &out, handler) }()
		// Let Serve read through EOF while the index is still pending.
		synctest.Wait()
		handler.SetIndex(syntheticIndex(1))
		if err := <-served; err != nil {
			t.Fatal(err)
		}
		data, err := NewProtocolReader(&out).Read()
		if err != nil {
			t.Fatal(err)
		}
		var response struct {
			ID     int
			Result []SymbolInformation
			Error  *ResponseError
		}
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatal(err)
		}
		if response.ID != 1 || response.Error != nil || len(response.Result) != 1 || response.Result[0].Name != "Synthetic0" {
			t.Fatalf("workspace/symbol response after EOF = %s", data)
		}
	})
}

func TestServeCancelRequestEndsWaitingRequest(t *testing.T) {
	handler := NewPendingHandler() // index never arrives
	c := startServe(t, handler)
	c.send(map[string]any{"id": 7, "method": "workspace/symbol", "params": map[string]any{"query": "x"}})
	if m, ok := c.next(100 * time.Millisecond); ok {
		t.Fatalf("unexpected message %v", m)
	}
	c.send(map[string]any{"method": "$/cancelRequest", "params": map[string]any{"id": 7}})
	resp := c.mustNext(2 * time.Second)
	var rpcErr ResponseError
	if err := json.Unmarshal(resp["error"], &rpcErr); err != nil || rpcErr.Code != errorCodeRequestCancelled {
		t.Fatalf("response = %v", resp)
	}
	if string(resp["id"]) != "7" {
		t.Fatalf("id = %s", resp["id"])
	}
}

func TestServeIndexFailureAnswersWaitingRequest(t *testing.T) {
	handler := NewPendingHandler()
	c := startServe(t, handler)
	c.send(map[string]any{"id": 3, "method": "workspace/symbol", "params": map[string]any{"query": "x"}})
	handler.Fail(fmt.Errorf("boom"))
	resp := c.mustNext(2 * time.Second)
	var rpcErr ResponseError
	if err := json.Unmarshal(resp["error"], &rpcErr); err != nil || rpcErr.Code != errorCodeInternalError {
		t.Fatalf("response = %v", resp)
	}
	if handler.LoadError() == nil {
		t.Fatal("LoadError lost")
	}
}

func openMessage(uri DocumentURI, text string) map[string]any {
	return map[string]any{"method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "version": 1, "text": text},
	}}
}

func changeMessage(uri DocumentURI, version int, text string) map[string]any {
	return map[string]any{"method": "textDocument/didChange", "params": map[string]any{
		"textDocument":   map[string]any{"uri": uri, "version": version},
		"contentChanges": []map[string]any{{"text": text}},
	}}
}

func diagnosticCount(t *testing.T, m map[string]json.RawMessage) int {
	t.Helper()
	var method string
	_ = json.Unmarshal(m["method"], &method)
	if method != "textDocument/publishDiagnostics" {
		t.Fatalf("unexpected message %v", m)
	}
	var p PublishDiagnosticsParams
	if err := json.Unmarshal(m["params"], &p); err != nil {
		t.Fatal(err)
	}
	return len(p.Diagnostics)
}

func TestServeDidChangeDebouncesAndKeepsFinalState(t *testing.T) {
	handler := NewHandler(sampleIndex(t))
	handler.SetDiagnosticsDebounce(150 * time.Millisecond)
	c := startServe(t, handler)
	uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
	c.send(openMessage(uri, "public class Draft {}\n"))
	if n := diagnosticCount(t, c.mustNext(2*time.Second)); n != 0 {
		t.Fatalf("open diagnostics = %d", n)
	}
	for i := 2; i <= 6; i++ {
		c.send(changeMessage(uri, i, "public class Draft {}\n"))
	}
	c.send(changeMessage(uri, 7, "public class Draft {\n"))
	if m, ok := c.next(60 * time.Millisecond); ok {
		t.Fatalf("diagnostics published inside the debounce window: %v", m)
	}
	first := c.mustNext(2 * time.Second)
	if n := diagnosticCount(t, first); n == 0 {
		t.Fatal("final broken text produced no diagnostics")
	}
	if m, ok := c.next(400 * time.Millisecond); ok {
		t.Fatalf("burst published more than once: %v", m)
	}
}

func TestServeEOFFlushesPendingDebounce(t *testing.T) {
	handler := NewHandler(sampleIndex(t))
	handler.SetDiagnosticsDebounce(time.Hour)
	c := startServe(t, handler)
	uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
	c.send(openMessage(uri, "public class Draft {}\n"))
	c.mustNext(2 * time.Second)
	c.send(changeMessage(uri, 2, "public class Draft {\n"))
	c.stdin.Close()
	if n := diagnosticCount(t, c.mustNext(2*time.Second)); n == 0 {
		t.Fatal("pending change was dropped at EOF")
	}
	if err := <-c.served; err != nil {
		t.Fatal(err)
	}
}

func TestServeDidOpenWithPendingIndexPublishesParseErrorsAtOnce(t *testing.T) {
	handler := NewPendingHandler()
	defer handler.Fail(context.Canceled)
	c := startServe(t, handler)
	uri := uriFromPath(filepath.Join(t.TempDir(), "Draft.cls"))
	c.send(openMessage(uri, "public class Draft {\n"))
	if n := diagnosticCount(t, c.mustNext(2*time.Second)); n == 0 {
		t.Fatal("expected parse diagnostics without the index")
	}
}

func TestWireRejectsUnsupportedJSONRPCVersions(t *testing.T) {
	cases := map[string]string{
		"old request":                 `{"jsonrpc":"1.0","id":1,"method":"shutdown"}`,
		"future request":              `{"jsonrpc":"3.0","id":2,"method":"shutdown"}`,
		"missing version":             `{"id":3,"method":"shutdown"}`,
		"uppercase version":           `{"JSONRPC":"2.0","id":5,"method":"shutdown"}`,
		"uppercase override":          `{"jsonrpc":"1.0","JSONRPC":"2.0","id":6,"method":"shutdown"}`,
		"numeric version":             `{"jsonrpc":2,"id":4,"method":"shutdown"}`,
		"numeric request with result": `{"jsonrpc":2,"id":7,"method":"shutdown","result":null}`,
		"old notification":            `{"jsonrpc":"1.0","method":"shutdown"}`,
	}
	for name, body := range cases {
		for _, framed := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/framed=%t", name, framed), func(t *testing.T) {
				handler := NewHandler(typesys.Index{})
				t.Cleanup(func() { handler.HandleRequest(Request{Method: "shutdown"}) })
				var data []byte
				var err error
				if framed {
					var in, out bytes.Buffer
					fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(body), body)
					if err := Serve(&in, &out, handler); err != nil {
						t.Fatal(err)
					}
					data, err = NewProtocolReader(&out).Read()
				} else {
					data, err = handler.HandleJSON([]byte(body))
				}
				if err != nil {
					t.Fatal(err)
				}
				var got struct {
					JSONRPC string          `json:"jsonrpc"`
					ID      json.RawMessage `json:"id"`
					Error   *ResponseError  `json:"error"`
				}
				if err := json.Unmarshal(data, &got); err != nil {
					t.Fatal(err)
				}
				if got.JSONRPC != "2.0" || string(got.ID) != "null" || got.Error == nil || got.Error.Code != errorCodeInvalidRequest {
					t.Fatalf("invalid request response = %s", data)
				}
				if handler.Shutdown() {
					t.Fatal("unsupported request shut down the handler")
				}
			})
		}
	}
}

func TestServeIgnoresClientResponsesWithoutSupportedVersion(t *testing.T) {
	cases := map[string]string{
		"versionless result":     `{"id":"glade-watch-1","result":null}`,
		"versionless error":      `{"id":"glade-watch-1","error":{"code":-32601,"message":"unsupported"}}`,
		"unsupported version":    `{"jsonrpc":"1.0","id":"glade-watch-1","result":null}`,
		"numeric version result": `{"jsonrpc":2,"id":"glade-watch-1","result":null}`,
		"numeric version error":  `{"jsonrpc":2,"id":"glade-watch-1","error":{"code":-32601,"message":"unsupported"}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			var in, out bytes.Buffer
			fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(body), body)
			handler := NewHandler(typesys.Index{})
			t.Cleanup(func() { handler.HandleRequest(Request{Method: "shutdown"}) })
			if err := Serve(&in, &out, handler); err != nil {
				t.Fatal(err)
			}
			if out.Len() != 0 {
				t.Fatalf("response to client response: %s", out.String())
			}
		})
	}
}

func TestHandleJSONIgnoresClientReplies(t *testing.T) {
	h := NewHandler(typesys.Index{})
	t.Cleanup(h.closeParser)
	for _, reply := range []string{
		`{"jsonrpc":"2.0","id":1,"result":null}`,
		`{"jsonrpc":"2.0","id":2,"error":{"code":-32601,"message":"unsupported"}}`,
	} {
		if got, err := h.HandleJSON([]byte(reply)); got != nil || err != nil {
			t.Errorf("HandleJSON(%s) = %s, %v; want no response", reply, got, err)
		}
	}
}

func TestServeIgnoresClientResponses(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{
		h:        NewHandler(sampleIndex(t)),
		output:   startMessageWriter(ctx, &out),
		ctx:      ctx,
		inflight: make(map[string]context.CancelFunc),
	}
	s.dispatch([]byte(`{"jsonrpc":"2.0","id":42,"result":null}`))
	s.dispatch([]byte(`{"jsonrpc":"2.0","id":43,"error":{"code":-32601,"message":"unsupported"}}`))
	s.reqWG.Wait()
	if out.Len() != 0 {
		t.Fatalf("response to client response: %s", out.String())
	}
	s.dispatch([]byte(`{"jsonrpc":"2.0","id":44,"method":"initialize","params":{}}`))
	if err := s.output.finish(); err != nil {
		t.Fatal(err)
	}
	data, err := NewProtocolReader(&out).Read()
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		ID json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(data, &response); err != nil || string(response.ID) != "44" {
		t.Fatalf("initialize response = %s, error = %v", data, err)
	}
}

func TestDiagnosticsRetriesAfterGenerationChange(t *testing.T) {
	// Semantic analysis runs only for a document the index reflects.
	h, uris := overlayTestHandler(t, map[string]string{"Draft": "public class Draft {}"})
	idx := h.gen.Load().index
	started, release := make(chan struct{}), make(chan struct{})
	h.gen.Load().analyzer = func(typesys.Index) sema.Result { close(started); <-release; return sema.Result{} }
	uri := uris["Draft"]
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "public class Draft {}"}})
	var out bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{
		h:       h,
		output:  startMessageWriter(ctx, &out),
		ctx:     ctx,
		pending: make(map[DocumentURI]*diagJob),
	}
	s.schedule(uri, 0)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("analysis did not start")
	}
	h.applyOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uri, Text: "public class Draft {"}})
	s.pubMu.Lock()
	h.gen.Store(newGeneration(idx, 1, func(typesys.Index) sema.Result { return sema.Result{} }))
	s.pubMu.Unlock()
	close(release)
	s.backgroundWG.Wait()
	data, err := NewProtocolReader(&out).Read()
	if err != nil {
		t.Fatalf("diagnostics not published after refresh: %v", err)
	}
	var n Notification
	if err := json.Unmarshal(data, &n); err != nil || n.Method != "textDocument/publishDiagnostics" {
		t.Fatalf("notification = %s, error = %v", data, err)
	}
	var message struct {
		Params struct {
			Diagnostics []json.RawMessage `json:"diagnostics"`
		} `json:"params"`
	}
	if err := json.Unmarshal(data, &message); err != nil || len(message.Params.Diagnostics) == 0 {
		t.Fatalf("missing parser diagnostics: %s, error = %v", data, err)
	}
}

func TestServeShutdownWaitsForExit(t *testing.T) {
	c := startServe(t, NewHandler(sampleIndex(t)))
	c.send(map[string]any{"id": 1, "method": "shutdown"})
	response := c.mustNext(2 * time.Second)
	if string(response["id"]) != "1" || string(response["result"]) != "null" || response["error"] != nil {
		t.Fatalf("shutdown response = %v", response)
	}
	select {
	case err := <-c.served:
		t.Fatalf("Serve returned before exit: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	c.send(map[string]any{"id": 2, "method": "workspace/symbol", "params": map[string]any{"query": ""}})
	response = c.mustNext(2 * time.Second)
	var rpcErr ResponseError
	if err := json.Unmarshal(response["error"], &rpcErr); err != nil ||
		rpcErr.Code != errorCodeInvalidRequest || string(response["id"]) != "2" || response["result"] != nil {
		t.Fatalf("post-shutdown response = %v", response)
	}
	c.send(map[string]any{"method": "exit"})
	select {
	case err := <-c.served:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return after exit")
	}
}

func TestServeShutdownWriteErrorReturnsWithoutExit(t *testing.T) {
	inR, inW := io.Pipe()
	defer inR.Close()
	defer inW.Close()
	outR, outW := io.Pipe()
	outR.Close()
	defer outW.Close()

	served := make(chan error, 1)
	go func() {
		served <- Serve(inR, outW, NewPendingHandler())
	}()
	if err := WriteMessage(inW, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "shutdown"}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-served:
		if err != io.ErrClosedPipe {
			t.Fatalf("Serve returned %v, want %v", err, io.ErrClosedPipe)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve waited for more input after the shutdown response failed")
	}
}

func TestServeShutdownWithBlockedOutput(t *testing.T) {
	for _, tc := range []struct {
		name           string
		pendingRequest bool
	}{
		{name: "shutdown reply"},
		{name: "earlier reply", pendingRequest: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				inR, inW := io.Pipe()
				defer inW.Close()
				outR, outW := io.Pipe()
				defer outR.Close()

				handler := NewHandler(sampleIndex(t))
				served := make(chan error, 1)
				go func() {
					defer outW.Close()
					defer inR.Close()
					served <- Serve(inR, outW, handler)
				}()
				send := func(message map[string]any) {
					t.Helper()
					message["jsonrpc"] = "2.0"
					if err := WriteMessage(inW, message); err != nil {
						t.Fatal(err)
					}
				}
				if tc.pendingRequest {
					send(map[string]any{"id": 1, "method": "workspace/symbol", "params": map[string]any{"query": ""}})
					// Let the response start, then leave the rest unread.
					var firstByte [1]byte
					if _, err := io.ReadFull(outR, firstByte[:]); err != nil {
						t.Fatal(err)
					}
				}
				send(map[string]any{"id": 2, "method": "shutdown"})
				select {
				case err := <-served:
					if err != context.DeadlineExceeded {
						t.Fatalf("Serve returned %v, want a shutdown write timeout", err)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("Serve waited for the client to read output during shutdown")
				}
			})
		})
	}
}

func TestServeExitBeforeShutdownFails(t *testing.T) {
	c := startServe(t, NewHandler(sampleIndex(t)))
	c.send(map[string]any{"method": "exit"})
	select {
	case err := <-c.served:
		if err == nil {
			t.Fatal("Serve returned successfully after exit without shutdown")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return after exit without shutdown")
	}
}

func TestServeEarlyExitWithBlockedResponse(t *testing.T) {
	for _, method := range []string{"textDocument/documentSymbol", "initialize", "initialized"} {
		t.Run(method, func(t *testing.T) {
			client, conn := net.Pipe()
			defer client.Close()
			defer conn.Close()
			if err := client.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}

			served := make(chan error, 1)
			handler := NewHandler(sampleIndex(t))
			go func() { served <- Serve(conn, conn, handler) }()
			switch method {
			case "textDocument/documentSymbol":
				if err := WriteMessage(client, map[string]any{
					"jsonrpc": "2.0", "id": 1, "method": method,
					"params": map[string]any{"textDocument": map[string]any{"uri": "file:///p/Foo.cls"}},
				}); err != nil {
					t.Fatal(err)
				}
			case "initialize", "initialized":
				if err := WriteMessage(client, Request{
					JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "initialize",
					Params: json.RawMessage(`{"capabilities":{"workspace":{"didChangeWatchedFiles":{"dynamicRegistration":true}}}}`),
				}); err != nil {
					t.Fatal(err)
				}
				if method == "initialized" {
					if _, err := NewProtocolReader(client).Read(); err != nil {
						t.Fatal(err)
					}
					if err := WriteMessage(client, Notification{JSONRPC: "2.0", Method: method}); err != nil {
						t.Fatal(err)
					}
				}
			}
			// Read one byte to confirm the frame has started, then leave
			// the rest unread so the server's write cannot finish.
			var firstByte [1]byte
			if _, err := io.ReadFull(client, firstByte[:]); err != nil {
				t.Fatal(err)
			}
			if err := WriteMessage(client, Notification{JSONRPC: "2.0", Method: "exit"}); err != nil {
				t.Fatalf("sending exit: %v", err)
			}
			select {
			case err := <-served:
				if err == nil || err.Error() != "LSP exit received before shutdown" {
					t.Fatalf("Serve returned %v, want early-exit error", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("Serve waited for the client to read the frame")
			}
		})
	}
}
