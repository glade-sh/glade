# Clock read loop timing

Chunk 00 holds the back-to-back clock probe at API 50.0 through 68.0. Exact
replay compared 19 keys, fixed zero, and left 19 open. No code changed.

Each row differs in one field. `rawElapsedMs20000` is the raw milliseconds a
loop of 20000 `System.now()` reads took. The native value changes from run to
run: 38 to 47 at 18 versions and 121 at API 52.0. Glade's deterministic clock
(256 reads per millisecond) always reports 78.

The probe's own bucket, `readsPerMsBucket`, is `ge100` in every native row
and in Glade. The same-millisecond pair counts and the other fields also
match. A different reads-per-millisecond constant could match at most four of
the 19 noisy values. It would not make the model more faithful, so the clock
model is unchanged. These keys stay open as nondeterministic native timing.

The `&#124;` entity in the native debug lines is the debug-log pipe transport.
The comparator decodes it on a later campaign commit. It is not a Glade
difference.
