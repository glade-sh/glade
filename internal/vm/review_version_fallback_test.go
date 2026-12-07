package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// These uncaptured cases retain their documented fallback behavior.
func TestReviewDynamicFieldsFallback(t *testing.T) {
	q, err := soql.Parse("SELECT FIELDS(STANDARD) FROM Account LIMIT 1")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		api       string
		wantError bool
	}{{"49.0", true}, {"50.0", true}, {"51.0", false}, {"", false}} {
		vm := New(nil)
		vm.currentMethod.APIVersion = tc.api
		err := vm.validateSOQLSelection(q, false)
		if tc.wantError && (err == nil || !strings.Contains(err.Error(), "FIELDS function is not supported in this version")) || !tc.wantError && err != nil {
			t.Errorf("API %q: unexpected result %v", tc.api, err)
		}
	}
}

func TestReviewVersionlessExplicitNamespaceFallback(t *testing.T) {
	vm := New(nil)
	org := storage.NewOrgState()
	vm.SetOrg(&org)
	options := Object(queryOptionsType)
	options.Fields["explicitNamespace"] = Bool(false)
	_, err := vm.applySOQLSetOptions("SELECT Id FROM Account LIMIT 1 SET OPTIONS :opt", func(string) (Value, error) { return options, nil }, "")
	if err == nil || !strings.Contains(err.Error(), "SET OPTIONS key explicitNamespace") {
		t.Fatalf("expected main unsupported option, got %v", err)
	}
}

func TestReviewManagedSubscriberFieldRequiresGrant(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["pkg__Managed__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "pkg__Managed__c", Fields: map[string]storage.Field{
		"pkg__Packaged__c": {APIName: "pkg__Packaged__c"},
		"Subscriber__c":    {APIName: "Subscriber__c"},
	}}}
	vm := New(nil)
	vm.SetOrg(&org)
	vm.currentMethod.APIVersion = "67.0"
	vm.testContext = &TestContext{}
	if vm.adminFieldNeedsExplicitGrant("pkg__Managed__c", "pkg__Packaged__c") {
		t.Fatal("captured packaged field must remain exempt")
	}
	if !vm.adminFieldNeedsExplicitGrant("pkg__Managed__c", "Subscriber__c") {
		t.Fatal("subscriber field must retain main grant policy")
	}
	vm.currentMethod.APIVersion = "66.0"
	if !vm.adminFieldNeedsExplicitGrant("pkg__Managed__c", "pkg__Packaged__c") {
		t.Fatal("uncaptured version must retain main grant policy")
	}
	vm.currentMethod.APIVersion = "67.0"
	vm.testContext = nil
	if !vm.adminFieldNeedsExplicitGrant("pkg__Managed__c", "pkg__Packaged__c") {
		t.Fatal("anonymous route must retain main grant policy")
	}
}

func TestReviewVersionlessChildDepthFallback(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Account", "Contact", "Asset"} {
		def, ok := storage.StandardObjectDefinition(name)
		if !ok {
			t.Fatal(name)
		}
		org.Objects[name] = storage.ObjectState{Definition: def}
	}
	vm := New(nil)
	vm.SetOrg(&org)
	_, err := vm.executeSOQL("SELECT Id, (SELECT Id, (SELECT Id FROM Assets) FROM Contacts) FROM Account", &Result{})
	if err != nil {
		t.Fatalf("versionless query must retain main depth: %v", err)
	}
}

func TestReviewCustomSettingDescribeFallback(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["Settings__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Settings__c", Metadata: map[string]string{"kind": "customSetting"}}}
	vm := New(nil)
	vm.SetOrg(&org)
	vm.testContext = &TestContext{}
	vm.currentMethod.APIVersion = "53.0"
	if !vm.pre54SettingDescribeAccessible("Settings__c") {
		t.Fatal("captured test route must retain its 53.0 result")
	}
	for _, api := range []string{"52.0", "54.0", ""} {
		vm.currentMethod.APIVersion = api
		if vm.pre54SettingDescribeAccessible("Settings__c") {
			t.Errorf("API %q changed main's fallback", api)
		}
	}
	vm.testContext = nil
	vm.currentMethod.APIVersion = "53.0"
	if vm.pre54SettingDescribeAccessible("Settings__c") {
		t.Fatal("anonymous route changed main's fallback")
	}
}

func TestReviewExplicitNamespaceRouteFallback(t *testing.T) {
	vm := New(nil)
	org := storage.NewOrgState()
	vm.SetOrg(&org)
	vm.currentMethod.APIVersion = "67.0"
	vm.testContext = &TestContext{}
	options := Object(queryOptionsType)
	options.Fields["explicitNamespace"] = Bool(true)
	lookup := func(string) (Value, error) { return options, nil }
	query := "SELECT COUNT() FROM Account WHERE Name = :val SET OPTIONS :opt"
	_, err := vm.applySOQLSetOptions(query, lookup, "")
	if err == nil || !strings.Contains(err.Error(), "SET OPTIONS key explicitNamespace") {
		t.Fatalf("uncaptured route must be unsupported: %v", err)
	}
	_, err = vm.applySOQLSetOptions(query, lookup, "Database.countQueryWithBinds")
	if err == nil || !strings.Contains(err.Error(), soqlExplicitNamespaceVersionMessage) {
		t.Fatalf("captured route must use native version error: %v", err)
	}
}
