# Chatter feed item return type

Captured 2026-11-30 at 14:17 UTC in a fresh Developer Edition scratch org
with `chatterSettings.enableChatter=true`. The capture used the scratch
administrator's personal feed (`me`), a null community ID and one synthetic
text segment. The two-argument overload has no matching native test setter.
Only the named Apex test called the service.

The synthetic class and its metadata are in the [fixture project](../../../internal/apextest/testdata/conformance/chatter_feed_item_return/project). For the capture, the
class name had the API major version appended, and its metadata used that
source API. Each class was selected separately with
`sf apex run test --class-names <class> --synchronous`. All nine methods
reported their observation through the intentional assertion in the source.
The JSON payload from each assertion is recorded with its keys sorted. [Native rows](../../../internal/apextest/testdata/conformance/chatter_feed_item_return/org.tsv)
A count of FeedItem records immediately before and after the three test
runs returned four both times. Scratch org deletion was verified against the Dev Hub.

At APIs 62.0, 67.0 and 68.0 the incompatible cast to Date named
`ConnectApi.FeedItem` as the runtime type. The requested cast produced a
non-null FeedItem. Direct construction also succeeded. The data-siloed
method raised `System.UnsupportedOperationException` at the service call.

On pinned Glade `e15f33b0d4587649bac58b319829bd2ef8fb708f`, the named
test returned a non-null `ConnectApi.FeedElement`, failed the FeedItem
instance check and threw `System.TypeException` on the FeedItem cast.
The constructor and siloed controls matched Salesforce.
