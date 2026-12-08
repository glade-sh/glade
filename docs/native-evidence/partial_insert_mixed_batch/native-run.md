# Partial insert mixed batch

On 2026-11-26 at 16:39 UTC, a disposable Developer scratch org ran the probe at Apex API 67.0. A ChatterExtension preceded 201 Accounts and one Contact. An Account trigger recorded each before-insert and after-insert invocation. The saved test specified SYSTEM_MODE. Execute Anonymous used its default access mode. Both routes returned the observation in the final assertion and rolled back. The scratch org was deleted after both captures.

On 2026-11-26 at 16:43 UTC, a second Developer scratch org ran the same inputs with two additional triggers writing the Account and Contact phases to a single static list. The Account completed both phases for its first 200 rows, then both phases for its remaining row. The Contact completed both phases last. The org was deleted after both routes returned the observation.
