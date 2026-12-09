# Partner Lead manual Read share with transfer

On 2026-12-02, the fixture ran in a Developer scratch org created from `project-scratch-def.json`. Each deployment used the Apex sources and Lead metadata under `project/`. All four Apex classes were compiled at the API version of the row. The synchronous test invocation ran `PartnerLeadSharingTest.observe` at that same API version. [Fixture and native rows](../../../internal/apextest/testdata/conformance/partner_lead_transfer_manual_read)

The existing observations at 62.0 and 67.0 are in `org.tsv` lines 2–3. Lines 4–20 contain the additional captures at 50.0–61.0, 63.0–66.0, and 68.0. With the internal Lead sharing model set to ReadWriteTransfer, the intentional assertion records the access flags and the results of all four queries before and after the share.

On the base commit `481bd978734143cf23a5b74ae4d25d65e2d151eb`, the unmodified fixture reported `Read` access before the share and returned both Leads at 50.0–61.0 and 63.0–66.0. It matched the native assertion at 62.0, 67.0, and 68.0. The corrected VM matched the full native assertion at all 19 API versions. The Dev Hub confirmed deletion of the scratch org used for these captures.
