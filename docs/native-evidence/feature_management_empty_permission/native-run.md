# Empty custom permission names

A Salesforce Developer scratch org ran seven `FeatureManagement.checkPermission` cases through the Tooling API `executeAnonymous` endpoint and synchronous saved `@IsTest` methods at APIs 62.0, 67.0, and 68.0. No permission metadata was installed. Named classes were deployed at the matching API version with one test method per case in `cases.tsv`.

Empty string literals and computed empty strings ended with an uncaught `System.UnexpectedException` and the message `Salesforce System Error` on both routes at all three versions. Null, a missing permission name, tab, em space, and nonbreaking space returned `false`.

Separate boundary probes used the same routes. They faulted on a single ASCII space and NUL on both routes at APIs 62.0, 67.0, and 68.0. At API 67.0, both routes also faulted on multiple ASCII spaces, carriage return, line feed, a space combined with a tab, and NUL alongside ordinary characters. Vertical tab, form feed, U+0001, U+001F, DEL, and zero-width space returned `false` on both routes at API 67.0. The linked tables cover the seven primary cases.

The follow-up capture ran the same seven case bodies through both routes at the remaining API versions from 50.0 through 68.0. Named classes were compiled at each matching API version. The combined table contains 266 observations.

Each `receipt_sha256` value hashes the original, unedited Salesforce CLI JSON stdout. Named methods share the receipt for their class. The published rows omit org identity and generated diagnostic IDs.

[Probe cases](../../../internal/apextest/testdata/conformance/feature_management_empty_permission/cases.tsv) · [Captured observations](../../../internal/apextest/testdata/conformance/feature_management_empty_permission/org.tsv) · [Regression test](../../../internal/apextest/feature_management_empty_permission_native_conformance_test.go)
