package soql

import (
	"slices"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func convertedCurrencyOrg(t *testing.T) storage.OrgState {
	t.Helper()
	org := fo2OrgState(t)
	const accountID = "001000000000002"
	account := org.Objects["Account"]
	euroAccount := account.Records[accountID]
	euroAccount.Fields["AnnualRevenue"] = storage.DecimalValue("1200")
	euroAccount.Fields["CurrencyIsoCode"] = storage.StringValue("EUR")
	account.Records = map[storage.ID]storage.Record{accountID: euroAccount}
	org.Objects["Account"] = account
	org.Objects["CurrencyType"].Records["01L000000000002"] = storage.Record{
		ID: "01L000000000002", Object: "CurrencyType", Fields: map[string]storage.Value{
			"IsoCode": storage.StringValue("EUR"), "ConversionRate": storage.DecimalValue("1.2"),
			"IsActive": storage.BooleanValue(true),
		},
	}
	return org
}

func TestConvertedCurrencyEqualityWithIndex(t *testing.T) {
	for _, plan := range []string{"scan", "index", "saved ISO with null marker"} {
		t.Run(plan, func(t *testing.T) {
			org := convertedCurrencyOrg(t)
			if plan == "saved ISO with null marker" {
				records := org.Objects["Account"].Records
				row := records["001000000000002"]
				row.ExplicitNulls = map[string]bool{"CurrencyIsoCode": true}
				records[row.ID] = row
			}
			if plan == "index" {
				account := org.Objects["Account"]
				account.Definition.Indexes = append(account.Definition.Indexes, storage.IndexDefinition{
					Name: "Account.AnnualRevenue", Object: "Account", Fields: []string{"AnnualRevenue"},
				})
				org.Objects["Account"] = account
				storage.RebuildIndexes(&org)
				if ids, ok := storage.LookupIndex(org.Objects["Account"], "AnnualRevenue", storage.DecimalValue("1200")); !ok || len(ids) != 1 {
					t.Fatal("expected a populated AnnualRevenue index")
				}
			}
			got, err := ParseAndExecute(org, "SELECT Id FROM Account WHERE AnnualRevenue = USD1000")
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Records) != 1 || got.Records[0].ID != "001000000000002" {
				t.Fatalf("EUR 1200 must match USD 1000, got %v", got.Records)
			}
		})
	}
}

func TestCurrencyLiteralFieldOwner(t *testing.T) {
	org := convertedCurrencyOrg(t)
	for _, tc := range []struct {
		name, query string
		want        int
	}{
		{"direct", "SELECT Id FROM Account WHERE AnnualRevenue > USD1100", 0},
		{"qualified", "SELECT Id FROM Account WHERE Account.AnnualRevenue > USD1100", 0},
		{"parent control", "SELECT Id FROM Opportunity WHERE Account.AnnualRevenue > USD900", 1},
		{"parent", "SELECT Id FROM Opportunity WHERE Account.AnnualRevenue > USD1100", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseAndExecute(org, tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Records) != tc.want {
				t.Fatalf("EUR 1200 is USD 1000, want %d rows, got %v", tc.want, got.Records)
			}
		})
	}
}

func TestCurrencyLiteralIndexUsesResolvedFieldType(t *testing.T) {
	org := convertedCurrencyOrg(t)
	account := org.Objects["Account"]
	account.Definition.Fields["Amount__c"] = storage.Field{APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE"}
	account.Definition.Fields["pkg__Amount__c"] = storage.Field{APIName: "pkg__Amount__c", Type: storage.FieldDecimal, DisplayType: "CURRENCY"}
	account.Definition.Indexes = append(account.Definition.Indexes, storage.IndexDefinition{
		Name: "Account.Amount__c", Object: "Account", Fields: []string{"Amount__c"},
	})
	account.Records["001000000000002"].Fields["Amount__c"] = storage.DecimalValue("1000")
	org.Objects["Account"] = account
	storage.RebuildIndexes(&org)
	where := &Condition{Field: "Amount__c", Op: "=", Value: storage.DecimalValue("1000"), CurrencyISO: "USD"}
	if ids, ok := indexedCandidateIDs(org, org.Objects["Account"], where, false, nil); !ok || len(ids) != 1 {
		t.Fatal("the number field should use its raw index")
	}
	org.Namespace = "pkg"
	if _, ok := indexedCandidateIDs(org, org.Objects["Account"], where, false, nil); ok {
		t.Fatal("the namespaced currency field cannot use the raw index")
	}
}

func indexedTokenOrg(packaged storage.Field) storage.OrgState {
	org := storage.NewOrgState()
	org.Namespace = "pkg"
	org.Objects["Widget__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "Widget__c",
			Fields:  map[string]storage.Field{packaged.APIName: packaged},
			Indexes: []storage.IndexDefinition{{Name: "token", Fields: []string{"Token__c"}}},
		},
		Records: make(map[storage.ID]storage.Record),
	}
	return org
}

func TestIndexedPredicateWithNamespacedLookupCollision(t *testing.T) {
	const id, decoyID = "a00000000000001", "a00000000000002"
	org := indexedTokenOrg(storage.Field{APIName: "pkg__Token__c", Type: storage.FieldReference, ReferenceTo: []string{"Widget__c"}})
	object := org.Objects["Widget__c"]
	object.Definition.Fields["Token__c"] = storage.Field{APIName: "Token__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE"}
	for _, row := range []struct{ id, number, lookup string }{{id, "100", "USD100000000000"}, {decoyID, "100000000000", "USD200000000000"}} {
		object.Records[storage.ID(row.id)] = storage.Record{ID: storage.ID(row.id), Object: "Widget__c", Fields: map[string]storage.Value{
			"Token__c": storage.DecimalValue(row.number), "pkg__Token__c": storage.IDValue(storage.ID(row.lookup)),
		}}
	}
	storage.RebuildObjectIndexes(&org, "Widget__c")
	object = org.Objects["Widget__c"]
	if ids, ok := storage.LookupIndex(object, "Token__c", storage.DecimalValue("100000000000")); !ok || len(ids) != 1 || ids[0] != decoyID {
		t.Fatalf("numeric Token__c index should select only the decoy, got %v", ids)
	}

	for _, tc := range []struct {
		predicate string
		local     string
		packaged  []string
	}{
		{" = USD100000000000", decoyID, []string{id}},
		{" IN (USD100000000000)", decoyID, []string{id}},
		{" = USD100", id, nil},
	} {
		for _, field := range []string{"Token__c", "Widget__c.Token__c", "token__c", "widget__c.token__c"} {
			t.Run(field+tc.predicate, func(t *testing.T) {
				query, err := Parse("SELECT Id FROM Widget__c WHERE " + field + tc.predicate)
				if err != nil {
					t.Fatal(err)
				}
				for range 64 {
					if field == "Token__c" || field == "Widget__c.Token__c" {
						got, err := Execute(org, query)
						if err != nil {
							t.Fatal(err)
						}
						assertSelectPredicateIDs(t, got, tc.packaged)
						continue
					}
					scratch := &predicateScratch{}
					name := scratch.literalField(org, object.Definition, field).readers[object.Definition.APIName].name
					want := tc.packaged
					if name == "Token__c" {
						want = []string{tc.local}
					}
					if ids, ok := indexedCandidateIDs(org, object, query.Where, false, scratch); ok && (name != "Token__c" || len(ids) != 1 || string(ids[0]) != tc.local) {
						t.Fatalf("bound %s but used index candidates %v", name, ids)
					}
					for id, row := range object.Records {
						if matchesWithScratch(org, object.Definition, row, query.Where, ExecutionContext{}, scratch) != slices.Contains(want, string(id)) {
							t.Fatalf("bound %s: expected %v, mismatch on %s", name, want, id)
						}
					}
				}
			})
		}
	}
}

func TestCurrencyLiteralReadsNamespacedFormula(t *testing.T) {
	org := convertedCurrencyOrg(t)
	org.Namespace = "pkg"
	account := org.Objects["Account"]
	account.Definition.Fields["Score__c"] = storage.Field{Type: storage.FieldInteger}
	account.Definition.Fields["pkg__Score__c"] = storage.Field{Type: storage.FieldCalculated, Formula: "7", DisplayType: "DOUBLE"}
	account.Records["001000000000002"].Fields["Score__c"] = storage.IntegerValue(2)
	for literal, want := range map[string]int{"USD7": 1, "USD2": 0, "7": 1} {
		got, err := ParseAndExecute(org, "SELECT Id FROM Account WHERE foreign__Score__c = "+literal)
		if err != nil || got.Rows != want {
			t.Errorf("%s: got %d rows, %v; want %d", literal, got.Rows, err, want)
		}
	}
}

func TestLiteralBindingUsesResolvedLocationComponent(t *testing.T) {
	org := storage.NewOrgState()
	org.Namespace = "pkg"
	def := storage.ObjectDefinition{APIName: "Widget__c", Fields: map[string]storage.Field{
		"spot__c": {Type: storage.FieldLocation}, "pkg__spot__c": {Type: storage.FieldLocation},
	}}
	const token = "spot__LATITUDE__s"
	want, ok := storage.ResolveFieldName(def, org.Namespace, token)
	if !ok || want != "pkg__spot__Latitude__s" {
		t.Fatalf("shared resolver returned %q", want)
	}
	if got := (&predicateScratch{}).literalField(org, def, token).readers[def.APIName].name; got != want {
		t.Fatalf("literal bound %q, shared resolver returned %q", got, want)
	}
	const id = "a00000000000001"
	const local = "spot__Latitude__s"
	def.Indexes = []storage.IndexDefinition{{Name: local, Fields: []string{local}}}
	org.Objects[def.APIName] = storage.ObjectState{Definition: def, Records: map[storage.ID]storage.Record{
		id: {ID: id, Object: def.APIName, Fields: map[string]storage.Value{
			local: storage.DecimalValue("2"), want: storage.DecimalValue("7"),
		}},
	}}
	storage.RebuildObjectIndexes(&org, def.APIName)
	if ids, ok := storage.LookupIndex(org.Objects[def.APIName], token, storage.DecimalValue("2")); !ok || len(ids) != 1 || ids[0] != id {
		t.Fatalf("local latitude index returned %v, indexed %t", ids, ok)
	}
	for literal, rows := range map[string]int{"USD7": 1, "USD2": 0} {
		got, err := ParseAndExecute(org, "SELECT Id FROM Widget__c WHERE "+token+" = "+literal)
		if err != nil || got.Rows != rows {
			t.Errorf("%s: got %d rows, %v; want %d", literal, got.Rows, err, rows)
		}
	}
}

func TestQuotedPredicatesUseLegacyAliasIndex(t *testing.T) {
	org := indexedTokenOrg(storage.Field{APIName: "pkg__Token__c", Type: storage.FieldString})
	object := org.Objects["Widget__c"]
	for i := range 4000 {
		token := strconv.Itoa(i)
		id := storage.ID(token)
		object.Records[id] = storage.Record{ID: id, Object: "Widget__c", Fields: map[string]storage.Value{"Token__c": storage.StringValue(token)}}
	}
	storage.RebuildObjectIndexes(&org, "Widget__c")
	object = org.Objects["Widget__c"]
	for _, predicate := range []string{"Token__c = '1'", "Token__c IN ('1')"} {
		query, err := Parse("SELECT Id FROM Widget__c WHERE " + predicate)
		if err != nil {
			t.Fatal(err)
		}
		if ids, ok := indexedCandidateIDs(org, object, query.Where, false, nil); !ok || len(ids) != 1 || ids[0] != "1" {
			t.Errorf("%s: expected one legacy index candidate, got %v (indexed %v)", predicate, ids, ok)
		}
	}
}
