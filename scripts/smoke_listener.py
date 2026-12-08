"""Read the owner credential announced by a smoke test's loopback server."""

import json
import os
import re
import select
import time


def read_listener_credentials(process, timeout):
    deadline = time.monotonic() + timeout
    pending = b""
    while True:
        remaining = deadline - time.monotonic()
        if remaining <= 0 or not select.select([process.stdout], [], [], remaining)[0]:
            raise ValueError("timed out waiting for listener credentials")
        chunk = os.read(process.stdout.fileno(), 4096)
        if not chunk:
            raise ValueError("server exited before announcing listener credentials")
        *lines, pending = (pending + chunk).split(b"\n")
        for line in lines:
            prefix = b"Owner credentials  "
            if line.startswith(prefix):
                with open(line[len(prefix):], encoding="utf-8") as stream:
                    record = json.load(stream)
                match = re.fullmatch(r"http://127\.0\.0\.1:([0-9]{1,5})", record["origin"])
                if not match or not 1 <= int(match[1]) <= 65535 or not record["capability"]:
                    raise ValueError("invalid loopback listener credentials")
                return int(match[1]), record["capability"]
