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


def run_together(path, package, groups, processes):
    """Run the groups, so many processes at a time, and write one event stream with one package result."""
    began = time.monotonic()
    lock = threading.Lock()
    started = []
    broken = []
    waiting = list(reversed(groups))
    running = []
    codes = []

    def work():
        try:
            while True:
                with lock:
                    if broken or not waiting:
                        return
                    process = subprocess.Popen(converter(package, path, waiting.pop()), stdout=subprocess.PIPE, start_new_session=True)
                    running.append(process)
                pass_on(process)
                codes.append(process.wait())
                with lock:
                    running.remove(process)
        except Exception as error:
            # Without its reader a process would wait forever to write on.
            broken.append(error)
            with lock:
                for each in running:
                    # go tool starts test2json, and that the tests.
                    os.killpg(each.pid, signal.SIGKILL)

    def pass_on(process):
        for line in process.stdout:
            try:
                event = json.loads(line)
            except ValueError:
                event = {"Test": ""}
            action = event.get("Action")
            with lock:
                if "Test" not in event:
                    # The package starts and ends once, whatever the number of processes.
                    if action in ("pass", "fail", "skip") or action == "output" and event.get("Output") in ("PASS\n", "FAIL\n"):
                        continue
                    if action == "start":
                        if started:
                            continue
                        started.append(True)
                sys.stdout.buffer.write(line)
                sys.stdout.buffer.flush()

    workers = [threading.Thread(target=work) for _ in range(min(processes, len(groups)))]
    for worker in workers:
        worker.start()
    for worker in workers:
        worker.join()
    failed = next((code for code in codes if code), 0)
    if broken:
        raise OSError(f"the event stream broke off: {broken[0]!r}")
    stamp = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    result = "fail" if failed else "pass"
    for event in (
        {"Time": stamp, "Action": "output", "Package": package, "Output": result.upper() + "\n"},
        {"Time": stamp, "Action": result, "Package": package, "Elapsed": round(time.monotonic() - began, 3)},
    ):
        print(json.dumps(event, separators=(",", ":")), flush=True)
    return failed if failed >= 0 else 1


def test(args):
    directory = os.environ.get("CI_TEST_BIN_DIR")
    if not directory:
        os.execvp(GO, [GO, "test", *args])
    # Only the existing single-package shard command contract is admitted.
    package = args[-1]
    json_output = False
    race = False
    flags = []
    index = 0
    while index < len(args) - 1:
        flag = args[index]
        key, sep, value = flag.partition("=")
        if key == "-json":
            json_output = True
        elif key == "-race":
            race = True
        elif key in ("-count", "-timeout", "-run", "-list"):
            if not sep:
                index += 1
                value = args[index]
            flags.append(f"-test.{key[1:]}={value}")
        elif flag in ("-trimpath", "-vet=off", "-p=1"):
            pass
        else:
            raise ValueError(f"unsupported shared binary argument: {flag}")
        index += 1
    path, info = resolve(directory, package, race)
    os.chdir(info["Dir"])
    os.environ["PWD"] = info["Dir"]
    if json_output:
        processes = int(os.environ.get("CI_TEST_PROCESSES") or 1)
        groups = share_out(flags, info["Dir"], processes, int(os.environ.get("CI_TESTS_PER_PROCESS") or 0))
        if len(groups) > 1:
            raise SystemExit(run_together(path, info["ImportPath"], groups, processes))
        os.execvp(GO, converter(info["ImportPath"], path, flags))
    result = subprocess.run([str(path), *flags])
    if result.returncode == 0:
        print(f"ok\t{info['ImportPath']}")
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
