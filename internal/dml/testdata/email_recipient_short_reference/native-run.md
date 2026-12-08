# Recipient upsert with a short Contact reference

A fresh Field Service scratch org ran `RecipientShortIdProbe.observe()` on 2026-11-26 UTC. The class was deployed at each API in `org.tsv`. Execute Anonymous and a saved test method each reported the result through `System.assert(false, 'OBS|' + RecipientShortIdProbe.observe())`. The scratch org was deleted after capture.

With two address-only rows, the short Contact ID expanded to the original full ID. Upsert linked the recipient, replaced its address row, and preserved the other address row. An absent Contact failed with `INVALID_CROSS_REFERENCE_KEY`. Inserting a second Contact with the same first 15 characters and the alternate suffix in the probe failed with `MALFORMED_ID`.

The colliding stored keys in the Go regression represent an imported local fixture. The test checks the native target identity when that target exists and the missing-reference result when both fixture keys have other suffixes.
