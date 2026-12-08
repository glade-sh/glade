# Permission set assignment deployment

The Salesforce ledger at commit `ea672133b9e83c7ff08af582d1b806ba1c3bec69` records both methods in `ledger/native-s12-13-14-15of20-c0-offset-001603146931.jsonl`, lines 268–492. Select probes `remaining-9e42f672f24d7b87aa780ec9` and `remaining-5e5f858ef770f951dcd7785c`. Salesforce captured the two methods at every source API from 50.0 through 68.0.

The fixture classes are R6ExpiryTest and R6Probe in `internal/apextest/testdata/conformance/r6flow_expiry/api62`. The API 67 fixture has identical class bodies. Both methods produced the same component diagnostics. Each line in org.tsv preserves one error, including repeated messages at different positions. Empty component and problem fields mean both methods reached execution.

The baseline check returned zero errors at APIs 50.0–56.0 and executed both methods. After the fix, the check matched every component, message, line and column, and both methods stopped at compilation. At APIs 57.0–68.0 the check accepted the classes and both methods returned the recorded assertion type and message. This includes the different revoked-assignment result at 67.0 and 68.0.
