package server

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE metadata_trigger_writes/org.tsv:2-5 REST, anonymous and isTest 50.0,62.0,67.0,68.0.
func TestMetadataDeployTriggerWritesNative(t *testing.T) {
	const dir = "testdata/conformance/metadata_trigger_writes/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := readG2PTSV(t, dir+"org.tsv")
	if len(rows) != 4 {
		t.Fatalf("got %d captured APIs", len(rows))
	}
	// REST version routing and field projection have separate owners.
	// Compare these read responses exactly and also check the saved fields.
	// A known gap until 0.5.6: while savesRunApex is off, no trigger runs for the
	// REST rows. The blocked one is saved, and the read shows no stamp.
	gaps := make(map[string]string)
	for _, gap := range readG2PTSV(t, dir+"gaps.tsv") {
		if len(gap) != 3 || gap[1] != "read" && gap[1] != "blocked" || gap[2] == "" || gaps[gap[0]+gap[1]] != "" {
			t.Fatal("invalid gap")
		}
		gaps[gap[0]+gap[1]] = strings.ReplaceAll(gap[2], `\n`, "\n")
	}
	for _, row := range rows {
		if len(row) != 7 || row[6] != "2" {
			t.Fatal("missing paired observations")
		}
		api := row[0]
		blockedGap, readGap := gaps[api+"blocked"], gaps[api+"read"]
		delete(gaps, api+"blocked")
		delete(gaps, api+"read")
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				root := deployProject(t, map[string]string{
					"classes/WriteCheck.cls":          read("WriteCheck.cls"),
					"classes/WriteCheck.cls-meta.xml": "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>",
				})
				org := testOrg()
				org.Objects["Account"].Definition.Fields["AccountNumber"] = storage.Field{APIName: "AccountNumber", Type: storage.FieldString}
				s := deployServer(t, root, &org, nil)
				deployTriggers(t, s, api, `{"testLevel":"NoTestRun"}`, map[string]string{"StampRows": read("StampRows.trigger"), "DisabledRows": read("DisabledRows.trigger")}, "DisabledRows")
				base := gateBase(api)
				anon := s.send("GET", base+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape(read("writes.apex")), nil, nil)
				if row[1] != "ok" || anon.code != 200 || gateObject(anon.data)["success"] != true {
					t.Errorf("anonymous: HTTP %d %s", anon.code, anon.raw)
				}
				job := deployJob(t, s, `{"testLevel":"RunSpecifiedTests","runTests":["WriteCheck"],"checkOnly":true}`, nil, nil, map[string]string{"Control": "ok"})
				if row[2] != "checkRows=Pass" || job.status() != "Succeeded" || job.Tests == nil || job.Tests.completed != 1 || len(job.Tests.successes) != 1 || job.Tests.successes[0]["methodName"] != "checkRows" {
					t.Errorf("deployment test: %+v", job.Tests)
				}
				name := "Direct" + strings.TrimSuffix(api, ".0")
				blocked := s.send("POST", base+"sobjects/Account", []byte(`{"Name":"Blocked"}`), nil)
				insert := s.send("POST", base+"sobjects/Account", gateJSON(t, map[string]string{"Name": name}), nil)
				id, _ := gateObject(insert.data)["id"].(string)
				_, saved, ok := storage.LookupRecordByID(org.Objects["Account"].Records, storage.ID(id))
				number, present := saved.GetField("AccountNumber")
				if !ok || saved.Fields["Name"].String != name || (saved.Fields["Description"].String == "created") == (blockedGap != "") || present && number.Kind != storage.ValueNull {
					t.Error("unexpected stored fields after trigger execution")
				}
				kept := false
				for _, account := range org.Objects["Account"].Records {
					kept = kept || account.Fields["Name"].String == "Blocked"
				}
				if kept != (blockedGap != "") {
					t.Errorf("the blocked insert was persisted: %t", kept)
				}
				query := "SELECT Description, AccountNumber FROM Account WHERE Name='" + name + "'"
				get := s.send("GET", base+"query?q="+url.QueryEscape(query), nil, nil)
				for i, r := range []gatePageResult{blocked, insert, get} {
					got := g2pNormalizeIDs(fmt.Sprintf("HTTP %d\n%s", r.code, r.raw), nil)
					want := strings.ReplaceAll(row[3+i], `\n`, "\n")
					if gap := []string{blockedGap, "", readGap}[i]; gap != "" {
						if g2pSameBody(got, want) {
							t.Fatalf("response %d matches the capture, remove the closed gap", i)
						}
						want = gap
					}
					if !g2pSameBody(got, want) {
						t.Errorf("response %d: got %s want %s", i, got, want)
					}
				}
			})
		}
	}
	if len(gaps) != 0 {
		t.Fatal("gap without a native row")
	}
}
