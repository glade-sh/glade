package server

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const viewProbeController = `
public class AjaxController {
  @RemoteAction public static String observe(String kind) {
    if (kind == 'ready') return 'ok';
    if (kind == 'page') return ApexPages.currentPage() == null ? 'absent' : 'present';
    if (kind == 'query') return [SELECT COUNT() FROM ListView WHERE DeveloperName='ProbeLocal'] > 0 ? 'yes' : 'no';
    ApexPages.StandardSetController rows;
    if (kind == 'list') rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
    else rows = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id FROM Account LIMIT 1]));
    for (SelectOption opt : rows.getListViewOptions()) if (opt.getLabel() == 'Probe Local') return 'yes';
    return 'no';
  }
}`

// NATIVE testdata/visualforce_remoting_views/org.tsv covers the remoting
// context, both constructors and a direct query for the same project view.
func TestVisualforceRemotingViewsNative(t *testing.T) {
	data, err := os.ReadFile("testdata/visualforce_remoting_views/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	decoder := csv.NewReader(strings.NewReader(string(data)))
	decoder.Comma = '\t'
	table, err := decoder.ReadAll()
	if err != nil || len(table) != 9 || strings.Join(table[0], ",") != "run,api,ready,page,query,locator,list" {
		t.Fatalf("remoting observations: %d rows, %v", len(table), err)
	}
	for _, row := range table[1:] {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			s := newVisualforceFixtureServerAtAPI(t, "Remote.page", `<apex:page controller="AjaxController" showHeader="false" sidebar="false">ready</apex:page>`, viewProbeController, row[1])
			storage.EnsureStandardObject(s.Org, "Account")
			addAccountForTest(s.Org, "001000000000001AAA", "Parent")
			path := filepath.Join(s.Source.Project.Root, "force-app/main/default/objects/Account/listViews/ProbeLocal.listView-meta.xml")
			writeServerTestFile(t, path, `<ListView xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProbeLocal</fullName><columns>ACCOUNT.NAME</columns><filterScope>Everything</filterScope><label>Probe Local</label></ListView>`)
			s.Source.Project.ListViewFiles = []string{path}
			s.Store = &failingStore{}
			envelope := remotingEnvelopeWithViewState(t, s, `[{"action":"AjaxController","method":"observe","data":["CASE"],"type":"rpc","tid":1}]`)
			for i, kind := range table[0][2:] {
				t.Run(kind, func(t *testing.T) {
					result := postVisualforceRemoting(t, s, strings.Replace(envelope, `"CASE"`, fmt.Sprintf("%q", kind), 1))
					if len(result) != 1 || !result[0].Status || result[0].Result != row[i+2] {
						t.Errorf("want %s, got %+v", row[i+2], result)
					}
				})
			}
			if len(s.Org.Objects["ListView"].Records) != 0 {
				t.Error("project view leaked into stored records")
			}
		})
	}
}
