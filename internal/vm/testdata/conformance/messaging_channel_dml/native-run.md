Developer scratch org observations from the captured R4G2-12 and R4G2-13 rows at API 62.0–68.0. The anonymous source uses scalar `Database.insert(row, false)`. A plain org and an org provisioned with `LiveMessage` but with the setting disabled reject a valid channel. Deploying `LiveMessageSettings.enableLiveMessage` in the provisioned org allows the insert. The setting deployment was rejected in the unprovisioned org.

An omitted or null message type returns an opaque `UNKNOWN_EXCEPTION` without a save result. The oracle records these outcomes as `platform-fault`. For the invalid-message and queue-type rows the oracle records the status code and fields.

The saved `@IsTest` recapture used API 62.0, 67.0, and 68.0 in both Developer scratch configurations. The complete row reached a save result. Omitted and null message types ended the test with an opaque internal error. Each test method wrapped the same source body from `anonymous.apex` with its input variant.

The earlier uses of the settings loader at APIs 62.0 and 67.0 remain in `scratch-org.tsv`. The enabled control uses the captured scratch configuration in the saved Messaging boundary replay.
