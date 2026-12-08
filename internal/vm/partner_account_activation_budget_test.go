package vm

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestBulkPartnerAccountActivationBudget(t *testing.T) {
	const rows = 10000
	const partner, profile, license = "005000000000001", "00e000000000001", "100000000000001"
	org := storage.NewOrgState()
	org.Features = []string{"Communities"}
	for _, object := range []string{"Account", "Contact", "User", "Profile", "UserLicense"} {
		storage.EnsureStandardObject(&org, object)
	}
	users, profiles, licenses := org.Objects["User"], org.Objects["Profile"], org.Objects["UserLicense"]
	users.PutRecord(partner, storage.Record{ID: partner, Object: "User", Fields: map[string]storage.Value{
		"ProfileId": storage.IDValue(profile),
	}})
	profiles.PutRecord(profile, storage.Record{ID: profile, Object: "Profile", Fields: map[string]storage.Value{
		"UserLicenseId": storage.IDValue(license),
	}})
	licenses.PutRecord(license, storage.Record{ID: license, Object: "UserLicense", Fields: map[string]storage.Value{
		"LicenseDefinitionKey": storage.StringValue("PID_Partner_Community"),
	}})
	org.Objects["User"], org.Objects["Profile"], org.Objects["UserLicense"] = users, profiles, licenses
	accounts, contacts := org.Objects["Account"], org.Objects["Contact"]
	updates := make([]Value, rows)
	for i := range updates {
		id := storage.ID(fmt.Sprintf("001%012dAAA", i+1))
		accounts.PutRecord(id, storage.Record{ID: id, Object: "Account"})
		updates[i] = Object("Account")
		updates[i].Fields["Id"] = String(string(id))
		updates[i].Fields["IsPartner"] = Bool(true)

		// Only the final Account has a matching Contact. An all-or-none
		// update reports that failure before the DML engine changes any row.
		parentID := "001999999999999"
		if i == rows-1 {
			parentID = string(id[:15])
		}
		contactID := storage.ID(fmt.Sprintf("003%012d", i+1))
		contacts.PutRecord(contactID, storage.Record{
			ID: contactID, Object: "Contact", System: storage.SystemFields{OwnerID: partner},
			Fields: map[string]storage.Value{"AccountId": storage.IDValue(storage.ID(parentID))},
		})
	}
	org.Objects["Account"], org.Objects["Contact"] = accounts, contacts
	machine := New(nil)
	machine.SetOrg(&org)

	start := time.Now()
	results, err := machine.applyDML("update", List(updates...), true, "", dml.Options{}, &Result{})
	if err != nil || len(results) != rows || results[rows-1].StatusCode != "UNKNOWN_EXCEPTION" {
		t.Fatalf("activation results = %d, error = %v, want the final activation denied", len(results), err)
	}
	for i := range rows - 1 {
		if results[i].Error != "" {
			t.Fatalf("activation %d unexpectedly failed: %s", i, results[i].Error)
		}
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("%d activations over %d Contacts took %s, budget 1s", rows, rows, elapsed)
	}

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		machine.SetContext(ctx)
		_, err := machine.applyDML("update", List(updates[rows-1]), true, "", dml.Options{}, &Result{})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("activation error = %v, want %v", err, context.Canceled)
		}
	})
}
