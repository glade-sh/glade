package apextest

import "testing"

// NATIVE testdata/conformance/collection_edits/org.tsv:2-129 istest and anonymous 50.0, 62.0, 67.0, 68.0
func TestCollectionEditsNativeConformance(t *testing.T) {
	checkCollectionRows(t, "collection_edits", 32)
}

// NATIVE testdata/conformance/collection_member_identity/org.tsv:2-73 istest and anonymous 50.0, 62.0, 67.0, 68.0
func TestCollectionMemberIdentityNativeConformance(t *testing.T) {
	checkCollectionRows(t, "collection_member_identity", 18)
}

// NATIVE testdata/conformance/collection_id_members/org.tsv:2-113 istest and anonymous 50.0, 62.0, 67.0, 68.0
func TestCollectionIdMembersNativeConformance(t *testing.T) {
	checkCollectionRows(t, "collection_id_members", 28)
}

func checkCollectionRows(t *testing.T, family string, count int) {
	t.Helper()
	dir := "testdata/conformance/" + family
	rows := readRouteRows(t, dir)
	cases := readNativeTSV(t, dir+"/cases.tsv")
	if len(rows) != 4*count || len(cases) != count {
		t.Fatalf("got %d rows for %d cases, want %d for %d", len(rows), len(cases), 4*count, count)
	}
	for _, c := range cases {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			row := routeRowFor(t, rows, c["id"], api)
			if row.fields["route"] != c["route"] || row.fields["residue"] != map[string]string{"istest": "n/a", "anonymous": "0"}[c["route"]] {
				t.Fatalf("invalid route or residue at %s/org.tsv:%d", dir, row.line)
			}
		}
	}
	inBothTiers(t, func(t *testing.T) {
		compareTierWithExactGaps(t, []string{family})
	})
}
