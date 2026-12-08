# Aura handled exception messages

The captured [native rows](../../../internal/apextest/testdata/conformance/handled_message_boundary/org.tsv) are stored with the Apex fixture.

Captured in Developer scratch orgs from 2026-11-30T12:16:54Z through 2026-11-30T12:19:34Z.

The synthetic project was deployed separately at API 62.0, 67.0, and 68.0.
`sf apex run` checked the anonymous entry point. An anonymous assertion calling
the same probe returned its JSON when debug output was unavailable.
`sf apex run test` ran `HandledMessageProbeTest.observe` and returned the named
test observation in the assertion message.

The original anonymous and named observations repeated at API 62.0 and 67.0.
The named rows add the message before throwing, from a catch and the
original reference, and after an explicit replacement. They also record
the displayed exception from `toString()` and `String.valueOf()`.

Direct anonymous AuraHandledException construction independently returned
`System.LimitException: Can only throw this exception type from VisualForce or Aura context`
at all three versions.

Salesforce CLI reported successful deletion for every scratch org created
during the captures.
