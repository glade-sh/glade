# Site URL method at historical source versions

The synthetic public class in `source/` calls `Site.getCurrentSiteUrl()`. It was
submitted at API 29.0 and 30.0 on a fresh 30-day Developer scratch org on
2026-11-24 using Salesforce CLI 2.159.7. The capture harness was invoked through
a wrapper requesting 30 days; the create response confirmed the duration. The
org was deleted and verified gone. Identifiers are omitted.

At API 29.0 the class and its test compiled, the org-reported class versions
were checked, and the test's intentional assertion failure marked execution.
At API 30.0 the submitted class failed deployment with the removed-method
message; that class could not be queried after failed deployment. A separate
API 30.0 control compiled and ran. See `org.tsv` rows `site` and `control`.
