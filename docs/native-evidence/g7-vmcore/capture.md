# Schema Address and mixed Id sorting

Salesforce source APIs 62.0 and 67.0. Projections from the existing
internal/apextest/testdata/conformance captures named in org.tsv.

address_record preserves the five order vectors from
nulls_order_location_address_lookup. The advisor archive's sampled
loose-e5161dbe367ac2107522e825 uses that fixture's identical NullProbe67_00
source.

mixed_id_sort projects parentMode from nulls_order_provisioning_user_boundary.
Its NullCore62 and NullCore67 set parentMode to created after sorting IDs from
UserInfo and inserted User records. The local replay isolates that sort.
The archived remaining-ac6afa9bfbfb08eb8cbbdb9b uses the identical NullCore67
helper. The all-string sort in the replay checks the resulting ID order locally.

[Native observations](../../../internal/vm/testdata/conformance/g7-vmcore/org.tsv)
