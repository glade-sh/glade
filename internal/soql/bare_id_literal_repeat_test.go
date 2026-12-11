package soql

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// A spelling repeated in an IN or NOT IN list is resolved once, when the
// condition is parsed. The ID reading of the list never outgrows the list,
// and neither the index path nor a per-row scan rebuilds it.
func TestRepeatedBareIDLiteralListResolvesOnce(t *testing.T) {
	const repeats = 2000
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	object := org.Objects["Account"]
	object.Records = map[storage.ID]storage.Record{
		"USD100000000000": {ID: "USD100000000000", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("spelled")}},
		"EUR100000000000": {ID: "EUR100000000000", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("sibling")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("other")}},
	}
	org.Objects["Account"] = object
	list := strings.TrimSuffix(strings.Repeat("USD100000000000, EUR100000000000, ", repeats/2), ", ")

	for _, tc := range []struct {
		op   string
		rows int
	}{{"IN", 2}, {"NOT IN", 1}} {
		t.Run(tc.op, func(t *testing.T) {
			query, err := Parse("SELECT Name FROM Account WHERE Id " + tc.op + " (" + list + ")")
			if err != nil {
				t.Fatal(err)
			}
			where := query.Where
			if len(where.Values) != repeats {
				t.Fatalf("parsed %d list values, want %d", len(where.Values), repeats)
			}
			scratch := &predicateScratch{}
			guarded, _ := scratch.bindLiteral(org, object.Definition, where)
			if guarded == where {
				t.Fatal("guard did not apply to an Id comparison")
			}
			// The base read 2000 amounts; the quadratic guard read
			// 2000 * 2000 IDs. Two distinct spellings need two IDs.
			if len(guarded.Values) > repeats {
				t.Fatalf("guarded list holds %d values for a %d-item list", len(guarded.Values), repeats)
			}
			if len(guarded.Values) != 2 {
				t.Fatalf("guarded list holds %d values, want the 2 distinct IDs", len(guarded.Values))
			}
			// Each evaluation reuses the parse-time list: one small copy of
			// the condition, never a rebuilt slice.
			allocs := testing.AllocsPerRun(50, func() {
				if guarded, _ := scratch.bindLiteral(org, object.Definition, where); guarded == where {
					t.Fatal("guard did not apply")
				}
			})
			if allocs > 4 {
				t.Fatalf("guard allocates %.0f times per evaluation; the list must be resolved before scanning", allocs)
			}
			result, err := ParseAndExecute(org, "SELECT Name FROM Account WHERE Id "+tc.op+" ("+list+")")
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Records) != tc.rows {
				t.Fatalf("got %d rows, want %d", len(result.Records), tc.rows)
			}
		})
	}
}

// Sibling spellings of one amount stay linear too: every list item shares the
// amount, and each distinct ID is read exactly once.
func TestBareIDLiteralListWithSharedAmountStaysLinear(t *testing.T) {
	tokens := make([]string, 0, 26*26)
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			tokens = append(tokens, "A"+string(a)+string(b)+"100000000000")
		}
	}
	query, err := Parse("SELECT Name FROM Account WHERE Id IN (" + strings.Join(tokens, ", ") + ")")
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	scratch := &predicateScratch{}
	guarded, _ := scratch.bindLiteral(org, org.Objects["Account"].Definition, query.Where)
	if guarded == query.Where {
		t.Fatal("guard did not apply to an Id comparison")
	}
	if len(guarded.Values) != len(tokens) {
		t.Fatalf("guarded list holds %d values for %d distinct spellings", len(guarded.Values), len(tokens))
	}
}

func TestBareIDLiteralListUsesReplacementOperands(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	object := org.Objects["Account"]
	const original, replacement = storage.ID("USD100000000000"), storage.ID("001000000000002")
	for _, id := range []storage.ID{original, replacement} {
		object.Records[id] = storage.Record{ID: id, Object: "Account"}
	}
	org.Objects["Account"] = object

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, op := range []string{"IN", "NOT IN"} {
		want, originalWant := replacement, original
		if op == "NOT IN" {
			want, originalWant = original, replacement
		}
		for _, suffix := range []string{"", " AND Id != null", " OR Id = null"} {
			t.Run(op+suffix, func(t *testing.T) {
				raw := "SELECT Id FROM Account WHERE Id " + op + " (USD100000000000)" + suffix
				parse := func() Query {
					t.Helper()
					query, err := ParseAt(raw, now)
					if err != nil {
						t.Fatal(err)
					}
					return query
				}
				check := func(query Query, want storage.ID) {
					t.Helper()
					result, err := Execute(org, query)
					if err != nil {
						t.Fatal(err)
					}
					if len(result.Records) != 1 || result.Records[0].ID != want {
						t.Errorf("matched %v, want [%s]", result.Records, want)
					}
				}
				check(parse(), originalWant)
				query := parse()
				predicate := query.Where
				if len(predicate.And) != 0 {
					predicate = &predicate.And[0]
				} else if len(predicate.Or) != 0 {
					predicate = &predicate.Or[0]
				}
				predicate.Values = []storage.Value{storage.IDValue(replacement)}
				check(query, want)
				check(parse(), originalWant)
			})
		}
	}
}

func TestBareIDLengthCurrencyLiteralInSemiAndAntiJoin(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	storage.ApplyOrgShape(&org, []string{"MultiCurrency"})
	accounts, contacts := org.Objects["Account"], org.Objects["Contact"]
	for i, revenue := range []string{"100000000001", "99999999999"} {
		accountID, contactID := storage.ID(fmt.Sprintf("001%012d", i+1)), storage.ID(fmt.Sprintf("003%012d", i+1))
		accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{
			"AnnualRevenue": storage.DecimalValue(revenue),
		}})
		contacts.PutRecord(contactID, storage.Record{ID: contactID, Object: "Contact", Fields: map[string]storage.Value{
			"AccountId": storage.IDValue(accountID),
		}})
	}
	org.Objects["Account"], org.Objects["Contact"] = accounts, contacts
	for i, op := range []string{"IN", "NOT IN"} {
		t.Run(op, func(t *testing.T) {
			query := "SELECT Id FROM Contact WHERE AccountId " + op + " (SELECT Id FROM Account WHERE AnnualRevenue >= USD100000000000)"
			result, err := ParseAndExecute(org, query)
			if err != nil {
				t.Fatal(err)
			}
			want := storage.ID(fmt.Sprintf("003%012d", i+1))
			if result.Rows != 1 || result.Records[0].ID != want {
				t.Fatalf("got %v, want contact %s", result.Records, want)
			}
		})
	}
}
