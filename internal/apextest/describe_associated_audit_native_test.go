package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE describe_associated_audit/org.tsv. The associate entity type
// distinguishes history tables from ordinary objects such as ActivityHistory.
func TestDescribeAssociatedAuditNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/describe_associated_audit"
	body, err := os.ReadFile(filepath.Join(dir, "read.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readObservationTable(t, filepath.Join(dir, "org.tsv"))
	names := []string{"account", "accountfeed", "accounthistory", "accountshare", "activityhistory", "casefeed", "casehistory", "caseshare", "contact", "contactfeed", "contacthistory", "contactshare"}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				observed := map[string]string{}
				for _, row := range rows {
					if row[1] != route || !slices.Contains(strings.Fields(row[0]), api) {
						continue
					}
					name, mask := row[2], row[3]
					observed[name] = mask
					identity, ok := storage.StandardObjectDescribeIdentityFor(name)
					if !ok || len(mask) != 6 {
						t.Fatalf("invalid audit observation %q", row)
					}
					// Check the rule over all associated objects, including those outside the replay sample.
					switch identity.AssociateEntityType {
					case "History":
						if mask[3:] != "nnn" {
							t.Errorf("%s: %s", name, mask)
						}
					case "Share":
						if mask[1:3] != "nn" || mask[5:] != "n" {
							t.Errorf("%s: %s", name, mask)
						}
					case "Feed":
						if mask[3] != 'n' {
							t.Errorf("%s: %s", name, mask)
						}
					}
				}
				msg := describeObservation(t, api, route, string(body))
				_, answer, ok := strings.Cut(msg, "AUDIT|0|")
				if !ok || !strings.HasSuffix(answer, "|END") {
					t.Fatal(msg)
				}
				got := strings.Split(strings.TrimSuffix(answer, "|END"), ",")
				if len(got) != len(names) {
					t.Fatal(msg)
				}
				for i, name := range names {
					if got[i] != observed[name] {
						t.Errorf("%s audit fields %s, want %s", name, got[i], observed[name])
					}
				}
			})
		}
	}
}
