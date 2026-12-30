package vm

import (
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A report leaves out the column of a field that the user may not read, and is
// refused if the user may not read its objects.
// NATIVE internal/apextest/testdata/conformance/report_read_access/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestReportFollowsObjectAndFieldPermissions(t *testing.T) {
	const profile = "00e000000000998"
	const refused = "System.NoDataFoundException~You don’t have sufficient privileges to perform this operation."
	shown := map[string]string{
		"Accounts": "Mine+A-1/1", "Contacts": "Own/3", "My_Contacts": "Own/3", "Opportunities": "Mine+$5.00/1",
	}
	with := func(changes map[string]string) map[string]string {
		want := map[string]string{}
		for name, value := range shown {
			want[name] = value
		}
		for name, value := range changes {
			want[name] = value
		}
		return want
	}
	for _, tc := range []struct {
		name, denied, saved, profileName string
		want                             map[string]string
	}{
		{"everything readable", "", "", "", shown},
		{"no account number", "Account.AccountNumber", "", "", with(map[string]string{"Accounts": "Mine/1"})},
		{"no amount", "Opportunity.Amount", "", "", with(map[string]string{"Opportunities": "Mine/1"})},
		{"no account of a contact", "Contact.AccountId", "", "", with(map[string]string{"Contacts": "Own/1", "My_Contacts": "Own/1"})},
		{"no contacts", "Contact", "", "", with(map[string]string{"Contacts": refused, "My_Contacts": refused})},
		{"no opportunities", "Opportunity", "", "", with(map[string]string{"Opportunities": refused})},
		{"no accounts", "Account", "", "", with(map[string]string{"Accounts": refused, "Contacts": refused, "My_Contacts": refused})},
		// Without a row below API 50 the answer of 0.5.4 stays.
		{"no account number, saved at 49", "Account.AccountNumber", "49.0", "", shown},
		{"no contacts, saved at 49", "Contact", "49.0", "", shown},
		{"no account of a contact, saved at 49", "Contact.AccountId", "49.0", "", shown},
		{"administrator", "", "", "System Administrator", with(map[string]string{
			"Accounts": "Mine+A-1/2", "Contacts": "Elsewhere/4", "Opportunities": "Mine+$5.00/2"})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := sharedReportMachine(t, "ControlledByParent", false, func(org *storage.OrgState) {
				for _, name := range []string{"Profile", "ObjectPermissions", "FieldPermissions"} {
					storage.EnsureStandardObject(org, name)
				}
				org.Objects["User"].Records[sharedReportReader].Fields["ProfileId"] = storage.IDValue(profile)
				org.Objects["Profile"].Records[profile] = storage.Record{ID: profile, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue(tc.profileName)}}
				if tc.profileName != "" {
					return
				}
				for i, object := range []string{"Account", "Contact", "Opportunity"} {
					id := storage.ID("11000000000090" + string(rune('1'+i)))
					org.Objects["ObjectPermissions"].Records[id] = storage.Record{ID: id, Object: "ObjectPermissions", Fields: map[string]storage.Value{
						"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue(object), "PermissionsRead": storage.BooleanValue(tc.denied != object),
					}}
				}
				for i, field := range []string{"Account.AccountNumber", "Opportunity.Amount", "Contact.AccountId"} {
					id := storage.ID("0FP00000000090" + string(rune('1'+i)))
					org.Objects["FieldPermissions"].Records[id] = storage.Record{ID: id, Object: "FieldPermissions", Fields: map[string]storage.Value{
						"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue(field[:strings.Index(field, ".")]),
						"Field": storage.StringValue(field), "PermissionsRead": storage.BooleanValue(tc.denied != field),
					}}
				}
			})
			machine.currentMethod.SavedAPIVersion = tc.saved
			program, err := CompileAnonymousWithOptions(`
Map<String, Id> instances = new Map<String, Id>();
Map<String, String> refusals = new Map<String, String>();
List<Report> saved = [SELECT Id, DeveloperName FROM Report];
Test.startTest();
for (Report r : saved) {
	try {
		instances.put(r.DeveloperName, Reports.ReportManager.runAsyncReport(r.Id, true).getId());
	} catch (Exception e) {
		refusals.put(r.DeveloperName, e.getTypeName() + '~' + e.getMessage());
	}
}
Test.stopTest();
for (Report r : saved) {
	for (Boolean later : new List<Boolean>{false, true}) {
		String line;
		if (later && refusals.containsKey(r.DeveloperName)) {
			line = refusals.get(r.DeveloperName);
		} else {
			try {
				Reports.ReportResults results = later ? Reports.ReportManager.getReportInstance(instances.get(r.DeveloperName)).getReportResults() : Reports.ReportManager.runReport(r.Id, true);
				Reports.ReportFactWithDetails fact = (Reports.ReportFactWithDetails) results.getFactMap().get('T!T');
				List<String> rows = new List<String>();
				for (Reports.ReportDetailRow row : fact.getRows()) {
					List<Reports.ReportDataCell> cells = row.getDataCells();
					String text = cells[0].getLabel();
					if (cells.size() > 1) text += '+' + cells[1].getLabel() + (cells[1].getValue() == null ? 'null' : '');
					rows.add(text);
				}
				rows.sort();
				line = rows[0] + '/' + fact.getAggregates()[0].getLabel();
			} catch (Exception e) {
				line = e.getTypeName() + '~' + e.getMessage();
			}
		}
		System.debug(r.DeveloperName + '|' + line);
	}
	String counted;
	try {
		counted = Reports.ReportManager.runReport(r.Id, false).getFactMap().get('T!T').getAggregates()[0].getLabel();
	} catch (Exception e) {
		counted = e.getTypeName() + '~' + e.getMessage();
	}
	System.debug('count ' + r.DeveloperName + '|' + counted);
	String described = 'ok';
	try {
		Reports.ReportManager.describeReport(r.Id);
	} catch (Exception e) {
		described = e.getTypeName() + '~' + e.getMessage();
	}
	System.debug('describe ' + r.DeveloperName + '|' + described);
}`, CompileOptions{APIVersion: "62.0"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string][]string{}
			for _, line := range result.Debug {
				name, value, _ := strings.Cut(line, "|")
				got[name] = append(got[name], value)
			}
			want := map[string][]string{}
			for name, value := range tc.want {
				want[name] = []string{value, value}
				if tc.saved == "49.0" {
					// Glade 0.5.4 refused each asynchronous report.
					want[name][1] = "System.UnsupportedOperationException~reports.ReportManager.runAsyncReport requires the hosted Reports service"
				}
				want["count "+name] = []string{value[strings.LastIndex(value, "/")+1:]}
				want["describe "+name] = []string{"ok"}
				if value == refused {
					want["describe "+name] = []string{refused}
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %q\nwant %q", got, want)
			}
		})
	}
}
