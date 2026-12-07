A Developer scratch org ran both source API versions on 2026-12-01 UTC.
The [run facts](RUN-FACTS.txt) describe its configuration and the pinned-build
comparison. The [native rows](org.tsv) record the three debug values and the
uncaught exception for each entry point.

The positive source is [probe.apex](probe.apex). The negative control is
[misspelled.apex](misspelled.apex). Each versioned test class wrapped the same
two bodies in separate test methods. The scratch user had the permission set
under [project/force-app](project/force-app).

For each API, the runner executed the anonymous files and the corresponding
class. The commands below use the fixture filenames. The named positive test
supplied the USER_DEBUG entries in its ApexTestResult log. The named negative
test failed as expected and supplied the exception in ApexTestResult.Message.

```sh
sf apex run -o "$scratch" --api-version "$api" -f probe.apex
sf apex run -o "$scratch" --api-version "$api" -f misspelled.apex
sf apex run test -o "$scratch" --api-version "$api" -n "RelationshipProbe${api%.*}" -w 8 -r json
```

The first-hop review capture used [missing-first-hop.apex](missing-first-hop.apex)
with `Plain__c`, an object without record types. Each API ran the body in
anonymous Apex and in its own versioned `@IsTest` class. The last column of
[org.tsv](org.tsv) records the four uncaught exceptions.

## Local verification

The pinned build passed the valid-lookup guards and failed all four exact
diagnostic comparisons. The corrected build passed the same replay and the
direct CLI comparison at both APIs in both contexts.

The following commands passed with Go 1.27.4. Formatting covered every changed
Go file. The SOQL and VM selections are guards for existing behavior.

```sh
gofmt -l internal/apextest/multi_hop_custom_lookup_test.go internal/soql/parser.go internal/soql/soql.go internal/vm/soql_runtime.go
go build -p 2 ./...
go vet -p 2 ./...
CGO_ENABLED=1 go test -p 2 -timeout=0 -count=1 -v ./internal/apextest -run '^TestMultiHopCustomLookupNativeReplay$'
CGO_ENABLED=1 go test -p 2 -count=1 ./internal/soql -run '^(TestExecuteProjectsNestedParentRelationshipFields|TestExecuteParentRelationshipProjectionWithMissingParentReturnsRelationshipNull|TestExecutePartialCustomObjectRequiresLookupMetadataForRelationshipFields|TestExecuteNamespacedCustomParentRelationshipFilterUsesUnqualifiedName|TestExecutePackagedCustomParentRelationshipFilterWithoutOrgNamespace|TestExecuteCustomObjectRelationshipProjectionWithMismatchedRelationshipName)$'
CGO_ENABLED=1 go test -p 2 -timeout=0 -count=1 ./internal/vm -run '^(TestExecNestedParentRelationshipUsesStoredLookupField|TestExecNestedRelationshipProjectionWithExplicitNullMiddleLookupUsesTypedNull|TestSOQLUserModeRelationshipSecurityAllowsMetadataRelationshipChain|TestRelationshipPolymorphicTypeUserModeSecurityControlsAtDiscreteAPIs)$'
```

The additional package check, `CGO_ENABLED=1 go test -p 2 -count=1 ./internal/repoguard`,
failed in `TestPublicCampaignData` and `TestPublicReleaseData`. A detached
checkout of the pinned base reproduced the same four findings with
`CGO_ENABLED=1 go test -p 2 -count=1 ./internal/repoguard -run '^(TestPublicCampaignData|TestPublicReleaseData)$'`.
All four findings concern existing files outside this change.
