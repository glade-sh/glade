package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestQueryLocatorChildRelationshipSourceVersions(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/custom_platform_describe/mixed_locator/org.tsv"
	rows := testutil.ReadCaptureTSV(t, fixture)
	want := make(map[[4]string]bool)
	for _, api := range testutil.ApexCaptureAPIs() {
		for _, route := range []string{"saved", "@IsTest"} {
			for _, entry := range []string{"getQueryLocator", "getQueryLocatorWithBinds"} {
				want[[4]string{route, api, "61.0", entry}] = true
				want[[4]string{route, "62.0", api, entry}] = true
			}
		}
	}
	if len(rows) != len(want)+1 {
		t.Fatalf("got %d native locator rows, want %d", len(rows)-1, len(want))
	}

	for i, row := range rows[1:] {
		if len(row) != 5 || !want[[4]string(row[:4])] {
			t.Fatalf("unexpected native row at %s:%d", fixture, i+2)
		}
		delete(want, [4]string(row[:4]))
		route, producerAPI, consumerAPI, entry := row[0], row[1], row[2], row[3]
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			org := storage.NewOrgState()
			org.Objects["LinkProbe__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: "LinkProbe__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
					"Id": {APIName: "Id", Type: storage.FieldID}, "Name": {APIName: "Name", Type: storage.FieldString},
				},
			}}
			machine := New(nil)
			machine.SetOrg(&org)
			if route == "@IsTest" {
				machine.EnableTestContext()
			}
			args := "q"
			if entry == "getQueryLocatorWithBinds" {
				args = "q, new Map<String,Object>{'wanted'=>wanted}, AccessLevel.SYSTEM_MODE"
			}
			producer, err := CompileAnonymousWithOptions(`String wanted='probe';
				String q='SELECT Id, Name, (SELECT Id FROM ApprovalWorkItems) FROM LinkProbe__c WHERE Name = :wanted';
				return Database.`+entry+"("+args+");", CompileOptions{APIVersion: producerAPI})
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.RegisterMethod(Method{
				Name: "Producer.make", ClassName: "Producer", ReturnType: "Database.QueryLocator",
				IsStatic: true, APIVersion: producerAPI, Program: producer,
			}); err != nil {
				t.Fatal(err)
			}
			consumer, err := CompileAnonymousWithOptions(`insert new LinkProbe__c(Name='probe');
				try {
					Database.QueryLocator locator = Producer.make();
					System.debug(String.valueOf(locator.iterator().hasNext()));
				} catch (Exception e) {
					System.debug(e.getTypeName() + ': ' + e.getMessage());
				}`, CompileOptions{APIVersion: consumerAPI})
			if err != nil {
				t.Fatal(err)
			}
			var result Result
			_, err = machine.callMethod(Method{
				Name: "Consumer.read", ClassName: "Consumer", ReturnType: "void",
				IsStatic: true, APIVersion: consumerAPI, Program: consumer,
			}, nil, &result)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != row[4] {
				t.Fatalf("%s:%d wants %s, got %v", fixture, i+2, row[4], result.Debug)
			}
		})
	}
}
