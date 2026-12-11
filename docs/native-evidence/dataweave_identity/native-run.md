# Apex collection identity

A Developer scratch org ran the assertions in `collectionTypes.apex` on
December 2, 2026. Each row in `org.tsv` uses the same API version for the
resource, the anonymous request or test class, and the declared project
version when replayed locally. The scratch org was deleted after capture.

To reproduce, deploy `identity.dwl` as a non-global DataWeave resource at
the selected version. Run `collectionTypes.apex` with `sf apex run` using
that API version. For the saved route, place the same body in a static
`@IsTest` method on an `@IsTest` class, deploy the class at that version,
and run the method. The capture deployed uniquely named resources and classes
for the three versions and used the corresponding name in each factory call.

A Developer scratch org ran the same assertions on December 8, 2026,
for APIs 50.0 through 61.0 and 63.0 through 66.0. Both routes passed at
each version.

[Replay fixtures and captured results](../../../internal/apextest/testdata/conformance/dataweave_identity)
