#!/usr/bin/env python3
"""Feed Git diff sections and bounded decoded-text records to the leak scanner.

Only the trusted range scan uses this protocol. Decoded records always have a
prefix, so their contents cannot become diff headers or scanner instructions.
"""

import codecs
import gzip
import io
from itertools import chain
import re
import struct
import subprocess
import sys
import zlib

MAX_COMPRESSED = 16 * 1024 * 1024
MAX_EXPANDED = 1 << 30
CHUNK = 64 << 10
CONTROL = re.compile(rb"[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]")
PACK_MAGIC = (b"GLADEC2\0", b"GLADER2\0", b"GLADES2\0")
SIMPLE_PATH = re.compile(rb"[A-Za-z0-9_./-]+\Z")
HEADER = re.compile(rb"diff --git a/[A-Za-z0-9_./-]+ b/([A-Za-z0-9_./-]+)\n\Z")


def git(root, *args):
    return subprocess.check_output(["git", "-C", root, *args], stderr=subprocess.DEVNULL)


def candidates(root, revision):
    if revision.startswith("-"):
        raise ValueError("invalid revision")
    # Without rename detection, the destination is an addition with its own blob ID.
    raw = git(root, "diff", "--raw", "--no-abbrev", "--no-renames", "-z", revision, "--", ".")
    fields = raw.split(b"\0")
    result = {}
    for i in range(0, len(fields) - 1, 2):
        metadata, path = fields[i], fields[i + 1]
        parts = metadata.split()
        if len(parts) != 5 or not SIMPLE_PATH.fullmatch(path):
            continue
        _, new_mode, _, new_oid, status = parts
        if new_mode != b"100644" and new_mode != b"100755":
            continue
        if status[:1] not in (b"A", b"M", b"T"):
            continue
        result[path] = new_oid.decode("ascii")
    return result


def pack_chunks(source):
    # internal/storage's v2 packs are a header and exactly count individual
    # gzip streams. Walk the framing without trusting candidate index offsets.
    magic, version, count = struct.unpack(">8sII", source.read(16))
    if magic not in PACK_MAGIC or version != 2 or count == 0:
        raise ValueError("invalid pack header")
    pending = b""
    for index in range(count):
        if index:
            # Each member is a separate catalog document.
            yield None
        member = zlib.decompressobj(16 + zlib.MAX_WBITS)
        while not member.eof:
            if not pending:
                pending = source.read(CHUNK)
                if not pending:
                    raise ValueError("truncated pack")
            yield member.decompress(pending, CHUNK)
            pending = member.unconsumed_tail
        pending = member.unused_data
    if pending or source.read(1):
        raise ValueError("trailing pack data")


# Go encoding/gob streams describe their own types, so every string and byte
# slice can be walked without the original Go types. Anything the walker cannot
# parse exactly fails, and the scanner then treats the file as unscannable.
GOB_COMMON = [("Name", 6), ("Id", 2)]
GOB_BUILTIN = {
    16: ("struct", [("ArrayT", 17), ("SliceT", 19), ("StructT", 20), ("MapT", 23),
                    ("GobEncoderT", 24), ("BinaryMarshalerT", 24), ("TextMarshalerT", 24)]),
    17: ("struct", [("CommonType", 18), ("Elem", 2), ("Len", 2)]),
    18: ("struct", GOB_COMMON),
    19: ("struct", [("CommonType", 18), ("Elem", 2)]),
    20: ("struct", [("CommonType", 18), ("Field", 22)]),
    21: ("struct", GOB_COMMON),
    22: ("slice", 21),
    23: ("struct", [("CommonType", 18), ("Key", 2), ("Elem", 2)]),
    24: ("struct", [("CommonType", 18)]),
}
GOB_DEPTH = 64


class GobReader:
    def __init__(self, data, pos, end, parent=None):
        self.data, self.pos, self.end = data, pos, end
        self.parent = parent

    def frame(self):
        reader = GobReader(self.data, self.pos, self.pos, self)
        reader.next_frame()
        return reader

    def next_frame(self):
        if self.pos != self.end:
            raise ValueError("gob trailing bytes")
        length = self.parent.uint()
        start = self.parent.pos
        end = start + length
        if length == 0 or end > self.parent.end:
            raise ValueError("gob message")
        self.pos, self.end = start, end
        self.parent.pos = end

    def take(self, n):
        if n < 0 or self.pos + n > self.end:
            raise ValueError("truncated gob")
        chunk = self.data[self.pos:self.pos + n]
        self.pos += n
        return chunk

    def uint(self):
        first = self.take(1)[0]
        if first < 128:
            return first
        count = 256 - first
        if count < 1 or count > 8:
            raise ValueError("bad gob integer")
        return int.from_bytes(self.take(count), "big")

    def int(self):
        value = self.uint()
        return ~(value >> 1) if value & 1 else value >> 1


def gob_decode(reader, types, tid, emit, depth=0):
    if depth > GOB_DEPTH:
        raise ValueError("gob nesting")
    if tid == 1:
        return reader.uint() != 0
    if tid == 2:
        return reader.int()
    if tid == 3 or tid == 4:
        return reader.uint()
    if tid == 5 or tid == 6:
        data = reader.take(reader.uint())
        emit(data)
        return data
    if tid == 7:
        reader.uint()
        reader.uint()
        return None
    if tid == 8:
        size = reader.uint()
        if size == 0:
            return None
        emit(reader.take(size))
        inner = reader.int()
        # A first-use type definition flushes the value being decoded.
        # Its next frame comes from the enclosing value (or the root stream).
        while inner < 0:
            wire = gob_decode(reader, types, 16, emit, depth + 1)
            gob_register(types, -inner, wire)
            reader.next_frame()
            inner = reader.int()
        sub = reader.frame()
        gob_value(sub, types, inner, emit, depth + 1)
        if sub.pos != sub.end:
            raise ValueError("gob interface length")
        return None
    kind = GOB_BUILTIN.get(tid) or types.get(tid)
    if kind is None:
        raise ValueError("unknown gob type")
    if kind[0] == "struct":
        fields = kind[1]
        result = {}
        number = -1
        while True:
            delta = reader.uint()
            if delta == 0:
                return result
            number += delta
            if number >= len(fields):
                raise ValueError("gob field")
            fid = fields[number][1]
            result[number] = gob_decode(reader, types, fid, emit, depth + 1)
    if kind[0] == "slice" or kind[0] == "array":
        count = reader.uint()
        if kind[0] == "array" and count != kind[2]:
            raise ValueError("gob array length")
        # Interface elements can extend the value across frames.
        if count > len(reader.data) - reader.pos:
            raise ValueError("gob count")
        return [gob_decode(reader, types, kind[1], emit, depth + 1) for _ in range(count)]
    if kind[0] == "map":
        count = reader.uint()
        if count > len(reader.data) - reader.pos:
            raise ValueError("gob count")
        for _ in range(count):
            gob_decode(reader, types, kind[1], emit, depth + 1)
            gob_decode(reader, types, kind[2], emit, depth + 1)
        return None
    # GobEncoder, BinaryMarshaler and TextMarshaler values are opaque bytes.
    data = reader.take(reader.uint())
    emit(data)
    return data


def gob_value(reader, types, tid, emit, depth=0):
    kind = GOB_BUILTIN.get(tid) or types.get(tid)
    if tid < 16 or kind is None or kind[0] != "struct":
        # A non-struct top-level value is preceded by a zero field delta.
        if reader.uint() != 0:
            raise ValueError("gob singleton")
    return gob_decode(reader, types, tid, emit, depth)


def gob_register(types, tid, wire):
    # wire holds one of the seven wireType alternatives, keyed by field number.
    if tid < 64 or tid in types or len(wire) != 1:
        raise ValueError("invalid gob type definition")
    number, entry = next(iter(wire.items()))
    if number == 0:
        types[tid] = ("array", entry[1], entry.get(2, 0))
    elif number == 1:
        types[tid] = ("slice", entry[1])
    elif number == 2:
        types[tid] = ("struct", [("", f[1]) for f in entry.get(1, [])])
    elif number == 3:
        types[tid] = ("map", entry[1], entry[2])
    else:
        types[tid] = ("opaque",)


def gob_chunks(blob):
    if not blob:
        raise ValueError("empty gob")
    found = []
    types = {}
    emit = found.append
    reader = GobReader(blob, 0, len(blob))
    while reader.pos < len(blob):
        sub = reader.frame()
        tid = sub.int()
        if tid < 0:
            wire = gob_decode(sub, types, 16, emit)
            gob_register(types, -tid, wire)
        elif tid == 0:
            raise ValueError("gob type id")
        else:
            gob_value(sub, types, tid, emit)
        if sub.pos != sub.end:
            raise ValueError("gob trailing bytes")
    if tid < 0:
        raise ValueError("gob type definition without a value")
    for index, data in enumerate(found):
        if index:
            yield None
        # Control bytes in opaque data cannot form a path or token; keep the
        # rest scannable. Invalid UTF-8 is replaced the same way.
        text = CONTROL.sub(b" ", data).decode("utf-8", "replace").encode("utf-8")
        start = 0
        while start < len(text):
            end = min(start + CHUNK, len(text))
            # Leave a partial UTF-8 character for the next chunk.
            while end < len(text) and text[end] & 0xc0 == 0x80:
                end -= 1
            yield text[start:end]
            start = end


def decoded_records(chunks, output):
    decoder = codecs.getincrementaldecoder("utf-8")()
    size = 0
    partial = False
    for chunk in chain(chunks, (None,)):
        if chunk is None:
            decoder.decode(b"", final=True)
            if partial:
                output.write(b"=\n")
            decoder.reset()
            partial = False
            continue
        size += len(chunk)
        if size > MAX_EXPANDED or CONTROL.search(chunk):
            raise ValueError("unsafe expanded content")
        # End records on character boundaries even when awk uses a UTF-8 locale.
        data = decoder.decode(chunk).encode("utf-8")
        if not data:
            continue
        lines = data.split(b"\n")
        for line in lines[:-1]:
            output.write(b"=" + line + b"\n")
        partial = bool(lines[-1])
        if partial:
            output.write(b"~" + lines[-1] + b"\n")


def diff_sections(diff):
    section = bytearray()
    for line in diff:
        if line.startswith(b"diff --git ") and section:
            yield section
            section = bytearray()
        section.extend(line)
    if section:
        yield section


def scan_blob(root, oid, path, section, output):
    size = int(git(root, "cat-file", "-s", oid))
    # The compressed input also has a hard bound. Decode the exact Git blob.
    blob = git(root, "cat-file", "blob", oid) if size <= MAX_COMPRESSED else b""
    pack_magic = blob.startswith(PACK_MAGIC)
    gzip_magic = blob.startswith(b"\x1f\x8b")
    if not (pack_magic or gzip_magic or path.endswith((b".gz", b".pack", b".gob"))):
        return False
    header = section[:section.index(b"\n") + 1]
    output.write(header + b"+++ b/" + path + b"\n@@ decoded blob @@\n")
    try:
        source = io.BytesIO(blob)
        if pack_magic:
            decoded_records(pack_chunks(source), output)
        elif gzip_magic:
            with gzip.GzipFile(fileobj=source) as stream:
                decoded_records(iter(lambda: stream.read(CHUNK), b""), output)
        elif path.endswith(b".gob"):
            decoded_records(gob_chunks(blob), output)
        else:
            raise ValueError("unknown compressed format")
    except (EOFError, OSError, ValueError, KeyError, IndexError, TypeError, struct.error, zlib.error):
        output.write(b"!unscannable\n")
        # Keep Git's added lines in the scan even if binary policy accepts
        # the failed decode. The synthetic header already identifies the file.
        hunk = section.find(b"\n@@ ")
        if hunk != -1:
            output.write(section[hunk + 1:])
    else:
        output.write(b"!scanned\n")
    return True


def scan_section(root, changed, section, output):
    header = bytes(section[:section.find(b"\n") + 1])
    match = HEADER.fullmatch(header)
    path = match.group(1) if match else b""
    oid = changed.get(path)
    archive = path.endswith((b".gz", b".pack", b".gob"))
    binary = b"\nBinary files " in section
    try:
        section.decode("utf-8")
        invalid = False
    except UnicodeDecodeError:
        invalid = True
    if oid and (archive or binary or invalid) and scan_blob(root, oid, path, section, output):
        return
    if invalid and not binary:
        output.write(b"diff --git a/unscannable b/unscannable\n"
                     b"Binary files a/unscannable and b/unscannable differ\n")
    else:
        output.write(section)


def main():
    if len(sys.argv) != 4:
        return 2
    root, diff_path, revision = sys.argv[1:]
    try:
        changed = candidates(root, revision)
        with open(diff_path, "rb") as diff:
            for section in diff_sections(diff):
                scan_section(root, changed, section, sys.stdout.buffer)
        sys.stdout.buffer.write(b"!end-of-input\n")
    except (OSError, ValueError, subprocess.CalledProcessError):
        print("leak-scan: unable to inspect compressed changes", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
