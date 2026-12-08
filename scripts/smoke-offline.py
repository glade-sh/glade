#!/usr/bin/env python3
"""Exercise the Glade binary with outbound socket calls blocked on Linux."""

import argparse
from contextlib import contextmanager, suppress
import http.client
import json
import os
from pathlib import Path
import select
import shutil
import signal
import subprocess
import sys
import tempfile
import time
from urllib.parse import urlencode

from smoke_listener import read_listener_credentials


OUTBOUND = "connect", "sendto", "sendmsg", "sendmmsg"
TIMEOUT = 60


DEPLOY = """
Metadata.DeployContainer container = new Metadata.DeployContainer();
Metadata.CustomMetadata item = new Metadata.CustomMetadata();
item.fullName = 'Feature.OfflineSmoke';
item.label = 'Offline Smoke';
Metadata.CustomMetadataValue value = new Metadata.CustomMetadataValue();
value.field = 'Enabled__c';
value.value = true;
item.values.add(value);
container.addMetadata(item);
Id deploymentId = Metadata.Operations.enqueueDeployment(container, new OfflineDeployCallback());
System.assertNotEquals(null, deploymentId);
"""

DEPLOY_CALLBACK = """
public class OfflineDeployCallback implements Metadata.DeployCallback {
    public void handleResult(Metadata.DeployResult result, Metadata.DeployCallbackContext context) {
        System.assert(result.done);
        System.assert(result.success);
        System.assertEquals('Succeeded', result.status.name());
        System.assertEquals(1, result.numberComponentsDeployed);
        System.assertEquals(0, result.numberComponentErrors);
        System.assertEquals('Feature.OfflineSmoke', result.details.componentSuccesses[0].fullName);
        System.debug('offline deploy callback passed');
    }
}
"""

ANONYMOUS = """
Feature__mdt feature = Feature__mdt.getInstance('OfflineSmoke');
System.assertEquals('Offline Smoke', feature.MasterLabel);
System.assertEquals(true, feature.Enabled__c);
System.debug('offline Apex passed');
"""

PROBE = """
import errno
import socket

for kind, attempt in (
    (socket.SOCK_STREAM, lambda s: s.connect(('127.0.0.1', 9))),
    (socket.SOCK_DGRAM, lambda s: s.sendto(b'probe', ('127.0.0.1', 9))),
):
    with socket.socket(socket.AF_INET, kind) as sock:
        try:
            attempt(sock)
        except OSError as error:
            if error.errno == errno.ENOENT:
                continue
        raise SystemExit('outbound syscall was not blocked by the guard')
"""


def require(condition, message):
    if not condition:
        raise ValueError(message)


class OfflineSmoke:
    def __init__(self, glade, strace, scratch):
        self.glade = glade
        self.strace = strace
        self.scratch = scratch
        self.project = scratch / "project"
        self.db = scratch / "org.sqlite"
        self.termination_requested = False
        self.defer_termination = False
        self.env = {
            "PATH": os.environ.get("PATH", os.defpath),
            "LC_ALL": "C",
            "GLADE_HOME": str(scratch / "glade-home"),
            "XDG_CONFIG_HOME": str(scratch / "config"),
            "XDG_DATA_HOME": str(scratch / "data"),
            "XDG_CACHE_HOME": str(scratch / "cache"),
            "GOMAXPROCS": os.environ.get("GOMAXPROCS", "1"),
        }

    def handle_sigterm(self, _signum, _frame):
        if self.termination_requested:
            return
        self.termination_requested = True
        if not self.defer_termination:
            self.check_termination()

    def check_termination(self):
        if self.termination_requested:
            raise SystemExit(128 + signal.SIGTERM)

    def trace_files(self, name):
        return self.scratch.glob(f"{name}.trace.*")

    @contextmanager
    def traced(self, name, command, expected=()):
        calls = ",".join(OUTBOUND)
        # Ignore SIGINT in strace so the server can handle group shutdown.
        args = [
            self.strace, "-ff", "-qq", "-I", "4", "--kill-on-exit",
            "-o", str(self.scratch / f"{name}.trace"),
            "-e", f"trace={calls}",
            "-e", f"inject={calls}:error=ENOENT",
            "--", *command,
        ]
        # Defer cancellation while acquiring or cleaning up the process group.
        self.defer_termination = True
        try:
            with subprocess.Popen(
                args, cwd=self.project, env=self.env, start_new_session=True,
                stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            ) as process:
                try:
                    self.defer_termination = False
                    self.check_termination()
                    yield process
                finally:
                    self.defer_termination = True
                    if process.poll() is None:
                        with suppress(ProcessLookupError):
                            os.killpg(process.pid, signal.SIGINT)
                        try:
                            process.communicate(timeout=5)
                        except subprocess.TimeoutExpired:
                            with suppress(ProcessLookupError):
                                os.killpg(process.pid, signal.SIGKILL)
                            process.wait()
                    if not self.termination_requested:
                        self.check_trace(name, expected)
        finally:
            self.defer_termination = False
            self.check_termination()

    def check_trace(self, name, expected):
        traces = list(self.trace_files(name))
        require(traces, f"{name} produced no syscall trace")
        attempted = []
        for trace in traces:
            for line in trace.read_text(errors="replace").splitlines():
                call = line.partition("(")[0]
                if call in OUTBOUND:
                    attempted.append(call)
        require(sorted(attempted) == sorted(expected),
                f"{name} attempted unexpected outbound calls ({', '.join(attempted)})")

    def run(self, name, *args, stdin=None, command=None, expected=()):
        with self.traced(name, command or [self.glade, *args], expected) as process:
            output, _ = process.communicate(stdin, timeout=TIMEOUT)
            require(process.returncode == 0, f"{name} exited with status {process.returncode}")
            return output

    def check_rest(self):
        with self.traced("REST", [
            self.glade, "server", "--project", ".", "--addr", "127.0.0.1:0", "--db", self.db,
        ]) as process:
            port, capability = read_listener_credentials(process, TIMEOUT)
            query = urlencode({"q": (
                "SELECT DeveloperName, Enabled__c FROM Feature__mdt "
                "WHERE DeveloperName = 'OfflineSmoke'"
            )})
            client = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
            try:
                client.request("GET", "/services/data/v65.0/query?" + query,
                               headers={"X-Glade-Capability": capability})
                response = client.getresponse()
                require(response.status == 200, f"REST query returned HTTP {response.status}")
                result = json.load(response)
                require(result["totalSize"] == 1 and result["done"] is True
                        and len(result["records"]) == 1, "REST query did not return one record")
                record = result["records"][0]
                require(record["attributes"]["type"] == "Feature__mdt"
                        and record["DeveloperName"] == "OfflineSmoke"
                        and record["Enabled__c"] is True, "REST returned the wrong record")
            finally:
                client.close()
            os.killpg(process.pid, signal.SIGINT)
            process.communicate(timeout=5)
            require(process.returncode == 0, f"REST shutdown exited with status {process.returncode}")

    def check_lsp(self):
        with self.traced("LSP", [self.glade, "lsp"]) as process:
            buffered = b""
            deadline = time.monotonic() + TIMEOUT

            def send(**message):
                body = json.dumps({"jsonrpc": "2.0", **message}).encode()
                process.stdin.write(f"Content-Length: {len(body)}\r\n\r\n".encode() + body)
                process.stdin.flush()

            def receive():
                nonlocal buffered
                while True:
                    header, separator, body = buffered.partition(b"\r\n\r\n")
                    if separator:
                        field, _, length = header.partition(b":")
                        require(field.lower() == b"content-length", "LSP response had invalid framing")
                        size = int(length)
                        require(size > 0, "LSP response had invalid content length")
                        if len(body) >= size:
                            buffered = body[size:]
                            return json.loads(body[:size])
                    remaining = deadline - time.monotonic()
                    if remaining <= 0 or not select.select([process.stdout], [], [], remaining)[0]:
                        raise ValueError("LSP response timed out")
                    chunk = os.read(process.stdout.fileno(), 65536)
                    require(chunk, "LSP closed stdout before sending the expected response")
                    buffered += chunk

            send(id=1, method="initialize", params={
                "processId": None, "rootUri": self.project.as_uri(),
                "capabilities": {"workspace": {"didChangeWatchedFiles": {"dynamicRegistration": True}}},
            })
            reply = receive()
            require(reply.get("id") == 1 and "result" in reply, "LSP did not return InitializeResult")
            require(reply["result"]["capabilities"]["definitionProvider"],
                    "LSP did not advertise definition support")

            send(method="initialized", params={})
            registration = receive()
            require(registration.get("method") == "client/registerCapability"
                    and "id" in registration, "LSP did not register watchers after initialized")
            require(any(entry["method"] == "workspace/didChangeWatchedFiles"
                        for entry in registration["params"]["registrations"]),
                    "LSP did not register for watched file changes")
            send(id=registration["id"], result=None)

            send(id=2, method="workspace/symbol", params={"query": "CustomMetadataTest"})
            reply = receive()
            require(reply.get("id") == 2 and "result" in reply, "LSP did not reply to workspace/symbol")
            require(any(symbol["name"] == "CustomMetadataTest" for symbol in reply["result"]),
                    "LSP did not find the indexed Apex class")
            process.communicate(timeout=TIMEOUT)
            require(process.returncode == 0, f"LSP exited with status {process.returncode}")

    def check(self):
        fixture = Path(__file__).resolve().parents[1] / "testdata/local-tests/custom-metadata"
        shutil.copytree(fixture, self.project)
        classes = self.project / "force-app/main/default/classes"
        (classes / "OfflineDeployCallback.cls").write_text(DEPLOY_CALLBACK)
        self.run("guard", command=[sys.executable, "-S", "-c", PROBE], expected=("connect", "sendto"))
        self.run("init", "init", "--yes")
        require((self.project / "glade.yml").is_file(), "init did not create glade.yml")
        output = self.run("deploy", "exec", "--project", ".", "--db", self.db, DEPLOY)
        require(b"offline deploy callback passed" in output, "deployment callback did not finish")
        require(self.db.is_file(), "local deploy did not create the org database")
        output = self.run("anonymous", "exec", "--project", ".", "--db", self.db, ANONYMOUS)
        require(b"offline Apex passed" in output, "anonymous Apex did not finish")
        report = json.loads(self.run("test", "test", "--json"))
        summary = report["summary"]
        require((summary["total"], summary["passed"], summary["failed"], summary["errors"],
                 summary["skipped"]) == (1, 1, 0, 0, 0)
                and [row["methodName"] for row in report["tests"]] == ["queriesLoadedCustomMetadata"],
                "the expected local Apex test did not pass")
        self.check_lsp()
        self.check_rest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("glade", type=Path, help="path to a built Glade binary")
    args = parser.parse_args()
    glade = args.glade.resolve()
    if not glade.is_file() or not os.access(glade, os.X_OK):
        parser.error("expected an executable Glade binary")
    strace = shutil.which("strace")
    if sys.platform != "linux" or not strace:
        parser.error("requires Linux and strace with --kill-on-exit support")

    try:
        with tempfile.TemporaryDirectory(prefix="glade-offline-") as scratch:
            smoke = OfflineSmoke(glade, strace, Path(scratch))
            signal.signal(signal.SIGTERM, smoke.handle_sigterm)
            smoke.check()
    except (ValueError, KeyError, OSError, subprocess.TimeoutExpired) as error:
        # TimeoutExpired includes the full subprocess command.
        detail = "command timed out" if isinstance(error, subprocess.TimeoutExpired) else str(error)
        parser.exit(1, f"offline smoke failed: {detail}\n")
    print("offline smoke passed (init, deploy, exec, test, LSP, REST)")


if __name__ == "__main__":
    main()
