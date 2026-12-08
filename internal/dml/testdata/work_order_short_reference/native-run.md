# WorkPlan short WorkOrder references

A fresh Field Service scratch org ran `WorkOrderShortIdProbe.observe()` on 2026-11-26 UTC. The class was deployed at each API in `org.tsv`. Execute Anonymous and a saved test method each reported the result through `System.assert(false, 'OBS|' + WorkOrderShortIdProbe.observe())`. The scratch org was deleted after capture.

A short WorkOrder ID expanded to the original full ID and selected that order. A different parent and an absent order or parent failed with `FIELD_INTEGRITY_EXCEPTION`. Inserting a second WorkOrder with the same first 15 characters and the alternate suffix in the probe failed with `MALFORMED_ID`.

The colliding stored keys in the Go regression represent an imported local fixture. The test checks the native target identity when that target exists and the missing-reference result when both fixture keys have other suffixes.
