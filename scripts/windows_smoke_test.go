package scripts

import (
	"os/exec"
	"strings"
	"testing"
)

// Each check of the Windows smoke script must fail for the wrong answer. The
// server and the program are small stand-ins.
func TestWindowsSmokeChecksRefuseWrongAnswers(t *testing.T) {
	const program = `
import http.server, importlib.util, os, pathlib, signal, sys, tempfile, threading
spec = importlib.util.spec_from_file_location("smoke", "windows-smoke.py")
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)
work = pathlib.Path(tempfile.mkdtemp())

def outcome(call):
    try:
        call()
        return "ok"
    except SystemExit as error:
        return str(error)

def expect(name, got, want):
    if want not in got or (want == "ok" and got != "ok"):
        raise SystemExit(f"{name}: got {got!r}, want {want!r}")

for name, status, body, want in [
    ("versions", 200, b'[{"version":"64.0","url":"/services/data/v64.0"}]', "ok"),
    ("server error", 500, b"[]", "server answered 500"),
    ("not found", 404, b"[]", "server answered 404"),
    ("no versions", 200, b"[]", "without API versions"),
    ("an error page", 200, b"<html>", "without API versions"),
    ("open to anyone", None, b"[]", "without credentials, want 401"),
]:
    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            known = self.headers.get("X-Glade-Capability") == "test-capability"
            self.send_response(200 if status is None else status if known else 401)
            self.end_headers()
            self.wfile.write(body)
        def log_message(self, *args): pass
    server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    expect(name, outcome(lambda: smoke.check_services(server.server_port, "test-capability")), want)
    server.shutdown()

listen = "import signal,socket,sys,time\nsignal.signal(signal.SIGINT, lambda *a: sys.exit(CODE))\ns=socket.socket();s.bind(('127.0.0.1',PORT));s.listen()\ntime.sleep(60)\n"
def started(code):
    port = smoke.free_port()
    text = listen.replace("CODE", str(code)).replace("PORT", str(port))
    server = smoke.Server([sys.executable, "-c", text], dict(os.environ), work, port, work / "log")
    server.wait_until_listening()
    return server
expect("clean stop", outcome(started(0).stop), "ok")
expect("failed stop", outcome(started(1).stop), "server ended with 0x1")
ended = smoke.Server([sys.executable, "-c", ""], dict(os.environ), work, 1, work / "log")
ended.process.wait()
expect("ended before the stop", outcome(ended.stop), "server ended by itself")

def doctor(text, code):
    return outcome(lambda: smoke.check_parser([sys.executable, "-c", f"import sys;print({text!r});sys.exit({code})"], dict(os.environ), work))
expect("project not ready", doctor('{"parserOK": true}', 1), "ok")
expect("no parser", doctor('{"parserOK": false}', 1), "parser is not available")
expect("no report", doctor("crashed", 2), "printed no JSON report")

expect("refusal", outcome(lambda: smoke.refused([sys.executable, "-c", "import sys;sys.exit('was not writ\\nten by it')"], dict(os.environ), work, "not written")), "ok")
expect("another refusal", outcome(lambda: smoke.refused([sys.executable, "-c", "import sys;sys.exit('no')"], dict(os.environ), work, "not written")), "want a refusal")
expect("no refusal", outcome(lambda: smoke.refused([sys.executable, "-c", "print('not written')"], dict(os.environ), work, "not written")), "want a refusal")

folder = work / "folder"
folder.mkdir()
(folder / "notes.txt").write_text("personal")
before = smoke.snapshot(folder)
expect("same files", outcome(lambda: smoke.unchanged(before, folder, "it")), "ok")
(folder / "notes.txt").unlink()
expect("lost file", outcome(lambda: smoke.unchanged(before, folder, "it")), "notes.txt")
print("smoke checks: OK")
`
	if out, err := exec.Command("python3", "-c", program).CombinedOutput(); err != nil || !strings.Contains(string(out), "smoke checks: OK") {
		t.Fatalf("smoke checks: %v\n%s", err, out)
	}
}
