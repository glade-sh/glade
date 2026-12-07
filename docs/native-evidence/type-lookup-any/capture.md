# Type lookup of ANY

Four saved-test probes pass `ANY` to `Type.forName`: two as a literal and two after extracting it from a caught list-cast exception message. Native returns the `Object` type at APIs 50, 58, 62 and 68. Glade returns null at 50 and 58 and matches at 62 and 68. The rows include all four samples, for eight differences and eight matching controls. Native scratch deletion was verified and Glade used the bound Tier 1 binary.

No native boundary B is established: no change is observed at the four samples; intermediate versions and the anonymous route have not been captured. In the pinned tree, `internal/vm/class_lookup.go` `typeForName` resolves the unqualified uppercase name `ANY` only when `collectionCastReflectionEnabled` in `internal/vm/collection_cast_reflection.go` permits it, starting at API 62. These rows do not establish case-insensitive or explicitly namespaced lookup behavior.
