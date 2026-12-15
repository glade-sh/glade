package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Native rejected-query accounting: org_influence_query_limits/org.tsv.
// Test-stub ordering retains the existing local pipeline contract.
func TestCampaignInfluenceQueryPipelinePreservesAccountingAndStubs(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"CampaignInfluence2Enabled"})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.currentMethod = Method{APIVersion: "67.0"}
	machine.dynamicSOQLBindRoute = "Database.countQuery"
	if _, err := machine.executeSOQL("SELECT COUNT() FROM CampaignInfluence", &Result{}); err == nil {
		t.Fatal("expected captured count denial")
	}
	if machine.limits.Queries != 0 {
		t.Fatalf("query accounting=%d want=0", machine.limits.Queries)
	}
	machine.ResetLimits()
	machine.dynamicSOQLBindRoute = "Database.query"
	machine.testContext.SoqlStubs["campaigninfluence"] = String("not a provider")
	_, err := machine.executeSOQL("SELECT Id FROM CampaignInfluence", &Result{})
	if err == nil || !strings.Contains(err.Error(), "provider for CampaignInfluence is not an object") {
		t.Fatalf("stub dispatch error=%v", err)
	}
}

func TestDisabledCampaignInfluenceQueryAccounting(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.PlainDeveloperObjectShape})
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.currentMethod = Method{APIVersion: "67.0"}
	for _, query := range []struct{ route, statement string }{
		{"Database.query", "SELECT Id FROM CampaignInfluence"},
		{"Database.countQuery", "SELECT COUNT() FROM CampaignInfluence"},
	} {
		machine.dynamicSOQLBindRoute = query.route
		for _, mode := range []string{"", "USER_MODE", "SYSTEM_MODE"} {
			machine.mixedDML.newAdminPermissionSetID = "pending"
			opts := soqlExecutionOptions{directAccessLevel: mode != "", explicitBindAccessLevel: mode != ""}
			_, err := machine.executeSOQLRowsWithSecurityDetails(query.statement, &Result{}, machine.expandSOQLBinds, Null, mode, "", soqlOrdinaryAccounting, nil, opts)
			if err == nil || !strings.Contains(err.Error(), "sObject type 'CampaignInfluence' is not supported") {
				t.Fatalf("%s %q: unexpected denial: %v", query.route, mode, err)
			}
			if machine.mixedDML.newAdminPermissionSetID != "" {
				t.Errorf("%s %q: retained pending permission set", query.route, mode)
			}
			if got := machine.limits.Queries; got != 0 {
				t.Fatalf("%s %q: consumed %d queries, want zero", query.route, mode, got)
			}
		}
	}
}
