# Saved helper version and mocked HTTP after rollback

On 2026-12-02 a Developer Edition scratch org ran the two Apex assertions from
`TestGridInt6CalloutReleaseNativeConformance` and the active-savepoint case of
`TestAssertionPayloadNativeSavedMethodRoutes`. Versioned copies changed only
the class names and their references. Each test installed an HTTP mock through
its helper, inserted an Account and rolled back. The Release helper released
the savepoint and the caller asserted HTTP 204. The Active helper kept the
savepoint and the caller asserted all three exception-message predicates were
false.

The Tooling API reported the saved class versions. Named tests ran over API
68.0. For each test-class API from 50.0 through 68.0, one run used a helper
saved at the same API. A second used the helper API declared by the owned
platform_transaction_paths project, 62.0. Those coincide at 62.0. The table
contains Salesforce's test outcome or its full exception and message for
each distinct pair.

Both original assertions passed at every test-class API with the API 62.0
helper. When both classes used the same API, Salesforce reported pending
work through 59.0 and both assertions passed from 60.0. This distinguishes
the API of the saved helper from the API of its caller. The earlier W05 and
W06 observations remain the controls for the accepted outcomes.

The scratch org was deleted and its absence from ActiveScratchOrg verified.

[Versioned native observations](../../../internal/apextest/testdata/conformance/callout_uncommitted_work/helper_versions/org.tsv)
