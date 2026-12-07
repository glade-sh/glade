package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/playground"
)

const lspSmokeTimeout = 2 * time.Second

// Run the CLI entry point in a subprocess so a crash or a panic is observable
// on stderr and cannot abort the smoke test for the remaining projects.
func TestLSPStdioSubprocess(t *testing.T) {
	if os.Getenv("GLADE_LSP_SMOKE_CHILD") == "1" {
		os.Args = append([]string{os.Args[0]}, os.Args[3:]...)
		main()
	}
}

func TestLSPBundledExamplesStdio(t *testing.T) {
	var totals lspSmokeCounts
	defer func() {
		t.Logf("%d projects, %d files, %d identifier positions, %d feature requests; %d crashes, %d panics, %d hangs, %d protocol errors",
			totals.projects, totals.files, totals.identifiers, totals.requests,
			totals.crashes, totals.panics, totals.hangs, totals.protocol)
	}()
	examples := playground.ListExampleProjects()
	if len(examples) == 0 {
		t.Fatal("no bundled example projects")
	}
	for _, example := range examples {
		t.Run(example.ID, func(t *testing.T) {
			workspace, err := playground.OpenWorkspace(playground.WorkspaceOptions{DataRoot: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			project, err := workspace.LoadExample(example.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(project.Files) != example.FileCount || len(project.Files) == 0 {
				t.Fatalf("loaded %d files, catalog lists %d", len(project.Files), example.FileCount)
			}
			client := startLSPSmoke(t, project.ProjectRoot, &totals)
			totals.projects++
			client.initialize(project.ProjectRoot)
			for _, file := range project.Files {
				client.exerciseFile(project.ProjectRoot, file.Path)
			}
			client.shutdown()
		})
	}
	if totals.identifiers == 0 {
		t.Fatal("no identifier positions exercised")
	}
}

type lspSmokeCounts struct {
	projects, files, identifiers, requests int
	crashes, panics, hangs, protocol       int
}

type lspSmokeFrame struct {
	body []byte
	err  error
}

type lspSmokeClient struct {
	t      *testing.T
	counts *lspSmokeCounts
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	frames chan lspSmokeFrame
	done   chan struct{}
	stderr bytes.Buffer
	status error
	nextID int
}

func startLSPSmoke(t *testing.T, root string, counts *lspSmokeCounts) *lspSmokeClient {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := &lspSmokeClient{t: t, counts: counts, frames: make(chan lspSmokeFrame), done: make(chan struct{})}
	c.cmd = exec.Command(executable, "-test.run=^TestLSPStdioSubprocess$", "--", "lsp", "--project", root)
	c.cmd.Env = append(os.Environ(), "GLADE_LSP_SMOKE_CHILD=1")
	c.cmd.Dir = root
	c.cmd.Stderr = &c.stderr
	c.stdin, err = c.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.stdin.Close() })
	output, childOutput, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		_ = output.Close()
	})
	c.cmd.Stdout = childOutput
	err = c.cmd.Start()
	_ = childOutput.Close()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		c.status = c.cmd.Wait()
		close(c.done)
	}()
	t.Cleanup(func() {
		_ = c.cmd.Process.Kill()
		<-c.done
	})
	go func() {
		reader := lsp.NewProtocolReader(output)
		for {
			body, err := reader.Read()
			select {
			case c.frames <- lspSmokeFrame{body: body, err: err}:
			case <-stop:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	return c
}

func (c *lspSmokeClient) protocol(where, message string) {
	c.t.Helper()
	c.counts.protocol++
	c.t.Errorf("%s: protocol error: %s", where, message)
}

func (c *lspSmokeClient) hang(where string) {
	c.t.Helper()
	c.counts.hangs++
	c.t.Fatalf("%s: server hung for over %s", where, lspSmokeTimeout)
}

func (c *lspSmokeClient) exited(ctx context.Context, where string, expected bool) {
	c.t.Helper()
	select {
	case <-c.done:
		stderr := c.stderr.String()
		switch {
		case strings.HasPrefix(stderr, "panic:") || strings.Contains(stderr, "\npanic:") ||
			strings.HasPrefix(stderr, "fatal error:") || strings.Contains(stderr, "\nfatal error:"):
			c.counts.panics++
			c.t.Fatalf("%s: server panic (%v)\n%s", where, c.status, stderr)
		case c.status != nil:
			c.counts.crashes++
			c.t.Fatalf("%s: server crashed (%v)\n%s", where, c.status, stderr)
		case !expected:
			c.protocol(where, "server exited before the exit notification")
			c.t.FailNow()
		}
	case <-ctx.Done():
		c.hang(where)
	}
}

func (c *lspSmokeClient) send(ctx context.Context, where string, message any) {
	c.t.Helper()
	written := make(chan error, 1)
	go func() { written <- lsp.WriteMessage(c.stdin, message) }()
	select {
	case err := <-written:
		if err != nil {
			c.exited(ctx, where, false)
		}
	case <-ctx.Done():
		c.hang(where)
	}
}

// A single deadline covers the write and all intervening notifications.
func (c *lspSmokeClient) request(method, where string, params any) json.RawMessage {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), lspSmokeTimeout)
	defer cancel()
	c.nextID++
	id := c.nextID
	c.send(ctx, where, map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	for {
		message := c.receive(ctx, where)
		if message["method"] != nil {
			c.checkNotification(where, message)
			continue
		}
		var responseID int
		if err := json.Unmarshal(message["id"], &responseID); err != nil || responseID != id {
			c.protocol(where, fmt.Sprintf("response id %s, want %d", message["id"], id))
			continue
		}
		if message["error"] != nil || message["result"] == nil {
			c.protocol(where, fmt.Sprintf("invalid response: %s", message))
		}
		return message["result"]
	}
}

func (c *lspSmokeClient) receive(ctx context.Context, where string) map[string]json.RawMessage {
	c.t.Helper()
	select {
	case frame := <-c.frames:
		if errors.Is(frame.err, io.EOF) {
			c.exited(ctx, where, false)
		}
		var message map[string]json.RawMessage
		if frame.err != nil {
			c.protocol(where, frame.err.Error())
			c.t.FailNow()
		}
		if err := json.Unmarshal(frame.body, &message); err != nil || string(message["jsonrpc"]) != "\"2.0\"" {
			c.protocol(where, fmt.Sprintf("invalid JSON-RPC message %q", frame.body))
			c.t.FailNow()
		}
		return message
	case <-ctx.Done():
		c.hang(where)
		return nil
	}
}

func (c *lspSmokeClient) checkNotification(where string, message map[string]json.RawMessage) lsp.DocumentURI {
	c.t.Helper()
	var diagnostics lsp.PublishDiagnosticsParams
	if string(message["method"]) != "\"textDocument/publishDiagnostics\"" ||
		message["id"] != nil || message["result"] != nil || message["error"] != nil ||
		json.Unmarshal(message["params"], &diagnostics) != nil || diagnostics.URI == "" || diagnostics.Diagnostics == nil {
		c.protocol(where, fmt.Sprintf("invalid or unexpected notification: %s", message))
	}
	return diagnostics.URI
}

func (c *lspSmokeClient) notify(method string, params any, diagnosticURI lsp.DocumentURI) {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), lspSmokeTimeout)
	defer cancel()
	where := fmt.Sprintf("%s %s", method, diagnosticURI)
	c.send(ctx, where, map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	if diagnosticURI != "" {
		for c.checkNotification(where, c.receive(ctx, where)) != diagnosticURI {
		}
	}
}

func (c *lspSmokeClient) initialize(root string) {
	c.t.Helper()
	result := c.request("initialize", "initialize", map[string]any{
		"processId": os.Getpid(), "rootUri": smokeFileURI(root), "capabilities": map[string]any{},
	})
	var init lsp.InitializeResult
	if err := json.Unmarshal(result, &init); err != nil || !init.Capabilities.TextDocumentSync.OpenClose ||
		init.Capabilities.TextDocumentSync.Change != 2 || !init.Capabilities.HoverProvider ||
		!init.Capabilities.DefinitionProvider || len(init.Capabilities.CompletionProvider.TriggerCharacters) == 0 ||
		init.Capabilities.SemanticTokensProvider.Legend.TokenModifiers == nil {
		c.protocol("initialize", fmt.Sprintf("invalid capabilities: %s", result))
	}
	c.notify("initialized", struct{}{}, "")
}

func (c *lspSmokeClient) shutdown() {
	c.t.Helper()
	if result := c.request("shutdown", "shutdown", nil); string(result) != "null" {
		c.protocol("shutdown", fmt.Sprintf("expected null result, got %s", result))
	}
	c.notify("exit", nil, "")
	ctx, cancel := context.WithTimeout(context.Background(), lspSmokeTimeout)
	defer cancel()
	select {
	case frame := <-c.frames:
		if frame.err != io.EOF {
			c.protocol("exit", fmt.Sprintf("expected EOF, got %q (%v)", frame.body, frame.err))
			c.t.FailNow()
		}
		c.exited(ctx, "exit", true)
	case <-ctx.Done():
		c.hang("exit")
	}
}

func smokeFileURI(path string) lsp.DocumentURI {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return lsp.DocumentURI((&url.URL{Scheme: "file", Path: path}).String())
}

// Cover identifier-shaped tokens, including contextual keywords and built-in
// names. Consume strings, comments and numbers before matching identifiers.
var lspSmokeTokens = regexp.MustCompile(`(?s://[^\r\n]*|/\*.*?\*/|'(?:\\.|''|[^'\\])*'|"(?:\\.|[^"\\])*"|[0-9][0-9\pL_.]*|[\pL_][\pL\pN_]*)`)

func (c *lspSmokeClient) exerciseFile(root, relative string) {
	c.t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relative))
	data, err := os.ReadFile(path)
	if err != nil {
		c.t.Fatal(err)
	}
	uri := smokeFileURI(path)
	doc := lsp.TextDocumentIdentifier{URI: uri}
	languageID := strings.TrimPrefix(filepath.Ext(path), ".")
	if languageID == "cls" || languageID == "trigger" {
		languageID = "apex"
	}
	c.notify("textDocument/didOpen", lsp.DidOpenTextDocumentParams{TextDocument: lsp.TextDocumentItem{
		URI: uri, LanguageID: languageID, Version: 1, Text: string(data),
	}}, uri)
	c.counts.files++
	line, lineStart, scanned := 0, 0, 0
	for _, token := range lspSmokeTokens.FindAllIndex(data, -1) {
		start, end := token[0], token[1]
		if strings.ContainsRune("/'\"0123456789", rune(data[start])) {
			continue
		}
		for scanned < start {
			if data[scanned] == '\n' {
				line++
				lineStart = scanned + 1
			}
			scanned++
		}
		character := len(utf16.Encode([]rune(string(data[lineStart:start]))))
		params := lsp.HoverParams{TextDocument: doc, Position: lsp.Position{Line: line, Character: character}}
		where := fmt.Sprintf("%s:%d:%d (%s)", relative, line+1, character+1, data[start:end])
		c.counts.identifiers++
		for _, method := range []string{"hover", "completion", "definition"} {
			c.counts.requests++
			label := "textDocument/" + method + " " + where
			result := c.request("textDocument/"+method, label, params)
			if result != nil && !validLSPSmokeResult(method, result) {
				c.protocol(label, fmt.Sprintf("invalid %s result: %s", method, result))
			}
		}
	}
	c.notify("textDocument/didChange", lsp.DidChangeTextDocumentParams{
		TextDocument:   lsp.VersionedTextDocumentIdentifier{URI: uri, Version: 2},
		ContentChanges: []lsp.TextDocumentContentChangeEvent{{Range: &lsp.Range{}, Text: "\n"}},
	}, uri)
	c.notify("textDocument/didClose", lsp.DidCloseTextDocumentParams{TextDocument: doc}, uri)
}

func validLSPSmokeResult(method string, result json.RawMessage) bool {
	switch method {
	case "hover":
		var hover *lsp.Hover
		return json.Unmarshal(result, &hover) == nil &&
			(hover == nil || (hover.Contents.Kind == "markdown" || hover.Contents.Kind == "plaintext") && hover.Contents.Value != "")
	case "completion":
		var list struct {
			IsIncomplete *bool                `json:"isIncomplete"`
			Items        []lsp.CompletionItem `json:"items"`
		}
		if json.Unmarshal(result, &list) != nil || list.IsIncomplete == nil || list.Items == nil {
			return false
		}
		for _, item := range list.Items {
			if item.Label == "" {
				return false
			}
		}
		return true
	case "definition":
		var locations []lsp.Location
		if json.Unmarshal(result, &locations) != nil {
			return false
		}
		for _, location := range locations {
			if parsed, err := url.Parse(string(location.URI)); err != nil || parsed.Scheme == "" {
				return false
			}
		}
		return true
	}
	return false
}
