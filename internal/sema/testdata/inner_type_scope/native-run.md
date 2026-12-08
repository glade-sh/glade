# Bare publish beside a nested superclass

On 2026-11-30, the classes in `cases.json` for rows 62–81 of `org.tsv` were deployed to a fresh scratch org at API 62.0 and then at 67.0 for each case. The class metadata and request API matched. Successful cases ran the same assertion through anonymous Apex and a synchronous saved test. The scratch org was deleted after capture.

When both the caller and its enclosing class extend nested superclasses, the publisher beside the caller’s superclass returns the string `inner`. Assigning that call to `Database.SaveResult` prevents the owner and its saved test from deploying at either API.

The same string returned when the enclosing class inherited its publisher directly. Removing the publisher beside the caller’s superclass made the call return the enclosing publisher’s null save result.
