package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE automated user fields g2p_rest_query/org.tsv:1258-1333 query/queryAll 50.0-68.0
func TestPlatformUserFieldsAfterImport(t *testing.T) {
	const dir = "testdata/conformance/g2p_rest_query/"
	queries := map[string]string{}
	for _, c := range readG2PTSV(t, dir+"cases.tsv") {
		if strings.HasPrefix(c[0], "user-platform-") {
			queries[c[0]] = c[5]
		}
	}
	captured := readG2PTSV(t, dir+"org.tsv")
	for _, mode := range []string{"empty", "partial", "stored profile"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			s := New(&org)
			defer s.Close()
			const clean = "005000000000031"
			const process = "005000000000032"
			const profile = "00e000000000017"
			if mode != "empty" {
				rows := []storage.FixtureRecord{importedPlatformRow(clean, "Data.com Clean"), importedPlatformRow(process, "Automated Process")}
				if mode == "stored profile" {
					rows[0].Fields["ProfileId"] = storage.IDValue(profile)
				}
				postImportedRows(t, s, "merge", storage.FixtureObject{Name: "User", Records: rows})
			}
			n := 0
			for i, row := range captured {
				statement, ok := queries[row[2]]
				if !ok {
					continue
				}
				n++
				route := "query"
				if strings.HasSuffix(row[2], "-qall") {
					route = "queryAll"
				}
				rec := restQueryRequest(s, restQueryPath(row[1], route, statement), "")
				got := g2pNormalizeIDs(fmt.Sprintf("HTTP %d\n%s", rec.Code, strings.TrimSpace(rec.Body.String())), nil)
				if !g2pSameBody(got, strings.ReplaceAll(row[3], `\n`, "\n")) {
					t.Errorf("platform projection differs from org.tsv:%d %s %s", i+2, row[1], row[2])
				}
			}
			if n != 76 {
				t.Fatalf("checked %d rows", n)
			}
			if mode == "empty" {
				return
			}
			const q = "SELECT Id, ProfileId FROM User WHERE UserType='AutomatedProcess'"
			for _, row := range neighborRESTQueryRows(t, s, "/services/data/v67.0", "query", q) {
				id, _ := row["Id"].(string)
				if !storage.IDsEqual(storage.ID(id), clean) && !storage.IDsEqual(storage.ID(id), process) {
					t.Error("lost an imported identity")
				}
				p, _ := row["ProfileId"].(string)
				if mode == "stored profile" && !storage.IDsEqual(storage.ID(p), profile) {
					t.Error("lost the imported profile")
				}
			}
			if _, ok := s.Org.Objects["User"].Records[process].GetField("ProfileId"); ok {
				t.Error("query changed the stored record")
			}
		})
	}
}

func TestPlatformProjectionKeepsOccupiedIDs(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	s := New(&org)
	defer s.Close()
	occupied := storage.ID(storage.ID18("005000000000lo1"))
	other := storage.FixtureRecord{ID: occupied, Fields: map[string]storage.Value{
		"Name": storage.StringValue("Local"), "UserType": storage.StringValue("Standard"),
	}}
	const id = "005000000000031"
	clean := importedPlatformRow(id, "Data.com Clean")
	delete(clean.Fields, "Name")
	clean.Fields["Alias"] = storage.StringValue("autocln")
	clean.Fields["IsActive"] = storage.BooleanValue(false)
	clean.ExplicitNulls = []string{"LocaleSidKey"}
	postImportedRows(t, s, "merge", storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{clean, other}})
	const q = "SELECT Id,Name,IsActive,LocaleSidKey FROM User WHERE UserType='AutomatedProcess' ORDER BY Name"
	rows := neighborRESTQueryRows(t, s, "/services/data/v67.0", "query", q)
	if len(rows) != 2 || rows[0]["Name"] != "Automated Process" || rows[1]["Name"] != "Data.com Clean" {
		t.Fatal("missing platform user after an occupied projection key")
	}
	process, _ := rows[0]["Id"].(string)
	stored, _ := rows[1]["Id"].(string)
	if process == "" || storage.IDsEqual(storage.ID(process), occupied) || !storage.IDsEqual(storage.ID(stored), id) {
		t.Error("projection reused an occupied key or changed the imported key")
	}
	if rows[1]["IsActive"] != false || rows[1]["LocaleSidKey"] != nil {
		t.Error("projection replaced explicit settings")
	}
}
