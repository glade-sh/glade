package vm

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestQueriedCustomDatetimeListConcatNativeConformance(t *testing.T) {
	// Native int6 remaining-1f0907c3d9a1e40c8f5f4192 / EvtTest.t,
	// APIs 50.0–66.0, renders CD__c as a Datetime value in ROW0.
	const objectName = "LogRec__c"
	const userID = "005000000000001AAA"
	const rowID = "a99000000000001AAA"
	const capturedInstant = "2026-11-25T09:57:34Z"
	const want = "ROW0=(LogRec__c:{Usr__c=<USER_ID>, CB__c=<USER_ID>, CD__c=2026-11-25 09:57:34, Id=<ROW_ID>})"
	normalizeIDs := strings.NewReplacer(userID, "<USER_ID>", rowID, "<ROW_ID>")

	org := storage.NewOrgState()
	org.Objects[objectName] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   objectName,
			KeyPrefix: "a99",
			Fields: map[string]storage.Field{
				"Usr__c": {APIName: "Usr__c", Type: storage.FieldReference, ReferenceTo: []string{"User"}},
				"CB__c":  {APIName: "CB__c", Type: storage.FieldString},
				"CD__c":  {APIName: "CD__c", Type: storage.FieldDateTime},
			},
		},
		Records: map[storage.ID]storage.Record{
			rowID: {
				ID:     rowID,
				Object: objectName,
				Fields: map[string]storage.Value{
					"Usr__c": storage.IDValue(userID),
					"CB__c":  storage.StringValue(userID),
					"CD__c":  storage.DateTimeValue(capturedInstant),
				},
			},
		},
	}

	for major := 50; major <= 66; major++ {
		version := fmt.Sprintf("%d.0", major)
		t.Run(version, func(t *testing.T) {
			machine := New(nil)
			machine.SetOrg(&org)
			machine.EnableTestContext()
			machine.currentMethod.APIVersion = version
			machine.currentMethod.Modifiers = []string{"IsTest"}
			result := &Result{}
			rows, err := machine.executeSOQLForType(
				"SELECT Usr__c, CB__c, CD__c FROM LogRec__c", "List<LogRec__c>", result,
			)
			if err != nil || len(rows.Coll.GetList()) != 1 {
				t.Fatalf("fixture returned %d rows, err = %v", len(rows.Coll.GetList()), err)
			}

			got, err := machine.evalBinary("+", String("ROW0="), rows, result)
			if err != nil {
				t.Fatal(err)
			}
			if text := normalizeIDs.Replace(got.Text); text != want {
				t.Fatalf("rendered row = %q, want %q", text, want)
			}
			stored := rows.Coll.GetList()[0].Fields["CD__c"]
			instant, err := parsePlatformDatetime(stored)
			if err != nil || instant.Format("2006-01-02T15:04:05Z07:00") != capturedInstant {
				t.Fatalf("query row Datetime changed after concatenation: %v, %v", instant, err)
			}
		})
	}
}
