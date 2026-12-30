#!/usr/bin/env python3
"""The part of "shasum -a 256" that release-build.sh uses, always in binary mode.

Git Bash on Windows ships a shasum whose default text mode drops carriage
returns before hashing, and which marks binary digests with "*".
"""

import hashlib
import sys


def digest(stream):
    result = hashlib.sha256()
    for chunk in iter(lambda: stream.read(1024 * 1024), b""):
        result.update(chunk)
    return result.hexdigest()


def digest_file(name):
    with open(name, "rb") as source:
        return digest(source)


def main(args):
    if args[:2] != ["-a", "256"]:
        raise SystemExit("usage: windows-shasum.py -a 256 [-c manifest | file...]")
    args = args[2:]
    lines = []
    failed = False
    if args[:1] == ["-c"]:
        with open(args[1], encoding="utf-8") as manifest:
            for row in manifest.read().splitlines():
                expected, separator, name = row.partition("  ")
                good = bool(separator) and digest_file(name) == expected
                failed = failed or not good
                lines.append(f"{name}: {'OK' if good else 'FAILED'}")
    elif args:
        lines = [f"{digest_file(name)}  {name}" for name in args]
    else:
        lines = [f"{digest(sys.stdin.buffer)}  -"]
    sys.stdout.buffer.write("".join(line + "\n" for line in lines).encode("utf-8"))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
