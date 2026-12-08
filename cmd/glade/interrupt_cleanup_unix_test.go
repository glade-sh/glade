//go:build darwin || linux

package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/testutil/toolchaininstall"
)

func TestCommandInterruptCleanup(t *testing.T) {
	if os.Getenv("GLADE_INTERRUPT_TEST_CHILD") == "1" {
		for i, arg := range os.Args {
			if arg == "--" {
				os.Args = append([]string{os.Args[0]}, os.Args[i+1:]...)
				if root := os.Getenv("GLADE_INTERRUPT_TEST_CACHE_ROOT"); root != "" {
					blockInterruptCachePublication(root)
				}
				main()
			}
		}
		t.Fatal("missing child command")
	}
	for _, signal := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			t.Run("deploy", func(t *testing.T) { interruptDeploy(t, signal) })
			t.Run("test", func(t *testing.T) { interruptTestRun(t, signal) })
			t.Run("test-cache", func(t *testing.T) { interruptTestCache(t, signal) })
			t.Run("lsp", func(t *testing.T) { interruptLSP(t, signal) })
			t.Run("rest", func(t *testing.T) { interruptREST(t, signal) })
		})
	}
}

type interruptProject struct {
	root           string
	temp           string
	data           string
	compilerSource string
}

func newInterruptProject(t *testing.T) interruptProject {
	t.Helper()
	dir := t.TempDir()
	// The listener credentials and compiler cache require a private fixture root.
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := interruptProject{root: filepath.Join(dir, "project"), temp: filepath.Join(dir, "tmp"), data: filepath.Join(dir, "data")}
	if err := os.Mkdir(p.temp, 0700); err != nil {
		t.Fatal(err)
	}
	interruptFile(t, filepath.Join(p.root, "sfdx-project.json"), "{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":\"67.0\"}")
	class := filepath.Join(p.root, "force-app/main/default/classes/InterruptTest.cls")
	interruptFile(t, class, "@IsTest private class InterruptTest { @IsTest static void passes() { System.assertEquals(2, 1 + 1); } @IsTest static void waits() { Integer work = 0; while (true) {"+strings.Repeat("work = work + 1; ", 64)+"} } }")
	interruptFile(t, class+"-meta.xml", "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	return p
}

func interruptFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func (p interruptProject) command(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(20*time.Second))
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], append([]string{"-test.run=^TestCommandInterruptCleanup$", "--"}, args...)...)
	cmd.Dir = p.root
	cmd.Env = append(os.Environ(), "GLADE_INTERRUPT_TEST_CHILD=1", "TMPDIR="+p.temp,
		"XDG_DATA_HOME="+p.data, "XDG_CACHE_HOME="+filepath.Join(p.data, "cache"),
		"GLADE_HOME=", "GLADE_ROOT=", "GLADE_LWC_DEPS_DIR=", "GLADE_SERVER_CAPABILITY=", "GLADE_SERVER_ALLOWED_HOSTS=")
	return cmd
}

func startInterruptCommand(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
}

func waitInterruptCommand(t *testing.T, cmd *exec.Cmd, signal os.Signal, wantCode int) {
	t.Helper()
	if err := cmd.Process.Signal(signal); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	if code := cmd.ProcessState.ExitCode(); code != wantCode {
		t.Errorf("exit after %s = %d (%v), want %d", signal, code, err, wantCode)
	}
}

func awaitInterruptState(t *testing.T, label string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(testutil.Deadline(15 * time.Second))
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", label)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (p interruptProject) checkClean(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(p.temp)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		t.Errorf("leftover in TMPDIR: %s", entry.Name())
	}
	if err := filepath.WalkDir(filepath.Dir(p.root), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		// The managed toolchain's permanent flock inode must remain in place.
		if name == ".install.lock" {
			return nil
		}
		if strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, ".tmp") ||
			strings.Contains(name, ".tmp-") || strings.HasPrefix(name, "startup-") || strings.HasSuffix(name, ".sqlite-journal") ||
			strings.HasSuffix(name, ".sqlite-wal") || strings.HasSuffix(name, ".sqlite-shm") {
			t.Errorf("leftover file: %s", path)
		}
		if !entry.IsDir() && strings.HasPrefix(name, "result-") && strings.HasSuffix(name, ".json") && filepath.Dir(path) == filepath.Join(p.root, ".glade", "semantic") {
			data, err := os.ReadFile(path)
			if err != nil || !json.Valid(data) {
				t.Errorf("incomplete cache JSON %s: %v", name, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func interruptTestRun(t *testing.T, signal os.Signal) {
	p := newInterruptProject(t)
	profile := filepath.Join(p.root, "run.pprof")
	args := []string{"test", "--project", p.root, "--json", "--progress-json", "--parallelism", "1", "--no-serve", "--class", "InterruptTest"}
	cmd := p.command(t, append(append([]string{}, args...), "--method", "waits", "--test-timeout", "0", "--cpu-profile", profile)...)
	progressPath := filepath.Join(p.root, "progress.ndjson")
	progress, err := os.Create(progressPath)
	if err != nil {
		t.Fatal(err)
	}
	defer progress.Close()
	var stdout strings.Builder
	cmd.Stderr, cmd.Stdout = progress, &stdout
	startInterruptCommand(t, cmd)
	awaitInterruptState(t, "running Apex method", func() bool {
		data, _ := os.ReadFile(progressPath)
		return strings.Contains(string(data), "running InterruptTest.waits")
	})
	waitInterruptCommand(t, cmd, signal, 1)
	if output := stdout.String(); !json.Valid([]byte(output)) || !strings.Contains(output, "\"reason\": \"cancelled\"") {
		t.Errorf("missing cancelled Apex case in complete JSON report: %s", output)
	}
	file, err := os.Open(profile)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoded, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer decoded.Close()
	if size, err := io.Copy(io.Discard, decoded); err != nil || size == 0 {
		t.Errorf("incomplete CPU profile: %v", err)
	}
	if entry, err := startupcache.Read(p.root, startupcache.SubdirTest); err != nil || entry == nil {
		t.Errorf("startup cache was not readable after interruption: %v", err)
	}
	p.checkClean(t)
	cmd = p.command(t, append(args, "--method", "passes")...)
	if out, err := cmd.Output(); err != nil || !json.Valid(out) || !strings.Contains(string(out), "\"status\": \"pass\"") {
		t.Fatalf("test restart did not report a passing case: %v %s", err, out)
	}
	p.checkClean(t)
}

func blockInterruptCachePublication(root string) {
	release := os.NewFile(3, "cache publication release")
	apextest.SetSnapshotValidationHookForTesting(func(stage string) {
		if stage != "semantic_before_cache_publication" {
			return
		}
		defer release.Close()
		if err := os.WriteFile(filepath.Join(root, "cache-started"), nil, 0600); err != nil {
			panic(err)
		}
		if _, err := io.Copy(io.Discard, release); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(root, "cache-released"), nil, 0600); err != nil {
			panic(err)
		}
	})
}

func interruptTestCache(t *testing.T, signal os.Signal) {
	p := newInterruptProject(t)
	cmd := p.command(t, "test", "--project", p.root, "--json", "--parallelism", "1", "--no-serve", "--class", "InterruptTest", "--method", "passes")
	cmd.Env = append(cmd.Env, "GLADE_INTERRUPT_TEST_CACHE_ROOT="+p.root)
	gate, release, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	defer release.Close()
	cmd.ExtraFiles = []*os.File{gate}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	startInterruptCommand(t, cmd)
	awaitInterruptState(t, "detached semantic-cache work", func() bool {
		_, err := os.Stat(filepath.Join(p.root, "cache-started"))
		return err == nil
	})
	if err := cmd.Process.Signal(signal); err != nil {
		t.Fatal(err)
	}
	// The CLI can report the canceled request while its semantic flight is
	// still blocked. The process must keep stdout open until that work drains.
	var report struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(stdout).Decode(&report); err != nil || report.Status != "stopped" {
		t.Fatalf("expected a stopped test report, got %q (%v)", report.Status, err)
	}
	stdoutClosed := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.Discard, stdout)
		stdoutClosed <- err
	}()
	select {
	case err := <-stdoutClosed:
		t.Fatalf("command closed stdout before detached cache work could finish: %v", err)
	case <-time.After(testutil.Deadline(150 * time.Millisecond)):
	}
	if err := release.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-stdoutClosed; err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()
	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Errorf("exit after %s = %d (%v), want 1", signal, code, err)
	}
	if _, err := os.Stat(filepath.Join(p.root, "cache-released")); err != nil {
		t.Errorf("detached cache work did not resume before exit: %v", err)
	}
	p.checkClean(t)
}

func interruptLSP(t *testing.T, signal os.Signal) {
	p := newInterruptProject(t)
	start := func() (*exec.Cmd, io.WriteCloser, *lsp.ProtocolReader) {
		cmd := p.command(t, "lsp", "--project", p.root)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = stdin.Close() })
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		startInterruptCommand(t, cmd)
		reader := lsp.NewProtocolReader(stdout)
		lspExchange(t, stdin, reader, 1, "initialize", map[string]any{"capabilities": map[string]any{}})
		lspExchange(t, stdin, reader, 2, "workspace/symbol", map[string]string{"query": "InterruptTest"})
		return cmd, stdin, reader
	}
	cmd, _, _ := start()
	// Leave the editor's input open and send no protocol shutdown request.
	waitInterruptCommand(t, cmd, signal, 0)
	p.checkClean(t)
	cmd, stdin, reader := start()
	shutdownLSPClient(t, stdin, reader, 3)
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	p.checkClean(t)
}

func TestLSPShutdownDuringInitialLoad(t *testing.T) {
	const pendingEOF = "EOF with pending request"
	for _, stop := range []string{"shutdown", "EOF", pendingEOF, "SIGTERM"} {
		t.Run(stop, func(t *testing.T) {
			p := newInterruptProject(t)
			config := filepath.Join(p.root, "glade.yml")
			if err := syscall.Mkfifo(config, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := p.command(t, "lsp", "--project", p.root)
			// Bound the time a regression can hold up this test.
			ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(3*time.Second))
			defer cancel()
			stdin, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer stdin.Close()
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			startInterruptCommand(t, cmd)
			stopChild := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
			defer stopChild()

			reader := lsp.NewProtocolReader(stdout)
			lspExchange(t, stdin, reader, 1, "initialize", map[string]any{})
			switch stop {
			case "shutdown":
				shutdownLSPClient(t, stdin, reader, 2)
			case "EOF":
				if err := stdin.Close(); err != nil {
					t.Fatal(err)
				}
			case pendingEOF:
				// Hold the loader in its config read until the request is sent
				// and the client has closed its side of stdin.
				var configWriter *os.File
				awaitInterruptState(t, "LSP config reader", func() bool {
					var err error
					configWriter, err = os.OpenFile(config, os.O_WRONLY|syscall.O_NONBLOCK, 0)
					if err != nil && !errors.Is(err, syscall.ENXIO) {
						t.Fatal(err)
					}
					return err == nil || ctx.Err() != nil
				})
				if configWriter == nil {
					t.Fatalf("waiting for LSP config reader: %v", ctx.Err())
				}
				defer configWriter.Close()
				if err := lsp.WriteMessage(stdin, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "workspace/symbol", "params": map[string]string{"query": "InterruptTest"}}); err != nil {
					t.Fatal(err)
				}
				if err := stdin.Close(); err != nil {
					t.Fatal(err)
				}
				// Only block the initial read. Schema loading looks up config again.
				if err := os.Remove(config); err != nil {
					t.Fatal(err)
				}
				if err := configWriter.Close(); err != nil {
					t.Fatal(err)
				}
				checkLSPResponse(t, reader, 2, "workspace/symbol")
			case "SIGTERM":
				if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := io.Copy(io.Discard, stdout); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatalf("LSP exit after %s: %v", stop, err)
			}
			p.checkClean(t)
		})
	}
}

func TestLSPStdioShutdownAfterProjectLoadFailure(t *testing.T) {
	p := newInterruptProject(t)
	interruptFile(t, filepath.Join(p.root, "sfdx-project.json"), "{")
	cmd := p.command(t, "lsp", "--project", p.root)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	startInterruptCommand(t, cmd)
	reader := lsp.NewProtocolReader(stdout)
	lspExchange(t, stdin, reader, 1, "initialize", nil)
	symbols := lsp.Request{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "workspace/symbol", Params: json.RawMessage(`{"query":"InterruptTest"}`)}
	if err := lsp.WriteMessage(stdin, symbols); err != nil {
		t.Fatal(err)
	}
	data, err := reader.Read()
	var response lsp.Response
	if err != nil || json.Unmarshal(data, &response) != nil || response.Error == nil ||
		!strings.Contains(response.Error.Message, "unexpected end of JSON input") {
		t.Fatalf("workspace/symbol did not report the project load failure: %s (%v)", data, err)
	}
	shutdownLSPClient(t, stdin, reader, 3)
	if err := cmd.Wait(); err != nil {
		t.Fatalf("stdio exit after acknowledged shutdown: %v", err)
	}
}

func TestLSPSignalDuringDiskRefresh(t *testing.T) {
	p := newInterruptProject(t)
	cmd := p.command(t, "lsp", "--project", p.root)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	startInterruptCommand(t, cmd)
	reader := lsp.NewProtocolReader(stdout)
	lspExchange(t, stdin, reader, 1, "initialize", nil)
	lspExchange(t, stdin, reader, 2, "workspace/symbol", map[string]string{"query": "InterruptTest"})

	config := filepath.Join(p.root, "glade.yml")
	if err := syscall.Mkfifo(config, 0600); err != nil {
		t.Fatal(err)
	}
	uri := "file://" + filepath.ToSlash(filepath.Join(p.root, "force-app/main/default/classes/InterruptTest.cls"))
	save := map[string]any{"jsonrpc": "2.0", "method": "textDocument/didSave", "params": map[string]any{"textDocument": map[string]string{"uri": uri}}}
	if err := lsp.WriteMessage(stdin, save); err != nil {
		t.Fatal(err)
	}
	var writer *os.File
	awaitInterruptState(t, "didSave config read", func() bool {
		writer, err = os.OpenFile(config, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err != nil && !errors.Is(err, syscall.ENXIO) {
			t.Fatal(err)
		}
		return err == nil
	})
	defer writer.Close()
	waitInterruptCommand(t, cmd, syscall.SIGTERM, 0)
	p.checkClean(t)
}

func TestLSPSignalDuringShutdownReply(t *testing.T) {
	p := newInterruptProject(t)
	cmd := p.command(t, "lsp", "--project", p.root)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	// A nonblocking inherited stdout supports write deadlines on both platforms.
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		t.Fatal(err)
	}
	for _, fd := range fds {
		syscall.CloseOnExec(fd)
	}
	reader := os.NewFile(uintptr(fds[0]), "shutdown reply")
	defer reader.Close()
	if err := syscall.SetNonblock(fds[1], true); err != nil {
		syscall.Close(fds[1])
		t.Fatal(err)
	}
	writer := os.NewFile(uintptr(fds[1]), "LSP stdout")
	defer writer.Close()
	cmd.Stdout = writer
	startInterruptCommand(t, cmd)
	writer.Close()
	// The reply echoes the id and cannot fit in the pipe. Read its start to
	// prove shutdown got as far as writing the reply before sending SIGTERM.
	request := map[string]any{"jsonrpc": "2.0", "id": strings.Repeat("x", 2<<20), "method": "shutdown"}
	if err := lsp.WriteMessage(stdin, request); err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(io.Discard, reader, 128); err != nil {
		t.Fatal(err)
	}
	waitInterruptCommand(t, cmd, syscall.SIGTERM, 0)
}

func shutdownLSPClient(t *testing.T, stdin io.Writer, reader *lsp.ProtocolReader, id int) {
	t.Helper()
	lspExchange(t, stdin, reader, id, "shutdown", nil)
	if err := lsp.WriteMessage(stdin, lsp.Request{JSONRPC: "2.0", Method: "exit"}); err != nil {
		t.Fatal(err)
	}
}

func lspExchange(t *testing.T, stdin io.Writer, reader *lsp.ProtocolReader, id int, method string, params any) {
	t.Helper()
	if err := lsp.WriteMessage(stdin, map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		t.Fatal(err)
	}
	checkLSPResponse(t, reader, id, method)
}

func checkLSPResponse(t *testing.T, reader *lsp.ProtocolReader, id int, method string) {
	t.Helper()
	data, err := reader.Read()
	var response struct {
		ID     int
		Result json.RawMessage
		Error  json.RawMessage
	}
	if err != nil || json.Unmarshal(data, &response) != nil || response.ID != id || len(response.Error) != 0 {
		t.Fatalf("LSP %s response: %s (%v)", method, data, err)
	}
	if method == "workspace/symbol" && !strings.Contains(string(response.Result), "InterruptTest") {
		t.Fatalf("LSP index did not return test class: %s", data)
	}
}

const interruptAPI = "/services/data/v67.0"

func interruptServerAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func (p interruptProject) startServer(t *testing.T, addr string) (*exec.Cmd, string) {
	t.Helper()
	cmd := p.command(t, "server", "--project", p.root, "--db", filepath.Join(p.root, "org.sqlite"), "--addr", addr)
	if p.compilerSource != "" {
		dependencies := filepath.Join(p.data, "glade", "third_party", "lwc")
		cmd.Env = append(cmd.Env, "GLADE_HOME="+p.compilerSource, "GLADE_LWC_DEPS_DIR="+dependencies)
	}
	cmd.Env = append(cmd.Env, "HOME="+filepath.Dir(p.root))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	startInterruptCommand(t, cmd)
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		path, ok := strings.CutPrefix(scanner.Text(), "Owner credentials  ")
		if !ok {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var record struct{ Origin, Capability string }
		if err := json.Unmarshal(data, &record); err != nil {
			t.Fatal(err)
		}
		if record.Origin != "http://"+addr || record.Capability == "" {
			t.Fatal("owner credentials do not match the test listener")
		}
		return cmd, record.Capability
	}
	t.Fatalf("server did not announce owner credentials: %v", scanner.Err())
	return nil, ""
}

func interruptRESTRequest(t *testing.T, addr, capability, method, path, body string, wantStatus int) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(10*time.Second))
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, "http://"+addr+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Glade-Capability", capability)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != wantStatus {
		t.Fatalf("REST %s returned status %d, want %d (%v)", method, resp.StatusCode, wantStatus, err)
	}
	return string(out)
}

func interruptDeploy(t *testing.T, signal os.Signal) {
	p := newInterruptProject(t)
	addr := interruptServerAddress(t)
	cmd, capability := p.startServer(t, addr)
	path := interruptAPI + "/metadata/deployRequest"
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: %s\r\nX-Glade-Capability: %s\r\nContent-Type: application/json\r\nContent-Length: 128\r\n\r\n{", path, addr, capability); err != nil {
		t.Fatal(err)
	}
	awaitInterruptState(t, "staged deploy upload", func() bool {
		files, _ := filepath.Glob(filepath.Join(p.temp, "glade-request-body-*"))
		return len(files) == 1
	})
	waitInterruptCommand(t, cmd, signal, 0)
	p.checkClean(t)
	cmd, capability = p.startServer(t, addr)
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("json", `{"deployOptions":{"checkOnly":true}}`); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("file", "package.zip")
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	manifest, err := archive.Create("package.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(manifest, `<Package xmlns="http://soap.sforce.com/2006/04/metadata"><version>67.0</version></Package>`); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), testutil.Deadline(10*time.Second))
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+path, &body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-Glade-Capability", capability)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var job struct{ ID string }
	if err := json.NewDecoder(resp.Body).Decode(&job); resp.StatusCode != http.StatusCreated || err != nil || job.ID == "" {
		t.Fatalf("deploy restart submission returned HTTP %d with no deployment job (%v)", resp.StatusCode, err)
	}
	out := interruptRESTRequest(t, addr, capability, http.MethodGet, path+"/"+job.ID, "", http.StatusOK)
	if !strings.Contains(out, "\"status\":\"Succeeded\"") || !strings.Contains(out, "\"checkOnly\":true") {
		t.Error("deploy restart did not succeed")
	}
	waitInterruptCommand(t, cmd, signal, 0)
	p.checkClean(t)
}

func (p *interruptProject) installInterruptCompiler(t *testing.T, script string) {
	t.Helper()
	share := filepath.Join(p.data, "glade")
	// Launch the test compiler from an explicit checkout and keep its
	// dependencies in a pinned managed installation with a real install lock.
	p.compilerSource = filepath.Join(p.data, "checkout")
	for _, root := range []string{p.compilerSource, share} {
		toolchaininstall.WriteLWCPinFixture(t, root)
		for _, path := range []string{
			"third_party/lwc/node_modules/@lwc/compiler/index.js",
			"lwcruntime/src/shims/wire-adapter.mjs", "lwcruntime/src/shims/lds-cache.mjs",
			"lwcruntime/src/shell/app.mjs", "lwcruntime/src/slds/slds-loader.mjs",
			"lwcruntime/src/lightning/button.mjs",
		} {
			interruptFile(t, filepath.Join(root, path), "")
		}
	}
	interruptFile(t, filepath.Join(share, ".install.lock"), "")
	interruptFile(t, filepath.Join(p.compilerSource, "go.mod"), "module example.invalid/interrupt\n")
	interruptFile(t, filepath.Join(p.compilerSource, "third_party/lwc/compile.mjs"), script)
	bundle := filepath.Join(p.root, "force-app/main/default/lwc/probe")
	interruptFile(t, filepath.Join(bundle, "probe.js"), "export default class Probe {}")
	interruptFile(t, filepath.Join(bundle, "probe.js-meta.xml"), "<LightningComponentBundle xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>67.0</apiVersion></LightningComponentBundle>")
}

const interruptModulePath = "/lightning/modules/c/probe.js"

func requestInterruptModule(t *testing.T, addr, capability string) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nX-Glade-Capability: %s\r\n\r\n", interruptModulePath, addr, capability); err != nil {
		t.Fatal(err)
	}
}

func interruptREST(t *testing.T, signal os.Signal) {
	p := newInterruptProject(t)
	share := filepath.Join(p.data, "glade")
	pidFile := filepath.Join(p.root, "node-pid")
	// Run real Node behind the two-phase protocol. Stall the first process
	// after it has received both inputs.
	p.installInterruptCompiler(t, fmt.Sprintf(`// glade-compiler-protocol: two-phase-v1
import fs from "node:fs";
import readline from "node:readline";
const lines = readline.createInterface({ input: process.stdin });
let config;
for await (const line of lines) {
    if (!config) {
        config = JSON.parse(line);
        console.log("[]");
    } else if (fs.existsSync(%[1]q)) {
        fs.mkdirSync(config.outDir + "/c", { recursive: true });
        fs.writeFileSync(config.outDir + "/c/probe.js", "export default class Probe {}");
        console.log('{"modules":{}}');
    } else {
        fs.writeFileSync(%[1]q, String(process.pid));
        setInterval(() => {}, 1000);
    }
}
`, pidFile))
	addr := interruptServerAddress(t)
	cmd, capability := p.startServer(t, addr)
	accountPath := interruptAPI + "/sobjects/Account"
	out := interruptRESTRequest(t, addr, capability, http.MethodPost, accountPath, "{\"Name\":\"Committed before signal\"}", http.StatusCreated)
	var created struct{ ID string }
	if err := json.Unmarshal([]byte(out), &created); err != nil || created.ID == "" {
		t.Fatalf("invalid create response: %v", err)
	}
	requestInterruptModule(t, addr, capability)
	var pid int
	awaitInterruptState(t, "Node compilation", func() bool {
		data, _ := os.ReadFile(pidFile)
		pid, _ = strconv.Atoi(string(data))
		return pid > 0
	})
	lock, err := os.OpenFile(filepath.Join(share, ".install.lock"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	lease := syscall.Flock_t{Type: syscall.F_WRLCK}
	if err := syscall.FcntlFlock(lock.Fd(), syscall.F_SETLK, &lease); !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EACCES) {
		t.Fatalf("managed toolchain lease while compiler runs: %v, want lock contention", err)
	}
	waitInterruptCommand(t, cmd, signal, 0)
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Errorf("compiler process still present after server exit: %v", err)
	}
	if err := syscall.FcntlFlock(lock.Fd(), syscall.F_SETLK, &lease); err != nil {
		t.Fatalf("toolchain lease is still held: %v", err)
	}
	lease.Type = syscall.F_UNLCK
	if err := syscall.FcntlFlock(lock.Fd(), syscall.F_SETLK, &lease); err != nil {
		t.Fatal(err)
	}
	p.checkClean(t)
	db, err := sql.Open("sqlite", filepath.Join(p.root, "org.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	var integrity string
	err = db.QueryRow("PRAGMA integrity_check").Scan(&integrity)
	if closeErr := db.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || integrity != "ok" {
		t.Fatalf("SQLite integrity_check = %q, %v", integrity, err)
	}
	cmd, capability = p.startServer(t, addr)
	if out := interruptRESTRequest(t, addr, capability, http.MethodGet, accountPath+"/"+created.ID, "", http.StatusOK); !strings.Contains(out, "Committed before signal") {
		t.Error("SQLite lost the committed record")
	}
	if out := interruptRESTRequest(t, addr, capability, http.MethodGet, interruptModulePath, "", http.StatusOK); out != "export default class Probe {}" {
		t.Error("restarted compiler did not serve the generated module")
	}
	waitInterruptCommand(t, cmd, signal, 0)
	p.checkClean(t)
}

func TestRESTSignalAfterLegacyCompilerExit(t *testing.T) {
	for _, phase := range []string{"references", "compile"} {
		t.Run(phase, func(t *testing.T) {
			p := newInterruptProject(t)
			control, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer control.Close()
			// The descendant inherits stdout and stderr. It connects only after
			// its launcher has exited, and lives until killed or the test closes
			// the connection. EOF on this connection proves it released its fds.
			p.installInterruptCompiler(t, fmt.Sprintf(`import {spawn} from "node:child_process";
import fs from "node:fs";
import net from "node:net";
import {setTimeout} from "node:timers/promises";
if (process.argv[2] === "hold") {
    while (process.ppid === Number(process.argv[3])) await setTimeout(10);
    const control = net.connect(%d, "127.0.0.1");
    control.on("end", () => process.exit(0));
} else {
    fs.readFileSync(0);
    if (process.argv.includes("--salesforce-import-references") && %q === "compile") {
        console.log("[]");
    } else {
        spawn(process.execPath, [process.argv[1], "hold", String(process.pid)],
            {stdio: ["ignore", "inherit", "inherit"]}).unref();
    }
}
`, control.Addr().(*net.TCPAddr).Port, phase))
			addr := interruptServerAddress(t)
			cmd, capability := p.startServer(t, addr)
			requestInterruptModule(t, addr, capability)
			if err := control.SetDeadline(time.Now().Add(testutil.Deadline(10 * time.Second))); err != nil {
				t.Fatal(err)
			}
			descendant, err := control.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer descendant.Close()
			waitInterruptCommand(t, cmd, syscall.SIGTERM, 0)
			if err := descendant.SetReadDeadline(time.Now().Add(testutil.Deadline(time.Second))); err != nil {
				t.Fatal(err)
			}
			if _, err := descendant.Read(make([]byte, 1)); err != io.EOF {
				t.Errorf("compiler descendant still holds its connection: %v", err)
			}
			p.checkClean(t)
		})
	}
}
