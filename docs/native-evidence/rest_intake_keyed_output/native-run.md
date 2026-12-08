# REST intake and keyed Account output

Salesforce ran the private named Apex tests in a fresh Developer Edition scratch org on 2026-11-30 between 15:14 and 15:22 UTC. The Dev Hub subsequently reported the scratch org as Deleted.

The deployable project, test results and ordered observations are in the [conformance fixture](../../../internal/apextest/testdata/conformance/rest_intake_keyed_output).

## Reproduction

Deploy the project at each Apex source API (62.0, 67.0 and 68.0), setting both class metadata versions and the project source API. Use the included scratch definition with its default features. The intake object has a text Name and four optional Text(255) fields. Account has an optional Text(255) key. The deployment contains no profile metadata. The running user is the default administrator. For the assigned cases, assign SampleIntakeAccess before the test transaction. For the unassigned cases, leave the permission set deployed with its assignment absent.

Run each method separately using `sf apex run test --tests SampleIntakeProbeTest.<method> --synchronous --api-version <version> --target-org <scratch> --json`. Each method uses isolated test data and one synthetic input. The REST test sets RestContext and calls the annotated handler directly. The direct worker control seeds the intake and calls the processing method synchronously. The direct insert controls bypass the worker and check the two projected field lists.

The case table records the named test result or terminal exception. The observation table preserves the order and repetitions of the SAMPLE debug messages within each test. Only the debug payload was retained, with log HTML entities decoded. The REST probe reads back the stored raw payload before stopTest and reads the worker's persisted result after stopTest.

## Observations

With the grant assigned, the REST handler returned 202 and queued the worker. One raw intake existed before the drain. After the drain the decoded key was probe and the output SaveResult succeeded with zero errors. The REST test and both direct paths returned one keyed Account at all three source APIs.

Without the grant, the object checks passed and the raw and key field checks reported false. The handler returned 403 at the intake check. At API 62.0 the direct worker decoded the key, stopped at the output field check and returned zero keyed rows. The direct insert succeeded. At APIs 67.0 and 68.0 the direct insert returned one CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY error. The subsequent static lookup raised a missing-column QueryException for the key.

Pinned Glade at e15f33b0d4587649bac58b319829bd2ef8fb708f matched the assigned cases. With the set unassigned it reported read and create access to the Account key. At API 67.0 both runtimes rejected the direct insert, but pinned Glade then returned an empty list from the keyed lookup. These observations establish the synthetic contract. The historical import's effective field grants and worker SaveResult were unavailable for comparison.
