package server

import (
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// NATIVE future_after_action ../apextest/testdata/conformance/visualforce_remoting_future/org.tsv:2 Visualforce-remoting 59.0
// NATIVE future_after_action ../apextest/testdata/conformance/visualforce_remoting_future/org.tsv:3 Visualforce-remoting 67.0
func TestVisualforceRemotingRunsFutureAfterAction(t *testing.T) {
	const controller = `public with sharing class RemotingFutureProbe {
    @RemoteAction
    public static Integer submit(String tag) {
        writeLater(tag);
        return [SELECT count() FROM Account WHERE Name = :tag];
    }

    @future
    public static void writeLater(String tag) {
        insert new Account(Name = tag, Description = System.isFuture() ? 'future' : 'inline');
    }
}`
	rows := testutil.ReadCaptureTSV(t, "../apextest/testdata/conformance/visualforce_remoting_future/org.tsv")
	if len(rows) != 3 {
		t.Fatalf("expected header and two native observations, got %d rows", len(rows))
	}
	for _, row := range rows[1:] {
		api, scenario, success, count, description := row[0], row[1], row[2], row[3], row[4]
		t.Run(api+"/"+scenario, func(t *testing.T) {
			newHost := func(t *testing.T) asyncDrainHost {
				t.Helper()
				host := newAsyncDrainHostWithFiles(t, api, map[string]string{
					"classes/RemotingFutureProbe.cls":          controller,
					"classes/RemotingFutureProbe.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`,
					"pages/Remote.page":                        `<apex:page controller="RemotingFutureProbe"></apex:page>`,
					"pages/Remote.page-meta.xml":               `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Remote</label></ApexPage>`,
				})
				configureVisualforceTestPrincipal(t, host.handler)
				return host
			}
			submit := func(t *testing.T, handler *Server) {
				t.Helper()
				responses := postVisualforceRemotingWithViewState(t, handler,
					`[{"action":"RemotingFutureProbe","method":"submit","data":["Glade Remoting Future Probe"],"type":"rpc","tid":1}]`)
				if len(responses) != 1 || strconv.FormatBool(responses[0].Status) != success {
					t.Fatalf("responses = %#v, want remoting success %s", responses, success)
				}
				wantCount, err := strconv.ParseFloat(count, 64)
				if err != nil {
					t.Fatal(err)
				}
				if got := responses[0].Result; got != wantCount {
					t.Errorf("Account count inside action = %v, want %v", got, wantCount)
				}
			}
			check := func(t *testing.T, handler *Server) {
				t.Helper()
				accounts := neighborRESTQueryRows(t, handler, serverTestDataPath, "query",
					"SELECT Description FROM Account WHERE Name = 'Glade Remoting Future Probe'")
				if len(accounts) != 1 || accounts[0]["Description"] != description {
					t.Errorf("Accounts after action = %v, want one with Description %q", accounts, description)
				}
			}
			host := newHost(t)
			host.checkRequestAfterRestart(t, func() { submit(t, host.handler) }, check)
			t.Run("in_memory", func(t *testing.T) {
				host := newHost(t)
				host.handler.Store = nil
				submit(t, host.handler)
				check(t, host.handler)
			})
		})
	}
}
