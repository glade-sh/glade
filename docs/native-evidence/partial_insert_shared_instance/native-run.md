# Partial insert shared instance

On 2026-11-26 at 16:39 UTC, a disposable Developer scratch org ran the probe at Apex API 67.0. The same Account instance occupied the first and third list positions, with a Contact between them. An Account trigger recorded each before-insert and after-insert invocation. The saved test specified SYSTEM_MODE. Execute Anonymous used its default access mode. Both routes returned the observation in the final assertion and rolled back. The scratch org was deleted after both captures.
