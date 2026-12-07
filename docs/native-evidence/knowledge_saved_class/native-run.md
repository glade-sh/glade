# Knowledge fields in saved Apex classes

A fresh Knowledge-enabled Developer scratch org was created for 30 days on a
campaign Dev Hub and deleted and verified gone. Capture ran on 2026-11-24
01:12–01:13 UTC with Salesforce CLI 2.159.7. The standard campaign harness
used a Salesforce CLI invocation adjusted to request 30 days.

The fixture `internal/apextest/testdata/conformance/knowledge_saved_class/`
contains saved-class source, org.tsv, org definition and run facts. At API 57
inline SOQL rejects NextReviewDate and at 58 it compiles and runs with describe
reporting the field present. At 58 inline SOQL rejects LargeLanguageModel and
at 59 it compiles and runs with describe reporting the field present. A
compile rejection prevents the preceding describe expression from executing.
The OBS assertion failures intentionally record observed results.
