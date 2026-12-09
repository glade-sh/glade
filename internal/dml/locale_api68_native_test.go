package dml

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native controls: testdata/locale_sid_key/org.tsv:4 and the API 62/67
// acceptance controls in testdata/locale_sid_key/ORG-RUN.txt.
func TestNativeLocaleAPI68DMLControls(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "User"}
	storage.EnsureStandardObjectFields(&definition)
	field := definition.Fields["LocaleSidKey"]
	for _, row := range []struct {
		value string
		valid bool
	}{
		{"en_BR", true}, {"en_MX", true}, {"en_SA", true}, {"en-GB", false},
	} {
		t.Run(row.value, func(t *testing.T) {
			err := validateRestrictedPicklistField(&storage.Record{Object: "User"}, "LocaleSidKey", field, storage.StringValue(row.value))
			if (err == nil) != row.valid {
				t.Fatalf("locale %s valid=%v: %v", row.value, row.valid, err)
			}
		})
	}
}

// Replay the anonymous describe-and-edge and bulk update observations in locale_sid_key/org.tsv.
func TestNativeLocaleDMLByAPI(t *testing.T) {
	f, err := os.Open("testdata/locale_sid_key/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	if !scan.Scan() || scan.Text() != "source_api\troute\tobservation" {
		t.Fatal("invalid native locale header")
	}
	seen := map[string]bool{}
	for scan.Scan() {
		row := strings.SplitN(scan.Text(), "\t", 3)
		if len(row) != 3 || row[1] != "anonymous" || seen[row[0]] {
			t.Fatal("invalid native locale observation")
		}
		seen[row[0]] = true
		t.Run(row[0], func(t *testing.T) {
			var native struct {
				DML  [][]any
				Edge []struct {
					Value, Stored, Status, Message string
					Success                        bool
					Fields                         []string
				}
			}
			if err := json.Unmarshal([]byte(row[2]), &native); err != nil {
				t.Fatal(err)
			}
			if len(native.Edge) != 7 || len(native.DML) < 378 {
				t.Fatal("incomplete native update observations")
			}
			org := storage.NewOrgState()
			org.APIVersion = row[0]
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "User")
			engine := NewEngine(&org)
			update := func(value string) Result {
				t.Helper()
				result := engine.Update([]storage.Record{{ID: storage.DefaultUserID, Object: "User", Fields: map[string]storage.Value{"LocaleSidKey": storage.StringValue(value)}}})
				if len(result) != 1 {
					t.Fatalf("update %q returned %d results", value, len(result))
				}
				return result[0]
			}
			for _, control := range native.DML {
				if len(control) != 2 {
					t.Fatal("invalid native DML control")
				}
				value, hasValue := control[0].(string)
				accepted, hasOutcome := control[1].(bool)
				if !hasValue || !hasOutcome {
					t.Fatal("invalid native DML value or outcome")
				}
				if got := update(value); got.Success != accepted {
					t.Errorf("update %q returned %+v, native success=%t", value, got, accepted)
				}
			}
			for _, edge := range native.Edge {
				got := update(edge.Value)
				if got.Success != edge.Success || got.StatusCode != edge.Status || got.Error != edge.Message || !slices.Equal(got.Fields, edge.Fields) {
					t.Errorf("update %q returned success=%t, status=%q, error=%q, fields=%v; native %+v", edge.Value, got.Success, got.StatusCode, got.Error, got.Fields, edge)
				}
				if got.Success {
					stored := org.Objects["User"].Records[storage.DefaultUserID].Fields["LocaleSidKey"].String
					if stored != edge.Stored {
						t.Errorf("update %q stored %q, native %q", edge.Value, stored, edge.Stored)
					}
				}
			}
		})
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		if !seen[fmt.Sprintf("%d.0", major)] {
			t.Errorf("missing native update at API %d", major)
		}
	}
}
