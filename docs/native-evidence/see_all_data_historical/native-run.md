# Method-level SeeAllData at historical source versions

The saved synthetic test class in `source/` was deployed and run at API 23.0
and 24.0 on a fresh 30-day Developer scratch org, on 2026-11-24 with Salesforce
CLI 2.159.7. The org was deleted and verified gone. The capture harness was
invoked through a wrapper requesting 30 days; the create response confirmed the
duration. The org, hub and user identifiers are omitted.

Both test classes compiled and their test method passed. The org-reported
class API version was checked before each run. These rows cover a private test
class with a static no-argument test method and `SeeAllData=true`; other
historical versions and annotation shapes remain unprobed by this capture.
