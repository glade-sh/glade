# System.hashCode on user-defined objects

Three saved tests call `System.hashCode` on an object with a public `hashCode()` override. Native calls the override at APIs 50, 58, 62 and 68: it returns 37 for the direct case, propagates the exception for the throwing case, and lets equal composite keys find the same map entry. At API 50 Glade uses identity hashes instead, fails the composite map lookup, or fails to propagate the override's exception; at 58, 62 and 68 it matches these native outcomes. The rows include three differences and nine matching controls.

Two additional native repeats at API 50 for each case reproduced the original outcome exactly. Repeat rows use `-repeat-1` and `-repeat-2` case IDs and the same source file. All native scratch deletions were verified and Glade used the bound Tier 1 binary. This family concerns explicit overrides; the separately indexed plain-object identity hash is nondeterministic and is not an exact-value oracle.

No native boundary B is established: no native change is observed at the four samples, and intermediate versions and anonymous execution have not been measured. The pinned `internal/vm/system_custom_hash.go` `systemCustomHashCode` uses the custom-source path only at API 52 and later. These rows do not establish behavior of unrelated hash implementations or collection shapes.
