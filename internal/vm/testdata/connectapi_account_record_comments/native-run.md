# Account feed comments

A Salesforce Developer scratch org ran the owned probe on November 29, 2026.
The capture body ran from an Apex class at each API version 50.0 through 68.0. The runner emitted
the observations from anonymous Apex at the corresponding version. The probe
rolled back its records and the temporary Apex classes were removed.

The probe covers the internal plain-text comment overload, lookup by comment
ID, the uncollapsed comment page and two-comment ordering, isolation
between feed items, rollback, and rejected null, malformed and missing feed
and comment IDs. The capture includes only
attributes read by the probe.
