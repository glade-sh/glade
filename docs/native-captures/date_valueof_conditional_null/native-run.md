# Date.valueOf with a conditional Date argument

Captured on 2026-11-30 at 14:28 UTC in a fresh Enterprise scratch org with an empty features list and default settings. The probes use local variables and synthetic dates. They require no records, custom fields, or permission sets.

The named Apex tests ran synchronously. Three copies of DateSelectionTest used distinct class names and class metadata source APIs 62.0, 67.0, and 68.0. Each observe method reported a JSON map in its assertion message. Execute Anonymous ran anonymous.apex separately with the request API set to each version and reported its map in the debug log.

Each JSON null in org.tsv is a returned null Date. The String control records the exception type and message. The two populated Dates identify which branch ran.

Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` threw `System.NullPointerException: Argument cannot be null.` for `inline-null`, `date-cast-fallback`, and `date-local` on both routes at all three APIs. The two populated branches, the String exception, and the Object null matched the capture.

The review replay added `static-object-from-string` at APIs 62.0, 67.0, and 68.0.
The named test assigned a null String local to its own static Object field.
Execute Anonymous assigned the same value to the saved probe class's static
Object field. Both routes returned null at every API. The String local passed
directly to `Date.valueOf` continued to throw in every cell.
