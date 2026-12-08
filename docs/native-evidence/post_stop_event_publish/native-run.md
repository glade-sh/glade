# Native run

Captured on 2026-12-01 at 00:47 UTC. Salesforce Developer scratch org. Deployed the fixture with separate named
@IsTest classes at source API versions 62.0, 67.0, and 68.0. Both
subscriber triggers were deployed at API 62.0.

Ran sf apex run test for the three classes. The intentional assertion
in each method reports publish success and subscriber row counts.
org.tsv records the six assertion payloads, without the POST_STOP marker.
