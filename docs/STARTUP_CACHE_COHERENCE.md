# Startup cache coherence

The pinned int6 tree already contains the generation seal from the racy-v2
design. The source and companion digests identify the captured bytes used by
compilation, semantic analysis and test planning. A quiet file's exact stamp
can confirm matching bytes. A file still within its filesystem clock tick
requires a content check. The request seal confirms those digests before
diagnostics or shared results become visible. Daemon requests retry a rejected
generation from a fresh capture.

Startup-cache reads outside a sealed source lookup need the same binding.
Read and hash through one descriptor, then compare the path's current file
identity, size and modification time with the open file's pre-read
observation. Compare the full stamp where the filesystem provides one. If the
path or stamp moved during hashing, retry once from a new observation. A
second mismatch makes the fingerprint unusable. The stable path needs one
content read. A caller-provided reader likewise needs matching observations
around its read.

Keep the existing request seal and disk writer publication behavior. The
manifest continues to encode size, modification time and SHA-256. File
identity and change time are validation evidence local to the read. Existing
cache versions and stale-entry checks continue to govern cache misses.
