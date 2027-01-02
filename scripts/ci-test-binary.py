#!/usr/bin/env python3
"""Build once per workflow; run the same Go tests and JSON coverage guards."""

import hashlib
import json
import os
import re
import shutil
import signal
from pathlib import Path
import subprocess
import sys
import threading
import time


GO = os.environ.get("CI_TEST_GO_COMMAND", "go")

def output(*args):
    return subprocess.check_output((GO, *args[1:]) if args[0] == "go" else args, text=True).strip()


def identity():
    return {
        "revision": output("git", "rev-parse", "HEAD"),
        "toolchain": json.loads(output("go", "env", "-json", "GOOS", "GOARCH", "GOVERSION", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT", "CC", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_LDFLAGS")),
    }


def digest(path):
    with path.open("rb") as source:
        result = hashlib.sha256()
        for chunk in iter(lambda: source.read(64 * 1024), b""):
            result.update(chunk)
        return result.hexdigest()


def build(directory, mode, packages):
    if mode not in ("test", "race") or not packages:
        raise ValueError("build requires test/race and packages")
    directory = Path(directory).resolve()
    directory.mkdir(parents=True, exist_ok=True)
    manifest_path = directory / "manifest.json"
    manifest_path.unlink(missing_ok=True)
    manifest = {"version": 1, **identity(), "mode": mode, "packages": {}}
    if manifest["toolchain"]["CGO_ENABLED"] != "1":
        raise ValueError("shared CI test binaries require CGO_ENABLED=1")
    for index, package in enumerate(packages):
        info = json.loads(output("go", "list", "-json", package))
        path = directory / f"{index}.test"
        command = [GO, "test", "-trimpath", "-vet=off", "-c", "-o", str(path)]
        if mode == "race":
            command.append("-race")
        subprocess.run([*command, package], check=True)
        manifest["packages"][info["ImportPath"]] = {"file": path.name, "sha256": digest(path)}
    temporary = directory / "manifest.tmp"
    temporary.write_text(json.dumps(manifest, sort_keys=True) + "\n")
    temporary.replace(manifest_path)


def resolve(directory, package, race):
    directory = Path(directory).resolve()
    manifest = json.loads((directory / "manifest.json").read_text())
    current = identity()
    if manifest["version"] != 1 or any(manifest[k] != v for k, v in current.items()):
        raise ValueError("shared test binary checkout/toolchain mismatch")
    if manifest["mode"] != ("race" if race else "test"):
        raise ValueError("shared test binary race mode mismatch")
    # go list resolves the package working directory without compiling any code.
    info = json.loads(output("go", "list", "-json", package))
    entry = manifest["packages"][info["ImportPath"]]
    path = directory / entry["file"]
    if path.parent != directory or not path.is_file() or digest(path) != entry["sha256"]:
        raise ValueError("shared test binary checksum mismatch")
    path.chmod(path.stat().st_mode | 0o100)
    return path, info


def converter(package, path, flags):
    return [GO, "tool", "test2json", "-t", "-p", package, str(path), "-test.v=test2json", "-test.paniconexit0", *flags]


def weights(directory):
    """Known durations by test: the committed table, then the history of the last run."""
    known = {}
    histories = [value for name, value in sorted(os.environ.items()) if re.fullmatch(r"CI_\w+_HISTORY_PATH", name)]
    for path in (Path(directory) / "testdata" / "shard_durations.json", *histories):
        try:
            for entry in json.loads(Path(path).read_text())["tests"]:
                known[entry["name"]] = entry["durationMillis"]
        except (OSError, TypeError, ValueError, KeyError):
            continue
    return known


def share_out(flags, directory, processes, limit=0):
    """Split an exact-name selection into one flag list per process, longest tests first.

    With a limit no process gets more than that many tests, so there are more
    lists than processes that run at a time.
    """
    selection = next((flag for flag in flags if flag.startswith("-test.run=")), "")
    names = re.fullmatch(r"-test\.run=\^\(\?:([A-Za-z0-9_|]+)\)\$", selection)
    if processes < 2 or not names:
        return [flags]
    names = names[1].split("|")
    known = weights(directory)
    usual = sorted(known.values())[len(known) // 2] if known else 1
    wanted = max(processes, -(-len(names) // limit)) if limit else processes
    groups = [[0, []] for _ in range(min(wanted, len(names)))]
    for name in sorted(names, key=lambda name: (-known.get(name, usual), name)):
        group = min((group for group in groups if not limit or len(group[1]) < limit), key=lambda group: group[0])
        group[0] += known.get(name, usual) or 1
        group[1].append(name)
    groups.sort(key=lambda group: -group[0])
    order = {name: index for index, name in enumerate(names)}
    rest = [flag for flag in flags if flag is not selection]
    return [[*rest, "-test.run=^(?:" + "|".join(sorted(group, key=order.get)) + ")$"] for _, group in groups]


def run_together(jobs, processes):
    """Run the jobs, so many processes at a time, and write one event stream with one result per package.

    A job is (binary, import path, package directory, test flags).
    """
    began = {}
    lock = threading.Lock()
    started = set()
    broken = []
    waiting = list(reversed(jobs))
    left = {package: sum(job[1] == package for job in jobs) for _, package, _, _ in jobs}
    running = []
    failed = {}

    def work():
        try:
            while True:
                with lock:
                    if broken or not waiting:
                        return
                    path, package, directory, flags = waiting.pop()
                    began.setdefault(package, time.monotonic())
                    process = subprocess.Popen(
                        converter(package, path, flags), stdout=subprocess.PIPE, start_new_session=True,
                        cwd=directory, env={**os.environ, "PWD": directory})
                    running.append(process)
                pass_on(process, package)
                code = process.wait()
                with lock:
                    running.remove(process)
                    failed[package] = failed.get(package) or code
                    left[package] -= 1
                    if not left[package]:
                        finish(package)
        except Exception as error:
            # Without its reader a process would wait forever to write on.
            broken.append(error)
            with lock:
                for each in running:
                    # go tool starts test2json, and that the tests.
                    os.killpg(each.pid, signal.SIGKILL)

    def pass_on(process, package):
        for line in process.stdout:
            try:
                event = json.loads(line)
            except ValueError:
                event = {"Test": ""}
            action = event.get("Action")
            with lock:
                if "Test" not in event:
                    # A package starts and ends once, whatever the number of processes.
                    if action in ("pass", "fail", "skip") or action == "output" and event.get("Output") in ("PASS\n", "FAIL\n"):
                        continue
                    if action == "start":
                        if package in started:
                            continue
                        started.add(package)
                write(line)

    def finish(package):
        stamp = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        result = "fail" if failed[package] else "pass"
        for event in (
            {"Time": stamp, "Action": "output", "Package": package, "Output": result.upper() + "\n"},
            {"Time": stamp, "Action": result, "Package": package, "Elapsed": round(time.monotonic() - began[package], 3)},
        ):
            write((json.dumps(event, separators=(",", ":")) + "\n").encode())

    def write(line):
        sys.stdout.buffer.write(line)
        sys.stdout.buffer.flush()

    workers = [threading.Thread(target=work) for _ in range(min(processes, len(jobs)))]
    for worker in workers:
        worker.start()
    for worker in workers:
        worker.join()
    if broken:
        raise OSError(f"the event stream broke off: {broken[0]!r}")
    code = next((code for code in failed.values() if code), 0)
    return code if code >= 0 else 1


def exact_selection(path, directory, skip):
    """Select by name what a plain run of the package would run: all but benchmarks and the skipped tests."""
    listed = subprocess.run([str(path), "-test.list=."], cwd=directory, stdout=subprocess.PIPE, text=True, check=True).stdout.split()
    names = [name for name in listed if not name.startswith("Benchmark")]
    if not names or any(not re.fullmatch(r"(?:Test|Fuzz|Example)[A-Za-z0-9_]*", name) for name in names):
        raise ValueError("cannot select the tests of the package by name")
    if skip:
        # Python and Go read these patterns alike. A slash would select subtests.
        if not re.fullmatch(r"\^\(\?:[A-Za-z0-9_|.*]+\)\$", skip):
            raise ValueError(f"unsupported skip pattern: {skip}")
        names = [name for name in names if not re.search(skip, name)]
    return "-test.run=^(?:" + "|".join(names) + ")$"


def test(args):
    directory = os.environ.get("CI_TEST_BIN_DIR")
    if not directory:
        os.execvp(GO, [GO, "test", *args])
    # Only the existing shard and package lane command contracts are admitted.
    packages = [args[-1]]
    args = args[:-1]
    while args and args[-1].startswith("./"):
        packages.insert(0, args.pop())
    json_output = False
    race = False
    skip = ""
    flags = []
    index = 0
    while index < len(args):
        flag = args[index]
        key, sep, value = flag.partition("=")
        if key == "-json":
            json_output = True
        elif key == "-race":
            race = True
        elif key in ("-count", "-timeout", "-run", "-list", "-skip"):
            if not sep:
                index += 1
                value = args[index]
            if key == "-skip":
                skip = value
            flags.append(f"-test.{key[1:]}={value}")
        elif flag in ("-trimpath", "-vet=off", "-p=1"):
            pass
        else:
            raise ValueError(f"unsupported shared binary argument: {flag}")
        index += 1
    processes = int(os.environ.get("CI_TEST_PROCESSES") or 1)
    if len(packages) > 1 and (not json_output or processes < 2):
        raise ValueError("several packages need several processes and an event stream")
    jobs = []
    isolated = []
    for package in packages:
        path, info = resolve(directory, package, race)
        selected = flags
        # Public playground requests enforce a five-second deadline including
        # compilation. Keep the package in one process with the runner to itself.
        if json_output and processes > 1 and info["ImportPath"] == "github.com/glade-sh/glade/internal/playground":
            isolated.append((path, info["ImportPath"], info["Dir"], flags))
            continue
        if json_output and processes > 1 and not any(flag.startswith("-test.run=") for flag in flags):
            selected = [flag for flag in flags if not flag.startswith("-test.skip=")]
            selected.append(exact_selection(path, info["Dir"], skip))
        groups = [selected]
        if json_output:
            groups = share_out(selected, info["Dir"], processes, int(os.environ.get("CI_TESTS_PER_PROCESS") or 0))
        jobs.extend((path, info["ImportPath"], info["Dir"], group) for group in groups)
    if isolated or len(jobs) > 1:
        status = run_together(isolated, 1) if isolated else 0
        if jobs:
            status = run_together(jobs, processes) or status
        raise SystemExit(status)
    path, package, directory, flags = jobs[0]
    os.chdir(directory)
    os.environ["PWD"] = directory
    if json_output:
        os.execvp(GO, converter(package, path, flags))
    result = subprocess.run([str(path), *flags])
    if result.returncode == 0:
        print(f"ok\t{package}")
    raise SystemExit(result.returncode)


def main():
    command, *args = sys.argv[1:]
    if command == "build":
        build(args[0], args[1], args[2:])
    elif command == "copy-race":
        path, _ = resolve(os.environ["CI_TEST_BIN_DIR"], args[0], True)
        shutil.copyfile(path, args[1])
        Path(args[1]).chmod(0o700)
    elif command == "test":
        test(args)
    else:
        raise ValueError("expected build or test")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, subprocess.CalledProcessError) as error:
        print(f"[ci] shared test binary: {error}", file=sys.stderr)
        sys.exit(2)
