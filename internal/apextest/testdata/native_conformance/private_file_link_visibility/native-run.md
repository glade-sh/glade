# Private file visibility for record and User links

One test class was deployed at each of APIs 62.0, 67.0, and 68.0 in a disposable Developer scratch org. Each test method ran independently twice through POST tooling/runTestsSynchronous at its class version. The adjacent class source contains every method and its complete setup. Each deployment used the same class name and source with the API under test in the sidecar.

Each method creates a Standard User viewer, a parent Account, a file, and an explicit ContentDocumentLink. Under `System.runAs(viewer)`, user-mode counts test both parent access and direct ID-filtered ContentDocument visibility. The public, AllUsers record link provides a positive control. Other methods intentionally report counts or a rejected link's complete first SaveResult error in an assertion. The two direct-link controls vary only link visibility with the recipient fixed.

The UTC column marks receipt. Test duration and component IDs are volatile. The stored JSON preserves the response after ID and identity scrubbing and JSON whitespace normalization. The comparison uses the named method's success or exact failure diagnostic. Tooling headers include Content-Type and Allow. Session and tracking headers are excluded.

Both repetitions at all three versions returned the private file through its explicit AllUsers User link. The private AllUsers Account link yielded zero documents for the viewer. InternalUsers failed at link creation for Account and User. SharedUsers also failed for the User link with an error naming the org’s internal User sharing setting. Observing the viewer’s document count after a successful direct SharedUsers link requires private internal User sharing. The default org rejected that setup, so that count remains INCONCLUSIVE.

The lifecycle guard deleted the scratch org after the batch. Independent Dev Hub queries confirmed one job-owned allocation before deletion and zero afterward.

The private internal User sharing follow-up captured the successful direct SharedUsers link and its recipient count at all three API versions. [Private sharing receipts](private-internal-sharing/native-run.md)
