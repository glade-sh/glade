# Abstract override redeclaration and API version

Both anonymous probes reach the deliberate exception on Salesforce at every API version from 50.0 through 68.0. The Glade CLI returns the same exception in its JSON diagnostic. Its debug log encodes vertical bars in the raw fatal event. Decoding that event yields the native exception text. The CLI regression checks all 38 observations against the saved rows. [Transport capture](../../../internal/apextest/testdata/conformance/abstract-override-redeclaration-version/exception-transport.tsv)

## Earlier four-version capture

Both probes declare a public, zero-argument `String` method as `abstract override` in an abstract subclass. One inherits an abstract method; the other inherits a virtual concrete method. Their anonymous Apex reaches the deliberate result exception on native at APIs 50, 58, 62 and 68. Glade instead rejects both declarations at compile time at APIs 50 and 58, and reaches the same result at 62 and 68. All eight rows are retained; four are differences.

No native boundary is observed at the sampled versions. The exact native boundary, if any, is not established. The pinned Glade semantic analyzer suppresses the abstract/override diagnostic for its captured redeclaration shape only at API 62 and above, in `internal/sema/abstract_redeclaration.go` and `internal/sema/declaration_contracts.go`. This is the suspected common cause of the two captured differences, not a claim about other signatures, visibility, hierarchy shapes or routes. Related saved-test forms exist but have not yet produced paired observations; these rows use the anonymous route only.
