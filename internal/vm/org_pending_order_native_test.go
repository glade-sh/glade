package vm

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Native uncatchable count results: org_commerce_exceptions/org.tsv.
func TestPendingOrderSummaryCountNativeFailure(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{"OrderManagement"})
			storage.EnsureStandardObject(&org, "PendingOrderSummary")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: api}
			machine.dynamicSOQLBindRoute = "Database.countQuery"
			_, err := machine.executeSOQL("SELECT COUNT() FROM PendingOrderSummary", &Result{})
			var runtimeErr *RuntimeError
			if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.UnexpectedException" || runtimeErr.Message != "COUNT() query could not be processed" {
				t.Fatalf("unexpected count result: %v", err)
			}
		})
	}
}

// org_commerce_b2b/raw-exceptions.jsonl: both APIs and both routes terminate.
func TestPendingOrderSummaryB2BCountNativeFailure(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		org := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&org, []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
		storage.EnsureStandardObject(&org, "PendingOrderSummary")
		machine := New(nil)
		machine.SetOrg(&org)
		machine.currentMethod = Method{APIVersion: api}
		machine.dynamicSOQLBindRoute = "Database.countQuery"
		_, err := machine.executeSOQL("SELECT COUNT() FROM PendingOrderSummary", &Result{})
		var native *RuntimeError
		if !errors.As(err, &native) || native.Type != "System.UnexpectedException" {
			t.Errorf("API %s: %v", api, err)
		}
	}
}

// Exercise both registration paths and warm global describe across the
// boundaries recorded in org_commerce_exceptions/org.tsv.
func TestOrderManagementHistoricalObjectAvailability(t *testing.T) {
	for _, shape := range []struct {
		name     string
		features []string
	}{
		{"feature-only", []string{"OrderManagement"}},
		{"enabled", []string{"OrderManagement", "OrderManagementEnabled"}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, shape.features)
			for _, name := range []string{"PendingOrderSummary", "UserLocationAssignment"} {
				storage.EnsureStandardObject(&org, name)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			for _, tc := range []struct {
				api          string
				pendingOrder bool
				userLocation bool
			}{
				{"57.0", true, shape.name == "enabled"},
				{"50.0", false, false},
				{"55.0", true, false},
				{"54.0", false, false},
				{"56.0", true, false},
				{"57.0", true, shape.name == "enabled"},
			} {
				machine.currentMethod = Method{APIVersion: tc.api}
				for name, want := range map[string]bool{
					"PendingOrderSummary":    tc.pendingOrder,
					"UserLocationAssignment": tc.userLocation,
				} {
					_, described := machine.schemaGlobalDescribe().Coll.GetMap()[mapKey(String(strings.ToLower(name)))]
					typed := machine.typeForName("", "Schema."+name, false).Kind != ValueNull
					if described != want || typed != want {
						t.Errorf("API %s %s describe=%t type=%t want=%t", tc.api, name, described, typed, want)
					}
				}
				pendingError := "System.UnexpectedException"
				if !tc.pendingOrder {
					pendingError = "System.QueryException"
				}
				locationError := ""
				if !tc.userLocation {
					locationError = "System.QueryException"
				}
				for query, want := range map[string]string{
					"SELECT COUNT() FROM PendingOrderSummary":    pendingError,
					"SELECT COUNT() FROM UserLocationAssignment": locationError,
				} {
					program, err := CompileAnonymousWithOptions("Database.countQuery('"+query+"');", CompileOptions{APIVersion: tc.api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					var native *RuntimeError
					got := ""
					if errors.As(err, &native) {
						got = exceptionQualifiedTypeName(native.Type)
					} else if err != nil {
						got = err.Error()
					}
					if got != want {
						t.Errorf("API %s %s: got %q, want %q", tc.api, query, got, want)
					}
				}
			}
		})
	}
}
