package soql

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native rows for a currency literal whose ISO code has no CurrencyType
// rate in the org (fo2-rate-obs, captured at 62.0): the literal rejects
// with the same QueryException from a root WHERE and from a
// child-relationship subquery WHERE; the valid-rate controls return their
// rows. The capture settles that a subquery is not a silent no-match.
const currencyMissingRateDir = "../apextest/testdata/conformance/soql_currency_missing_rate/"

var fo2ProbePattern = regexp.MustCompile(`FO2_OBS\|probe=([A-Za-z]+)\|([^;]+);?`)

func fo2OrgState(t *testing.T) storage.OrgState {
	t.Helper()
	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	account.Fields = copyFields(account.Fields)
	account.Fields["CurrencyIsoCode"] = storage.Field{APIName: "CurrencyIsoCode", Type: storage.FieldString}
	opportunity, ok := storage.StandardObjectDefinition("Opportunity")
	if !ok {
		t.Fatal("missing Opportunity")
	}
	opportunity.Fields = copyFields(opportunity.Fields)
	opportunity.Fields["CurrencyIsoCode"] = storage.Field{APIName: "CurrencyIsoCode", Type: storage.FieldString}
	usd := func(id, name string) storage.Record {
		return storage.Record{ID: storage.ID(id), Object: "Account", Fields: map[string]storage.Value{
			"Name":            storage.StringValue(name),
			"CurrencyIsoCode": storage.StringValue("USD"),
			"AnnualRevenue":   storage.DecimalValue("6000"),
		}}
	}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": usd("001000000000001", "fo2-root"),
		"001000000000002": usd("001000000000002", "fo2-sub"),
		"001000000000003": usd("001000000000003", "fo2-root-gbp"),
		"001000000000004": usd("001000000000004", "fo2-sub-gbp"),
	}}
	org.Objects["Opportunity"] = storage.ObjectState{Definition: opportunity, Records: map[storage.ID]storage.Record{
		"006000000000001": {ID: "006000000000001", Object: "Opportunity", Fields: map[string]storage.Value{
			"Name":            storage.StringValue("fo2-sub-opp"),
			"Amount":          storage.DecimalValue("4500"),
			"CurrencyIsoCode": storage.StringValue("USD"),
			"AccountId":       storage.IDValue("001000000000002"),
		}},
		"006000000000002": {ID: "006000000000002", Object: "Opportunity", Fields: map[string]storage.Value{
			"Name":            storage.StringValue("fo2-sub-gbp-opp"),
			"Amount":          storage.DecimalValue("4500"),
			"CurrencyIsoCode": storage.StringValue("USD"),
			"AccountId":       storage.IDValue("001000000000004"),
		}},
	}}
	// The captured org seeds USD as its only active currency (rate 1,
	// corporate); GBP has no CurrencyType row.
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
				"IsoCode":        storage.StringValue("USD"),
				"ConversionRate": storage.DecimalValue("1"),
				"IsCorporate":    storage.BooleanValue(true),
				"IsActive":       storage.BooleanValue(true),
			}},
		},
	}
	return org
}

// fo2NativeOutcomes reads the captured row and returns each probe's
// observation keyed by probe name.
func fo2NativeOutcomes(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(currencyMissingRateDir + "org.tsv")
	if err != nil {
		t.Fatalf("read org.tsv: %v", err)
	}
	outcomes := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n")[1:] {
		columns := strings.Split(line, "\t")
		if len(columns) < 6 || columns[0] != "fo2-rate-obs" {
			continue
		}
		for _, match := range fo2ProbePattern.FindAllStringSubmatch(columns[5], -1) {
			outcomes[match[1]] = match[2]
		}
	}
	if len(outcomes) != 4 {
		t.Fatalf("org.tsv carried %d probe outcomes, want the 4 captured probes: %v", len(outcomes), outcomes)
	}
	return outcomes
}

func TestCurrencyMissingRateNativeConformance(t *testing.T) {
	org := fo2OrgState(t)
	probes := []struct {
		name  string
		query string
	}{
		{"rootUsdControl", "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name = 'fo2-root' AND AnnualRevenue > USD1000"},
		{"rootGbpUnknown", "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name = 'fo2-root-gbp' AND AnnualRevenue > GBP1000"},
		{"subUsdControl", "SELECT (SELECT Amount FROM Opportunities WHERE Amount > USD1000) FROM Account WHERE Name = 'fo2-sub'"},
		{"subGbpUnknown", "SELECT (SELECT Amount FROM Opportunities WHERE Amount > GBP1000) FROM Account WHERE Name = 'fo2-sub-gbp'"},
	}
	native := fo2NativeOutcomes(t)
	for _, probe := range probes {
		want := native[probe.name]
		t.Run(probe.name, func(t *testing.T) {
			switch {
			case strings.HasPrefix(want, "EXCEPTION:"):
				// Native: EXCEPTION:System.QueryException: java.text.ParseException:
				// Invalid or unsupported currency: GBP — the soql layer carries the
				// QueryException message; the vm maps QueryError to System.QueryException.
				message := strings.TrimPrefix(want, "EXCEPTION:System.QueryException: ")
				result, err := ParseAndExecute(org, probe.query)
				if err == nil {
					t.Fatalf("query %q returned %d rows; native rejects with %q", probe.query, result.Rows, message)
				}
				queryErr, ok := err.(*QueryError)
				if !ok {
					t.Fatalf("query %q failed with %T (%v), want *QueryError", probe.query, err, err)
				}
				if queryErr.Message != message {
					t.Fatalf("query %q message = %q, native = %q", probe.query, queryErr.Message, message)
				}
			case strings.HasPrefix(want, "ROWS="):
				body := strings.TrimSuffix(strings.TrimPrefix(want, "ROWS="), "]")
				rowsText, listPart, _ := strings.Cut(body, "[")
				var wantRows int
				if err := parseFo2Count(rowsText, &wantRows); err != nil {
					t.Fatalf("native outcome %q: %v", want, err)
				}
				result, err := ParseAndExecute(org, probe.query)
				if err != nil {
					t.Fatalf("query %q failed: %v", probe.query, err)
				}
				if result.Rows != wantRows {
					t.Fatalf("query %q returned %d rows, native returned %d", probe.query, result.Rows, wantRows)
				}
				var wantTriplets []string
				if listPart != "" {
					wantTriplets = strings.Split(listPart, ",")
				}
				var gotTriplets []string
				for _, record := range result.Records {
					name, iso, amount := "?", "?", "?"
					if value, ok := record.Fields["Name"]; ok {
						name = value.String
					}
					if value, ok := record.Fields["CurrencyIsoCode"]; ok {
						iso = value.String
					}
					if value, ok := record.Fields["AnnualRevenue"]; ok {
						amount = value.Decimal
					}
					gotTriplets = append(gotTriplets, name+":"+iso+":"+amount)
				}
				if !reflect.DeepEqual(gotTriplets, wantTriplets) {
					t.Fatalf("query %q rows = %v, native = %v", probe.query, gotTriplets, wantTriplets)
				}
			case strings.HasPrefix(want, "PARENTS="):
				var wantParents, wantInner int
				if err := parseFo2Pair(want, &wantParents, &wantInner); err != nil {
					t.Fatalf("native outcome %q: %v", want, err)
				}
				result, err := ParseAndExecute(org, probe.query)
				if err != nil {
					t.Fatalf("query %q failed: %v", probe.query, err)
				}
				if len(result.Records) != wantParents {
					t.Fatalf("query %q returned %d parents, native returned %d", probe.query, len(result.Records), wantParents)
				}
				inner := 0
				if len(result.Records) == 1 {
					inner = len(result.Records[0].Children["Opportunities"])
				}
				if inner != wantInner {
					t.Fatalf("query %q returned %d inner rows, native returned %d", probe.query, inner, wantInner)
				}
			default:
				t.Fatalf("unrecognized native outcome %q", want)
			}
		})
	}
}

func parseFo2Count(text string, out *int) error {
	value := 0
	for _, r := range strings.TrimSpace(text) {
		if r < '0' || r > '9' {
			return &QueryError{Message: text}
		}
		value = value*10 + int(r-'0')
	}
	*out = value
	return nil
}

func parseFo2Pair(text string, parents, inner *int) error {
	parts := strings.Split(text, "|INNER_ROWS=")
	if len(parts) != 2 {
		return &QueryError{Message: text}
	}
	if err := parseFo2Count(strings.TrimPrefix(parts[0], "PARENTS="), parents); err != nil {
		return err
	}
	return parseFo2Count(parts[1], inner)
}
