# JSON debug lines and anonymous assertion messages

The two observations use different Salesforce result fields. The capture revision and line for every API from 50.0 through 68.0 are recorded in internal/apextest/testdata/conformance/json_and_exception_transport/org.tsv.

## Named JSON test

The test runs the entire surf_json/jn07.apex body in a saved test method at each API. The archived capture contains six USER_DEBUG payloads per API. All 114 lines match Glade's Salesforce log representation, including the decimal, integer, explicit null, field order, nested relationship, record URLs and round-trip result. The table uses separate placeholders for the Account and Contact created during execution. The replay checked the Contact's AccountId against the Account Id, and checked both URL identifiers against the corresponding record Id before binding those two generated identities. Everything else in each line was compared byte for byte.

The native comparison read the USER_DEBUG payloads, and the local comparison read the saved method’s debug array. No normalization was applied to this probe. TestJSONWireSavedClassNative compares the six messages from VersionProbec5f5dc15170c.probe in order, decoding log pipes and binding the inserted Account and Contact IDs. It also compares the six formatted USER_DEBUG payloads with the archived log encoding.

## Anonymous Iterable assertion

The anonymous native execution rows at API 50.0 through 59.0 report System.AssertException with the message “Assertion Failed: ITER_OBS|instanceof=true”. At API 60.0 through 68.0 the fixture is rejected by the always-true instanceof diagnostic. The saved-class controls are recorded separately in internal/sema/testdata/conformance/iterable-instanceof-diagnostic/org.tsv.

The local replay declared IterableList.BaseClass and its subclass in a project companion. Anonymous Apex evaluated a List of the subclass against Iterable of the base class and carried the boolean through System.assert. At each API below 60, glade exec --json returned the native exception type and literal message. Its Salesforce-style log encoded the pipe in FATAL_ERROR. At each later API the native compile diagnostic matched the Glade diagnostic text.

The local comparison reads the raw FATAL_ERROR payload for a failed Glade execution. The Salesforce comparison reads the structured exceptionMessage field.

The [anonymous iterator controls](../anonymous_iterator/native-run.md) cover the same version boundaries.
