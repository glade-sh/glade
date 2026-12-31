package server

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The type that a REST query gives a parent, and its answer to a lookup without
// a relationship name.
//
// NATIVE lookup_parent_types/org.tsv rest Case.user, Lead.user, Opportunity.Contact 50.0, 62.0, 67.0, 68.0
func TestRESTLookupParentTypesNative(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/lookup_parent_types/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	s := deployRunTestServer(t)
	insert := func(object string, fields map[string]any) string {
		t.Helper()
		answer := s.send("POST", gateBase("62.0")+"sobjects/"+object, gateJSON(t, fields), nil)
		var created struct{ ID string }
		if answer.code != 201 || json.Unmarshal(answer.raw, &created) != nil {
			t.Fatalf("%s: HTTP %d %s", object, answer.code, answer.raw)
		}
		return created.ID
	}
	account := insert("Account", map[string]any{"Name": "seed a"})
	contact := insert("Contact", map[string]any{"LastName": "seed c", "AccountId": account})
	insert("Case", map[string]any{"Subject": "seed user", "ContactId": contact, "AccountId": account})
	insert("Lead", map[string]any{"LastName": "seed user", "Company": "x", "Status": "Open - Not Contacted"})
	queries := map[string]string{
		"rest Case.user":           "SELECT+Contact.Name,Account.Name,Owner.Name+FROM+Case",
		"rest Lead.user":           "SELECT+Owner.Name+FROM+Lead",
		"rest Opportunity.Contact": "SELECT+Contact.Name,+Account.Name,+Owner.Name+FROM+Opportunity",
	}
	types := func(raw string) map[string]any {
		var body struct{ Records []map[string]any }
		if err := json.Unmarshal([]byte(raw), &body); err != nil || len(body.Records) != 1 {
			t.Fatalf("%v in %s", err, raw)
		}
		found := map[string]any{}
		for name, value := range body.Records[0] {
			if parent, ok := value.(map[string]any); ok && name != "attributes" {
				found[name] = parent["attributes"].(map[string]any)["type"]
			}
		}
		return found
	}
	asked := 0
	for line := range strings.Lines(string(data)) {
		row := strings.Split(strings.TrimRight(line, "\n"), "\t")
		query, ok := queries[row[0]]
		if !ok {
			continue
		}
		asked++
		answer := s.send("GET", gateBase(row[1])+"query?q="+query, nil, nil)
		native := row[6]
		if refusal, refused := strings.CutPrefix(native, "400 "); refused {
			var want, got []salesforceError
			if json.Unmarshal([]byte(strings.ReplaceAll(refusal, `\\`, `\`)), &want) != nil || json.Unmarshal(answer.raw, &got) != nil || len(want) != 1 || len(got) != 1 {
				t.Fatalf("%s %s: %s", row[0], row[1], answer.raw)
			}
			if answer.code != 400 || got[0].ErrorCode != want[0].ErrorCode || got[0].Message != want[0].Message {
				t.Errorf("%s %s: HTTP %d\n%+v\nwant\n%+v", row[0], row[1], answer.code, got[0], want[0])
			}
			continue
		}
		want, got := types(strings.TrimPrefix(native, "200 ")), types(string(answer.raw))
		for name, kind := range want {
			if got[name] != kind {
				t.Errorf("%s %s: %s is %v, want %v", row[0], row[1], name, got[name], kind)
			}
		}
	}
	if asked != 24 {
		t.Errorf("%d rows were asked", asked)
	}
}
