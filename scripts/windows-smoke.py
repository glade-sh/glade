#!/usr/bin/env python3
"""Run a built Windows archive the way a user does: windows-smoke.py <dist> <version> <arch> [<other dist> <other version>].

It unpacks the archive, runs version, doctor, check and test on a small project
with CRLF line ends, starts and stops the server, and installs, updates and
uninstalls with install.ps1. It also checks what the installer must leave alone:
files, folders, PATH entries and credentials that were there before, and the
installed version when an archive is damaged. It needs a Windows computer and
changes the current user's PATH, so it is for a throwaway runner.
With a second build it also updates from one version to the other and back.
"""

import hashlib
import json
import os
from pathlib import Path
import secrets
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import traceback
import urllib.error
import urllib.request
import zipfile

ROOT = Path(__file__).resolve().parents[1]

PROJECT = {
    "sfdx-project.json": '{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"64.0"}\n',
    "force-app/main/default/classes/Adder.cls": "public class Adder {\n    public static Integer add(Integer a, Integer b) {\n        return a + b;\n    }\n}\n",
    "force-app/main/default/classes/AdderTest.cls": "@IsTest\nprivate class AdderTest {\n    @IsTest static void adds() {\n        insert new Account(Name = 'Windows');\n        System.assertEquals(1, [SELECT COUNT() FROM Account]);\n        System.assertEquals(3, Adder.add(1, 2));\n    }\n}\n",
}
CLASS_META = '<?xml version="1.0" encoding="UTF-8"?>\n<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">\n    <apiVersion>64.0</apiVersion>\n    <status>Active</status>\n</ApexClass>\n'


def step(text):
    print(f"== {text}", flush=True)


class part:
    """A part of the run. A failure is recorded and the next part still runs, so one run shows all that is wrong."""

    failures = []

    def __init__(self, text):
        self.text = text

    def __enter__(self):
        step(self.text)

    def __exit__(self, kind, error, trace):
        if error is None:
            print(f"-- passed: {self.text}", flush=True)
            return False
        for server in Server.started:
            if server.process.poll() is None:
                server.process.kill()
        if not isinstance(error, SystemExit):
            traceback.print_exception(kind, error, trace)
        self.failures.append(f"{self.text}: {error}")
        print(f"-- FAILED: {self.text}: {error}", flush=True)
        return isinstance(error, (Exception, SystemExit))


def execute(command, env, cwd, timeout=900):
    print("+ " + " ".join(str(part) for part in command), flush=True)
    result = subprocess.run([str(part) for part in command], env=env, cwd=cwd, timeout=timeout,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, encoding="utf-8", errors="replace")
    print(result.stdout + result.stderr, flush=True)
    return result


def run(command, env, cwd):
    result = execute(command, env, cwd)
    if result.returncode != 0:
        raise SystemExit(f"command failed with {result.returncode}: {command[0]}")
    return result.stdout


def refused(command, env, cwd, reason):
    result = execute(command, env, cwd)
    # PowerShell breaks long error lines at the console width, also inside words.
    output = "".join((result.stdout + result.stderr).split())
    if result.returncode == 0 or "".join(reason.split()) not in output:
        raise SystemExit(f"command ended with {result.returncode}; want a refusal that says: {reason}")


def check_parser(command, env, cwd):
    """doctor exits 1 while a project has no glade.yml; only the parser counts here."""
    result = execute([*command, "doctor", "--json"], env, cwd)
    try:
        ready = json.loads(result.stdout)["parserOK"]
    except (ValueError, KeyError, TypeError):
        raise SystemExit(f"doctor printed no JSON report (exit code {result.returncode})")
    if ready is not True:
        raise SystemExit("parser is not available")


def owner_capability(server):
    """The server writes its owner's credentials to a file and prints only the path."""
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline:
        for line in server.log.read_text(encoding="utf-8", errors="replace").splitlines():
            label, _, path = line.partition("Owner credentials  ")
            if not label and path and Path(path).is_file():
                return json.loads(Path(path).read_text(encoding="utf-8"))["capability"]
        if server.process.poll() is not None:
            break
        time.sleep(0.5)
    raise SystemExit("server named no owner credentials:\n" + server.log.read_text(encoding="utf-8", errors="replace"))


def request_services(port, headers):
    request = urllib.request.Request(f"http://127.0.0.1:{port}/services/data/", headers=headers)
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            return response.status, response.read()
    except urllib.error.HTTPError as error:
        return error.code, b""


def check_services(port, capability):
    """The server refuses a stranger and lists its API versions for its owner."""
    status, _ = request_services(port, {})
    if status != 401:
        raise SystemExit(f"server answered {status} to a request without credentials, want 401")
    status, body = request_services(port, {"X-Glade-Capability": capability})
    if status != 200:
        raise SystemExit(f"server answered {status} to /services/data/")
    try:
        versions = [entry["version"] for entry in json.loads(body)]
    except (ValueError, KeyError, TypeError):
        versions = []
    if not versions:
        raise SystemExit("server answered /services/data/ without API versions")


def write_project(folder):
    files = dict(PROJECT)
    for name in ("Adder", "AdderTest"):
        files[f"force-app/main/default/classes/{name}.cls-meta.xml"] = CLASS_META
    for relative, text in files.items():
        path = folder / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        # CRLF, as Git for Windows checks text out by default.
        path.write_bytes(text.replace("\n", "\r\n").encode("utf-8"))


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


class Server:
    """A server in its own process group, stopped the way Ctrl+Break stops it."""

    started = []

    def __init__(self, command, env, cwd, port, log):
        self.port = port
        self.log = log
        with log.open("wb") as output:
            self.process = subprocess.Popen([str(part) for part in command], env=env, cwd=cwd, stdout=output, stderr=output,
                                            creationflags=getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0))
        self.started.append(self)

    def wait_until_listening(self):
        deadline = time.monotonic() + 120
        while time.monotonic() < deadline:
            if self.process.poll() is not None:
                break
            with socket.socket() as probe:
                if probe.connect_ex(("127.0.0.1", self.port)) == 0:
                    return
            time.sleep(0.5)
        raise SystemExit("server did not listen:\n" + self.log.read_text(errors="replace"))

    def stop(self):
        # A server that ended by itself has not been stopped, whatever its code.
        if self.process.poll() is not None:
            raise SystemExit(f"server ended by itself with {self.process.returncode}:\n" + self.log.read_text(errors="replace"))
        self.process.send_signal(getattr(signal, "CTRL_BREAK_EVENT", signal.SIGINT))
        try:
            code = self.process.wait(timeout=30)
        except subprocess.TimeoutExpired:
            self.process.kill()
            raise SystemExit("server did not stop on Ctrl+Break:\n" + self.log.read_text(errors="replace"))
        print(self.log.read_text(errors="replace"), flush=True)
        # 0xC000013A means that Windows ended the program: it did not handle the event.
        if code != 0:
            raise SystemExit(f"server ended with {code:#x} on Ctrl+Break instead of shutting down")


def check_program(command, env, project, work):
    """Everything a user does with glade before an installation. Also runs on Linux."""
    step("run the program")
    run([*command, "version"], env, work)
    write_project(project)
    check_parser(command, env, project)
    run([*command, "check", "--project", project], env, project)
    output = run([*command, "test", "--project", project, "--class", "AdderTest"], env, project)
    if "1 passed" not in output:
        raise SystemExit("the test did not pass")

    step("server start and stop")
    port = free_port()
    server = Server([*command, "server", "--project", project, "--addr", f"127.0.0.1:{port}"], env, project, port, work / "server.log")
    try:
        server.wait_until_listening()
        check_services(port, owner_capability(server))
        server.stop()
    finally:
        if server.process.poll() is None:
            server.process.kill()


POWERSHELL = ("System32", "WindowsPowerShell", "v1.0", "powershell.exe")


def powershell(*arguments, shell=None):
    return [shell or Path(os.environ["SystemRoot"]).joinpath(*POWERSHELL), "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", *arguments]


def installer(*arguments, shell=None):
    return powershell("-File", ROOT / "site/install.ps1", *arguments, shell=shell)


def through_iex(shell=None):
    """The documented command, with the script from a file. It prints what the caller's session sees afterwards."""
    source = ROOT / "site/install.ps1"
    return powershell("-Command", f"$text = Get-Content -Raw -LiteralPath '{source}'; $text | Invoke-Expression; "
                      "Write-Output \"GH_TOKEN=$env:GH_TOKEN GH_HOST=$($null -eq $env:GH_HOST) GLADE_HOME=$($null -eq $env:GLADE_HOME)\"", shell=shell)


def interrupted(command, env, cwd, reached):
    """Start an installation and end it, with everything it started, as soon as reached() is true."""
    print("+ (to be interrupted) " + " ".join(str(value) for value in command), flush=True)
    process = subprocess.Popen([str(value) for value in command], env=env, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    deadline = time.monotonic() + 600
    while not reached():
        if process.poll() is not None or time.monotonic() > deadline:
            process.kill()
            raise SystemExit(f"the installation ended with {process.returncode} before it could be interrupted")
        time.sleep(0.002)
    subprocess.run(["taskkill", "/T", "/F", "/PID", str(process.pid)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    process.wait(timeout=60)


def packaged(folder):
    """The digests of the installed toolchain files."""
    return {name: digest for name, digest in snapshot(folder).items()
            if digest != "folder" and name.split("/")[0] in ("third_party", "lwcruntime", "editor")}


def packaged_in(archive):
    prefix = "share/glade/"
    with zipfile.ZipFile(archive) as source:
        names = [name[len(prefix):] for name in source.namelist() if name.startswith(prefix) and not name.endswith("/")]
        return {name: hashlib.sha256(source.read(prefix + name)).hexdigest() for name in names if "/" in name}


def check_installed(program, share, version, archive, env, cwd):
    """The program, its toolchain and nothing else: no older files, no leftovers of an installation."""
    if run([program, "version"], env, cwd).strip() != f"glade {version}":
        raise SystemExit(f"{program} is not version {version}")
    with zipfile.ZipFile(archive) as source:
        if hashlib.sha256(program.read_bytes()).digest() != hashlib.sha256(source.read("glade.exe")).digest():
            raise SystemExit(f"{program} differs from the archive of {version}")
    have, want = packaged(share), packaged_in(archive)
    if have != want:
        names = sorted(name for name in have.keys() | want.keys() if have.get(name) != want.get(name))
        raise SystemExit(f"the toolchain differs from the archive of {version}: {names[:20]}")
    run([program, "toolchain", "status"], env, cwd)
    left = [path.name for path in [*share.glob(".install-txn.*"), *share.glob("kept-by-glade-install-*"), *program.parent.glob(".install-txn.*")]]
    if left:
        raise SystemExit(f"an installation left {left}")


def user_path():
    import winreg
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
        try:
            return winreg.QueryValueEx(key, "Path")[0]
        except FileNotFoundError:
            return ""


def set_user_path(value):
    import winreg
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment", 0, winreg.KEY_SET_VALUE) as key:
        winreg.SetValueEx(key, "Path", 0, winreg.REG_EXPAND_SZ, value)


def snapshot(folder):
    """Every file and folder below folder, except the two lock files."""
    found = {}
    for path in sorted(folder.rglob("*")):
        if path.name in (".install.lock", ".glade-install.lock"):
            continue
        found[path.relative_to(folder).as_posix()] = "folder" if path.is_dir() else hashlib.sha256(path.read_bytes()).hexdigest()
    return found


def unchanged(before, folder, what):
    after = snapshot(folder)
    if after != before:
        names = sorted(name for name in before.keys() | after.keys() if before.get(name) != after.get(name))
        raise SystemExit(f"{what} changed {folder}: {names[:20]}")


def publish(folder, version, archive, manifest):
    """Lay out a download host as install.ps1 reads it. Returns its URL."""
    release = folder / version
    release.mkdir(parents=True)
    shutil.copy(archive, release)
    shutil.copy(manifest, release / "release-manifest.json")
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    (release / "SHA256SUMS.txt").write_text(f"{digest}  ./{archive.name}\n", newline="\n")
    return folder.as_uri()


def rewrite(archive, target, change):
    """Copy a zip; change(name, data) returns the new data, or None to drop the member."""
    target.parent.mkdir(parents=True)
    with zipfile.ZipFile(archive) as source, zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as output:
        for member in source.infolist():
            data = change(member.filename, source.read(member))
            if data is not None:
                output.writestr(member.filename, data)
    return target


def main(dist, version, arch, other_dist=None, other_version=None):
    # A runner's console is not UTF-8, and glade prints marks such as a check.
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    dist = Path(dist).resolve()
    archive = dist / f"glade_{version}_windows_{arch}.zip"
    manifest = dist / f"release-manifest-windows-{arch}.json"
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    if (dist / f"{archive.name}.sha256").read_text().split() != [digest, f"./{archive.name}"]:
        raise SystemExit("archive checksum file does not match the archive")

    # Not mkdtemp: Python gives its folder an access list of its own, and glade
    # keeps server credentials only below folders with the usual ones.
    work = Path(tempfile.gettempdir()).resolve() / f"glade smoke {secrets.token_hex(4)}"  # the space is part of the test
    work.mkdir()
    system = os.environ["SystemRoot"]
    node = shutil.which("node")
    # No compiler on PATH: glade.exe must not need its DLLs.
    path = [rf"{system}\System32", system, rf"{system}\System32\WindowsPowerShell\v1.0"]
    if node:
        path.append(str(Path(node).parent))
    home = work / "home"
    # Every Windows profile has this folder. The server keeps its credentials there.
    (home / "AppData" / "Local").mkdir(parents=True)
    env = {key: value for key, value in os.environ.items() if not key.upper().startswith(("GLADE_", "GH_", "GITHUB_", "XDG_"))}
    env = {key: value for key, value in env.items() if key.upper() not in ("PATH", "PSMODULEPATH")}
    env.update(Path=os.pathsep.join(path), USERPROFILE=str(home), HOME=str(home), LOCALAPPDATA=str(home / "AppData" / "Local"))

    unpacked = work / "unpacked"
    with zipfile.ZipFile(archive) as source:
        source.extractall(unpacked)
    glade = unpacked / "glade.exe"
    project = work / "project"
    share = home / ".local" / "share" / "glade"
    install_dir = work / "programs" / "bin"
    installed = install_dir / "glade.exe"
    original_path = user_path()
    base = publish(work / "release", version, archive, manifest)
    install_env = dict(env, GLADE_DOWNLOAD_BASE=base, GLADE_VERSION=version, GLADE_INSTALL_DIR=str(install_dir))
    with part("an unpacked program"):
        check_program([glade], env, project, work)

    with part("an unpacked archive finds its own toolchain"):
        status = json.loads(run([glade, "toolchain", "status", "--json"], env, project))
        if not status["ok"] or not os.path.samefile(status["path"], unpacked / "share" / "glade"):
            raise SystemExit(f"unexpected toolchain: {status}")

    with part("the persistent test server says that it is not available"):
        refused([glade, "test", "serve", "--project", project], env, project, "is not available on Windows")
        refused([glade, "test", "daemon", "stop", "--project", project], env, project, "is not available on Windows")
        run([glade, "test", "daemon", "status", "--project", project], env, project)

    with part("nothing is removed or replaced that was there before"):
        other = work / "other work"
        for name in ("editor/notes.txt", "third_party/library/keep.txt", "lwcruntime/keep.txt"):
            (other / name).parent.mkdir(parents=True, exist_ok=True)
            (other / name).write_text("personal\n")
        before = snapshot(other)
        other_env = dict(install_env, GLADE_HOME=str(other), GLADE_INSTALL_DIR=str(other))
        run(installer("-Uninstall"), other_env, work)
        if (other / ".install.lock").exists():
            raise SystemExit("an uninstall without an installation wrote a lock file")
        unchanged(before, other, "an uninstall without an installation")
        refused(installer(), other_env, work, "was not written by this installer")
        unchanged(before, other, "a refused installation")
        program_dir = work / "other programs"
        program_dir.mkdir()
        (program_dir / "glade.exe").write_bytes(b"another program")
        before = snapshot(program_dir)
        refused(installer(), dict(install_env, GLADE_INSTALL_DIR=str(program_dir), GLADE_HOME=str(work / "unused home")), work, "was not written by this installer")
        unchanged(before, program_dir, "a refused installation")

    with part("a lock file with another name or other content is left alone"):
        linked = work / "linked home"
        linked.mkdir()
        (work / "letter.txt").write_text("hello")
        os.link(work / "letter.txt", linked / ".install.lock")
        refused(installer(), dict(install_env, GLADE_HOME=str(linked)), work, "hard links")
        if (work / "letter.txt").read_text() != "hello":
            raise SystemExit("the installer changed a file through its lock")
        os.unlink(linked / ".install.lock")
        (linked / ".install.lock").write_text("hello")
        refused(installer(), dict(install_env, GLADE_HOME=str(linked)), work, "content that is not Glade's")
        if (linked / ".install.lock").read_text() != "hello":
            raise SystemExit("the installer changed a lock file that is not its own")

    with part("install with install.ps1"):
        run(installer(), install_env, work)
        run([installed, "version"], env, project)
        status = json.loads(run([installed, "toolchain", "status", "--json"], env, project))
        if not status["ok"] or not os.path.samefile(status["path"], share):
            raise SystemExit(f"unexpected toolchain: {status}")
        if str(install_dir) not in user_path().split(";"):
            raise SystemExit("installer did not add its folder to the user PATH")

    with part("update in place while the program runs"):
        (share / "editor").mkdir(exist_ok=True)
        (share / "editor" / "notes.txt").write_text("personal\n")
        port = free_port()
        server = Server([installed, "server", "--project", project, "--addr", f"127.0.0.1:{port}"], env, project, port, work / "running.log")
        server.wait_until_listening()
        inode = installed.stat().st_ino
        update_env = dict(install_env, GLADE_UPDATE_ALLOW_SHELL="1")
        del update_env["GLADE_INSTALL_DIR"]
        run([installed, "update"], update_env, project)
        if installed.stat().st_ino == inode:
            raise SystemExit("update did not replace the running program")
        run([installed, "version"], env, project)
        server.stop()
        notes = list(share.glob("kept-by-glade-install-*/editor/notes.txt"))
        if len(notes) != 1 or notes[0].read_text() != "personal\n":
            raise SystemExit("an update lost a file that the installer did not write")

    with part("run through iex; the caller's credentials stay"):
        tools = work / "tools"
        tools.mkdir()
        (tools / "gh.cmd").write_text('@echo off\r\n>>"%~dp0seen.txt" echo %GH_TOKEN%\r\nexit /b 0\r\n', newline="")
        caller = dict(install_env, GH_TOKEN="caller-value", GLADE_GITHUB_TOKEN="installer-value", Path=env["Path"] + os.pathsep + str(tools))
        output = run(through_iex(), caller, work)
        if "GH_TOKEN=caller-value GH_HOST=True GLADE_HOME=True" not in output:
            raise SystemExit("the installer changed the caller's environment")
        if set((tools / "seen.txt").read_text().split()) != {"installer-value"}:
            raise SystemExit("gh did not get the installer's token")
        if list(install_dir.glob("glade.exe.old-*")) or list(share.glob(".install-txn.*")):
            raise SystemExit("an install left old programs or a transaction behind")

    with part("a damaged download changes nothing"):
        before, before_programs, inode = snapshot(share), snapshot(install_dir), installed.stat().st_ino
        payload = "share/glade/PAYLOAD-SHA256SUMS.txt"
        launcher = "share/glade/third_party/lwc/compile.mjs"
        whoami = (Path(system) / "System32" / "whoami.exe").read_bytes()
        variants = {
            "only the program": (lambda name, data: data if name == "glade.exe" else None, "is incomplete"),
            "a file is missing": (lambda name, data: None if name == launcher else data, "It lacks third_party/lwc/compile.mjs"),
            "a file is changed": (lambda name, data: b"changed" if name == launcher else data, "has a damaged file"),
            # Its list matches, but the program was built with other files.
            "another toolchain": (lambda name, data: b"changed" if name == launcher else
                                  data.replace(launcher_digest(data, launcher), hashlib.sha256(b"changed").hexdigest().encode()) if name == payload else data,
                                  "cannot use the toolchain"),
            "another program": (lambda name, data: whoami if name == "glade.exe" else data, "did not report version"),
        }
        for name, (change, reason) in variants.items():
            print(f"-- {name}", flush=True)
            damaged = rewrite(archive, work / name / archive.name, change)
            refused(installer(), dict(install_env, GLADE_DOWNLOAD_BASE=publish(work / name / "host", version, damaged, manifest)), work, reason)
            unchanged(before, share, name)
            unchanged(before_programs, install_dir, name)
        sums = work / "release" / version / "SHA256SUMS.txt"
        sums.write_text(f"{'0' * 64}  ./{archive.name}\n", newline="\n")
        try:
            refused(installer(), install_env, work, "checksum verification failed")
        finally:
            sums.write_text(f"{digest}  ./{archive.name}\n", newline="\n")
        unchanged(before, share, "a wrong checksum")
        if installed.stat().st_ino != inode:
            raise SystemExit("a damaged download replaced the program")

    with part("a release without a Windows archive says so"):
        document = json.loads(manifest.read_text(encoding="utf-8"))
        document["assets"] = [dict(document["assets"][0], os="linux", arch="amd64")]
        (work / "unix.json").write_text(json.dumps(document), encoding="utf-8")
        refused(installer(), dict(install_env, GLADE_DOWNLOAD_BASE=publish(work / "unix", version, archive, work / "unix.json")), work, "has no Windows archive")
        unchanged(before, share, "a release without a Windows archive")

    with part("uninstall"):
        (share / "lwcruntime" / "keep.txt").write_text("personal\n")
        run(installer("-Uninstall"), install_env, work)
        left = [name for name in snapshot(share) if name != "lwcruntime" and name.split("/")[0] in ("third_party", "lwcruntime", "editor")]
        if installed.exists() or left != ["lwcruntime/keep.txt"]:
            raise SystemExit(f"uninstall left or removed the wrong files: {left}")
        if user_path() != original_path:
            raise SystemExit("uninstall did not put the user PATH back as it was")

    with part("a PATH entry that was there before stays"):
        second = work / "second"
        second_env = dict(install_env, GLADE_INSTALL_DIR=str(second / "bin"), GLADE_HOME=str(second / "home"))
        mine = f"{second / 'bin'};{original_path}"
        set_user_path(mine)
        try:
            run(installer(), second_env, work)
            run(installer("-Uninstall"), second_env, work)
            if user_path() != mine:
                raise SystemExit("the installer changed a PATH entry that was there before")
        finally:
            set_user_path(original_path)

    # What follows installs into folders of its own, each time from nothing.
    other_archive = None
    if other_dist:
        other_archive = Path(other_dist).resolve() / f"glade_{other_version}_windows_{arch}.zip"
        publish(work / "release", other_version, other_archive, Path(other_dist).resolve() / f"release-manifest-windows-{arch}.json")

    def place(name):
        """Program, toolchain folder and environment of an installation of its own."""
        folder = work / name
        return folder / "bin" / "glade.exe", folder / "home", dict(
            install_env, GLADE_INSTALL_DIR=str(folder / "bin"), GLADE_HOME=str(folder / "home"), GLADE_NO_MODIFY_PATH="1", GLADE_UPDATE_ALLOW_SHELL="1")

    if other_archive:
        with part("update to another build and back"):
            if packaged_in(archive) == packaged_in(other_archive):
                raise SystemExit("the two builds have the same toolchain files")
            program, toolchain, place_env = place("two builds")
            run(installer(), place_env, work)
            check_installed(program, toolchain, version, archive, place_env, work)
            run([program, "update"], dict(place_env, GLADE_VERSION=other_version), work)
            check_installed(program, toolchain, other_version, other_archive, place_env, work)
            run([program, "update"], place_env, work)
            check_installed(program, toolchain, version, archive, place_env, work)
            run(installer("-Uninstall"), place_env, work)
            if program.exists() or packaged(toolchain):
                raise SystemExit("uninstall after two updates left files")

    with part("an interrupted update is started again"):
        program, toolchain, place_env = place("interrupted")
        next_version, next_archive = (other_version, other_archive) if other_archive else (version, archive)
        up, down = dict(place_env, GLADE_VERSION=next_version), place_env
        run(installer(), down, work)

        def stands(present, absent=()):
            return any(all((folder / name).exists() for name in present) and not any((folder / name).exists() for name in absent)
                       for folder in toolchain.glob(".install-txn.*"))

        print("-- while the new version is unpacked", flush=True)
        interrupted(installer(), up, work, lambda: stands(["stage/third_party/lwc"], ["started"]))
        if run([program, "version"], place_env, work).strip() != f"glade {version}" or packaged(toolchain) != packaged_in(archive):
            raise SystemExit("the installed version is not whole after an interrupted update")
        run([program, "toolchain", "status"], place_env, work)
        run(installer(), up, work)
        check_installed(program, toolchain, next_version, next_archive, place_env, work)

        print("-- between the toolchain and the program", flush=True)
        # An open file without delete sharing keeps the installer at the program for five seconds.
        with program.open("rb"):
            interrupted(installer(), down, work, lambda: stands(["started", "backup/third_party", "backup/lwcruntime"], ["committed"]))
        refused([program, "toolchain", "status"], place_env, work, "interrupted installer transaction; rerun the installer")
        run(installer(), down, work)
        check_installed(program, toolchain, version, archive, place_env, work)

        print("-- while the old version is removed", flush=True)
        interrupted(installer(), up, work, lambda: stands(["committed"]))
        run(installer(), up, work)
        check_installed(program, toolchain, next_version, next_archive, place_env, work)

        print("-- between the toolchain and the program, then uninstall", flush=True)
        with program.open("rb"):
            interrupted(installer(), down, work, lambda: stands(["started", "backup/third_party", "backup/lwcruntime"], ["committed"]))
        run(installer("-Uninstall"), down, work)
        if program.exists() or packaged(toolchain) or list(toolchain.glob(".install-txn.*")):
            raise SystemExit("uninstall after an interrupted update left files")

    pwsh = shutil.which("pwsh")
    with part("PowerShell 7 runs the installer"):
        if not pwsh:
            raise SystemExit("pwsh is not on this computer")
        seven = work / "seven"
        program, toolchain = seven / "bin" / "glade.exe", seven / "home"
        seven_env = dict(install_env, GLADE_INSTALL_DIR=str(program.parent), GLADE_HOME=str(toolchain))
        toolchain.mkdir(parents=True)
        (work / "seven.txt").write_text("hello")
        os.link(work / "seven.txt", toolchain / ".install.lock")
        refused(installer(shell=pwsh), seven_env, work, "hard links")
        if (work / "seven.txt").read_text() != "hello":
            raise SystemExit("the installer changed a file through its lock")
        os.unlink(toolchain / ".install.lock")
        run(installer(shell=pwsh), seven_env, work)
        check_installed(program, toolchain, version, archive, seven_env, work)
        if str(program.parent) not in user_path().split(";"):
            raise SystemExit("installer did not add its folder to the user PATH")
        caller = dict(seven_env, GH_TOKEN="caller-value", GLADE_GITHUB_TOKEN="installer-value", XDG_DATA_HOME=str(seven / "data"),
                      Path=seven_env["Path"] + os.pathsep + str(work / "tools"))
        del caller["GLADE_HOME"]
        output = run(through_iex(pwsh), caller, work)
        if "GH_TOKEN=caller-value GH_HOST=True GLADE_HOME=True" not in output:
            raise SystemExit("the installer changed the caller's environment")
        check_installed(program, seven / "data" / "glade", version, archive, dict(env, XDG_DATA_HOME=str(seven / "data")), work)
        damaged = work / "a file is changed" / "host"
        refused(installer(shell=pwsh), dict(seven_env, GLADE_DOWNLOAD_BASE=damaged.as_uri()), work, "has a damaged file")
        check_installed(program, toolchain, version, archive, seven_env, work)
        run(installer("-Uninstall", shell=pwsh), seven_env, work)
        if program.exists() or packaged(toolchain) or user_path() != original_path:
            raise SystemExit("uninstall left the program, the toolchain or the PATH entry")

    with part("a profile folder with a space and letters outside ASCII"):
        # Where Windows puts it: deeper, the paths would pass the limit of Windows PowerShell.
        profile = Path(os.environ["SystemDrive"] + "\\Users") / "Zo\u00eb M\u00fcller \u65e5\u672c"
        local = profile / "AppData" / "Local"
        (local / "Temp").mkdir(parents=True)
        profile_env = {name: value for name, value in install_env.items() if name != "GLADE_INSTALL_DIR"}
        profile_env.update(USERPROFILE=str(profile), HOME=str(profile), LOCALAPPDATA=str(local), TEMP=str(local / "Temp"), TMP=str(local / "Temp"),
                           GLADE_UPDATE_ALLOW_SHELL="1")
        program, toolchain = local / "Programs" / "glade" / "bin" / "glade.exe", profile / ".local" / "share" / "glade"
        for shell in [None, pwsh]:
            run(installer(shell=shell), profile_env, profile)  # a new terminal starts there
            check_installed(program, toolchain, version, archive, profile_env, work)
            if str(program.parent) not in user_path().split(";"):
                raise SystemExit("installer did not add its folder to the user PATH")
            run([program, "update"], profile_env, profile)
            check_installed(program, toolchain, version, archive, profile_env, work)
            if not shell:
                (profile / "logs").mkdir()
                check_program([program], profile_env, profile / "project", profile / "logs")
            run(installer("-Uninstall", shell=shell), profile_env, profile)
            if program.exists() or packaged(toolchain) or user_path() != original_path:
                raise SystemExit("uninstall left the program, the toolchain or the PATH entry")

    with part("the installer leaves no variable behind"):
        import winreg
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
            names = [winreg.EnumValue(key, index)[0] for index in range(winreg.QueryInfoKey(key)[1])]
        if any(name.upper().startswith("GLADE") for name in names):
            raise SystemExit(f"user variables: {names}")

    if part.failures:
        raise SystemExit("windows smoke failed:\n" + "\n".join(part.failures))
    print("windows smoke: OK")


def launcher_digest(sums, name):
    """The digest that a payload list has for name."""
    return next(line for line in sums.splitlines() if line.endswith(b"  " + name.encode()))[:64]


if __name__ == "__main__":
    if len(sys.argv) not in (4, 6):
        raise SystemExit(__doc__)
    main(*sys.argv[1:])
