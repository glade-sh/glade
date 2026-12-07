package apextest

import "testing"

func TestIndexedListAddAtSizeNativeConformance(t *testing.T) {
	runListNeighborNativeConformance(t, "indexed_list_insertion/neighbor_g1_15", "Juniper15AddAtSizeTest")
}
