package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// upsertRunServer has accounts and contacts with a text and a number key, and
// the given triggers.
func upsertRunServer(t *testing.T, triggers map[string]string) (*Server, *storage.OrgState) {
	t.Helper()
	s, org := numberFormServer(t, false)
	if triggers["Halve"] == "" {
		triggers["Halve"] = "trigger Halve on Account (after undelete) {}"
	}
	deployTriggers(t, &gatePageState{server: s}, "67.0", `{"testLevel":"NoTestRun"}`, triggers)
	return s, org
}

func putAccount(org *storage.OrgState, id storage.ID, fields map[string]storage.Value) {
	accounts := org.Objects["Account"]
	row, _ := storage.RecordForm(accounts.Definition, storage.Record{ID: id, Object: "Account", Fields: fields})
	accounts.PutRecord(id, row)
	org.Objects["Account"] = accounts
	storage.RebuildObjectIndexes(org, "Account")
}

const markAccounts = `trigger Mark on Account (before insert, before update) {
	for (Account a : Trigger.new) a.Description = Trigger.isInsert ? 'insert' : 'update';
}`

// Two records have the key. The upsert names neither of them and adds none.
func TestTriggeredUpsertOfAmbiguousKey(t *testing.T) {
	text, number := storage.StringValue, storage.DecimalValue
	for _, tc := range []struct {
		field, sent   string
		first, second storage.Value
	}{
		{"Text__c", " K ", text("K"), text("K")},
		{"Num__c", "7", number("7"), number("7.0")},
		{"Num__c", "7.00", storage.IntegerValue(7), text("7")},
	} {
		s, org := upsertRunServer(t, map[string]string{"Mark": markAccounts})
		putAccount(org, "001000000000901", map[string]storage.Value{"Name": text("One"), tc.field: tc.first})
		putAccount(org, "001000000000902", map[string]storage.Value{"Name": text("Two"), tc.field: tc.second})
		got := bulkRows(s, "upsert", "Account", tc.field, []string{"Name", tc.field}, []string{"Changed", tc.sent}, []string{"Other", "99"})
		if !strings.HasPrefix(got, "[false false DUPLICATE_EXTERNAL_ID ") || !strings.HasSuffix(got, "[true true  ]") {
			t.Errorf("%s %q: %s", tc.field, tc.sent, got)
		}
		if names := accountNames(org); !slices.Equal(names, []string{"One", "Other", "Two"}) {
			t.Errorf("%s %q left %q", tc.field, tc.sent, names)
		}
	}
}

// The trigger of a later object runs, also when the first save needs none. Records of two
// objects can have the same key.
func TestTriggeredUpsertOfTwoObjects(t *testing.T) {
	s, org := upsertRunServer(t, map[string]string{
		"MarkContact": `trigger MarkContact on Contact (before insert) { for (Contact c : Trigger.new) c.Description = 'ran'; }`})
	row := func(object, field, name string) string {
		return `<urn:sObjects xsi:type="sf:` + object + `"><sf:type>` + object + `</sf:type><sf:Text__c>k</sf:Text__c><sf:` + field + `>` + name + `</sf:` + field + `></urn:sObjects>`
	}
	w := partnerSOAPPost(s, partnerSOAPEnvelope(`<urn:upsert><urn:externalIDFieldName>Text__c</urn:externalIDFieldName>`+row("Account", "Name", "B")+row("Contact", "LastName", "C")+`</urn:upsert>`))
	if account := onlyAccount(t, org, w.Body.String()); account.Fields["Name"].String != "B" {
		t.Errorf("account %+v", account.Fields)
	}
	for _, contact := range org.Objects["Contact"].Records {
		if contact.Fields["Description"].String != "ran" {
			t.Errorf("no trigger ran for the contact: %s", w.Body)
		}
	}
	if len(org.Objects["Contact"].Records) != 1 {
		t.Errorf("no contact: %s", w.Body)
	}
}

// Row 201 is matched after the triggers of the first 200 rows moved its key.
func TestTriggeredUpsertMatchesAfterEachBatch(t *testing.T) {
	s, org := upsertRunServer(t, map[string]string{
		"Move": `trigger Move on Account (after insert) {
			for (Account a : Trigger.new) if (a.get('Text__c') == 'k0') {
				Account old = new Account(Id = '001000000000901');
				old.put('Text__c', 'Z');
				update old;
			}
		}`})
	putAccount(org, "001000000000901", map[string]storage.Value{"Name": storage.StringValue("Old"), "Text__c": storage.StringValue("K")})
	rows := [][]string{{"Name", "Text__c"}}
	for i := range 200 {
		rows = append(rows, []string{"New", fmt.Sprintf("k%d", i)})
	}
	rows = append(rows, []string{"Last", "K"})
	got := bulkRows(s, "upsert", "Account", "Text__c", rows...)
	if strings.Count(got, "[true true  ]") != 201 {
		t.Errorf("results: %.300s", got)
	}
	_, old, _ := storage.LookupRecordByID(org.Objects["Account"].Records, "001000000000901")
	if old.Fields["Text__c"].String != "Z" || old.Fields["Name"].String != "Old" || len(org.Objects["Account"].Records) != 202 {
		t.Errorf("%d accounts, the old one is %+v", len(org.Objects["Account"].Records), old.Fields)
	}
}

// Rows with an Id are updates. Their keys are values like others: they can be
// cleared, and equal ones do not split the save.
func TestTriggeredUpsertByID(t *testing.T) {
	s, org := upsertRunServer(t, map[string]string{
		"Count": `trigger Count on Account (after update) { insert new Contact(LastName = String.valueOf(Trigger.size)); }`})
	rows := [][]string{{"Id", "Name", "Text__c"}}
	for i := range 150 {
		id := storage.ID(fmt.Sprintf("001000000000%03d", i+100))
		putAccount(org, id, map[string]storage.Value{"Name": storage.StringValue("Old"), "Text__c": storage.StringValue(fmt.Sprint("k", i))})
		rows = append(rows, []string{string(id), "Changed", "same"})
	}
	rows[1][2] = "#N/A"
	if got := bulkRows(s, "upsert", "Account", "Text__c", rows...); strings.Count(got, "[true false  ]") != 150 {
		t.Errorf("results: %.300s", got)
	}
	for id, row := range org.Objects["Account"].Records {
		want := "same"
		if string(id) == rows[1][0] {
			want = ""
		}
		if row.Fields["Name"].String != "Changed" || row.Fields["Text__c"].String != want {
			t.Errorf("%s is %+v", id, row.Fields)
		}
	}
	if len(org.Objects["Contact"].Records) != 1 {
		t.Errorf("the trigger ran %d times", len(org.Objects["Contact"].Records))
	}
}

// Each row of a refused request has its own error.
func TestTriggeredUpsertAllOrNoneErrors(t *testing.T) {
	s, org := upsertRunServer(t, map[string]string{"Mark": markAccounts})
	const typed = `{"attributes":{"type":"Account"},`
	got := sendAccount(s, "PATCH", "composite/sobjects/Account/Text__c", `{"allOrNone":true,"records":[`+typed+`"Text__c":"n"},`+typed+`"Text__c":"m"},`+typed+`"Text__c":"good","Name":"Good"}]}`)
	if strings.Count(got, "REQUIRED_FIELD_MISSING") != 2 || strings.Count(got, "ALL_OR_NONE_OPERATION_ROLLED_BACK") != 1 || strings.Contains(got, `"success":true`) {
		t.Errorf("answer: %s", got)
	}
	if n := len(org.Objects["Account"].Records); n != 0 {
		t.Errorf("%d accounts were saved", n)
	}
}

// A float cannot hold these numbers. Each is a key of its own.
func TestLongNumberKeys(t *testing.T) {
	for _, triggers := range []bool{false, true} {
		s, org := upsertRunServer(t, map[string]string{"Mark": markAccounts})
		if !triggers {
			s.runtime = nil
		}
		// The field has room for 16 digits before the point.
		accounts := org.Objects["Account"]
		accounts.Definition = accounts.Definition.Clone()
		long := accounts.Definition.Fields["Num__c"]
		long.Precision = 18
		accounts.Definition.Fields["Num__c"] = long
		org.Objects["Account"] = accounts
		for _, number := range []string{"9007199254740992", "9007199254740993", "1234567890123456.71", "1234567890123456.72"} {
			for range 2 {
				sendAccount(s, "PATCH", "composite/sobjects/Account/Num__c", `{"records":[{"attributes":{"type":"Account"},"Name":"`+number+`","Num__c":`+number+`}]}`)
			}
		}
		if len(org.Objects["Account"].Records) != 4 {
			t.Errorf("triggers=%t: %d accounts", triggers, len(org.Objects["Account"].Records))
		}
		for _, row := range org.Objects["Account"].Records {
			if row.Fields["Num__c"].Decimal != row.Fields["Name"].String {
				t.Errorf("triggers=%t: %s is stored as %+v", triggers, row.Fields["Name"].String, row.Fields["Num__c"])
			}
		}
	}
}

// A project with a namespace can name its fields without it. The save takes the
// new value and the null.
func TestTriggeredUpdateOfShortFieldName(t *testing.T) {
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	writeServerTestFile(t, root+"/sfdx-project.json", `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0","namespace":"acme"}`)
	org := testOrg()
	org.Namespace = "acme"
	account := org.Objects["Account"]
	account.Definition = account.Definition.Clone()
	account.Definition.Fields["acme__Size__c"] = storage.Field{APIName: "acme__Size__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE", Precision: 12, Scale: 2, ScaleSpecified: true, ExternalID: true}
	account.PutRecord("001000000000901", storage.Record{ID: "001000000000901", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("A"), "acme__Size__c": storage.DecimalValue("5")}})
	org.Objects["Account"] = account
	s := deployServer(t, root, &org, nil).server
	deployTriggers(t, &gatePageState{server: s}, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{"See": "trigger See on Account (before update) { System.debug(Trigger.size); }"})
	size := func(want string, null bool, answer string) {
		t.Helper()
		row := onlyAccount(t, &org, answer)
		if row.Fields["acme__Size__c"].Decimal != want || row.HasExplicitNull("acme__Size__c") != null {
			t.Errorf("size %+v, want %q null=%t: %s", row.Fields["acme__Size__c"], want, null, answer)
		}
	}
	size("7", false, sendAccount(s, "PATCH", "sobjects/Account/001000000000901", `{"Size__c":7}`))
	size("7.0", false, sendAccount(s, "PATCH", "composite/sobjects/Account/Size__c", `{"records":[{"attributes":{"type":"Account"},"Name":"B","Size__c":"7.0"}]}`))
	size("", true, sendAccount(s, "PATCH", "sobjects/Account/001000000000901", `{"Size__c":null}`))
}
