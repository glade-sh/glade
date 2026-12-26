package vm

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Native rows: org_commerce_version/org.tsv and org_commerce_family raw rows.
func TestOrgCommerceVersionAvailabilityAndWarmDescribe(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"OrderManagement"})
	for _, name := range []string{"PaymentCredit", "PaymentCreditLinePayment", "PaymentCreditTransaction", "WebCartCredit"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	apis := []struct {
		version string
		major   int
	}{{"67.0", 67}, {"62.0", 62}, {"64.0", 64}, {"65.0", 65}, {"63.0", 63}, {"66.0", 66}, {"67.0", 67}}
	for major := 50; major <= 61; major++ {
		apis = append(apis, struct {
			version string
			major   int
		}{fmt.Sprintf("%d.0", major), major})
	}
	apis = append(apis, struct {
		version string
		major   int
	}{"68.0", 68})
	for _, api := range apis {
		machine.currentMethod = Method{APIVersion: api.version}
		for _, tc := range []struct {
			name  string
			since int
		}{{"PaymentCredit", 65}, {"PaymentCreditLinePayment", 65}, {"PaymentCreditTransaction", 65}, {"WebCartCredit", 64}} {
			want := api.major >= tc.since
			_, described := machine.schemaGlobalDescribe().Coll.GetMap()[mapKey(String(strings.ToLower(tc.name)))]
			if described != want {
				t.Errorf("API %s %s describe=%t want=%t", api.version, tc.name, described, want)
			}
			if got := machine.typeForName("", "Schema."+tc.name, false).Kind != ValueNull; got != want {
				t.Errorf("API %s %s type=%t want=%t", api.version, tc.name, got, want)
			}
			if err := machine.enforceOrgShapeObjectAvailability(soql.Query{Object: tc.name}); (err == nil) != want {
				t.Errorf("API %s %s query error=%v want=%t", api.version, tc.name, err, want)
			}
		}
	}
}

// Distinct VMs borrowing one frozen describe generation must not reuse a map
// built for another caller API version.
func TestOrgCommerceVersionSharedDescribe(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"OrderManagement"})
	storage.EnsureStandardObject(&org, "WebCartCredit")
	org.RuntimeSchemaStamp = "synthetic-commerce-version"
	share := newDescribeShareCache(org.RuntimeSchemaStamp)
	for _, tc := range []struct {
		api  string
		want bool
	}{{"62.0", false}, {"67.0", true}, {"63.0", false}, {"64.0", true}} {
		machine := New(nil)
		machine.SetOrg(&org)
		machine.ensureMetadataCacheGeneration()
		machine.describeShare = share
		machine.currentMethod = Method{APIVersion: tc.api}
		_, got := machine.schemaGlobalDescribe().Coll.GetMap()[mapKey(String("webcartcredit"))]
		if got != tc.want {
			t.Errorf("API %s shared describe=%t want=%t", tc.api, got, tc.want)
		}
	}
}

func TestOrgCommerceVersionUnspecifiedFallback(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.UnspecifiedStandardFieldShape})
	storage.EnsureStandardObject(&org, "WebCartCredit")
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "62.0"}
	if _, ok := machine.schemaGlobalDescribe().Coll.GetMap()[mapKey(String("webcartcredit"))]; !ok {
		t.Fatal("unspecified project lost compatibility fallback")
	}
}

// B2B version observations are retained in org_commerce_b2b/raw-version.jsonl.
func TestOrgCommerceB2BVersionAvailability(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"})
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		api  string
		want bool
	}{{"62.0", false}, {"63.0", false}, {"64.0", true}, {"65.0", true}, {"67.0", true}} {
		machine.currentMethod = Method{APIVersion: tc.api}
		if got := machine.allowsStandardObject("WebCartCredit"); got != tc.want {
			t.Errorf("API %s: got %t, want %t", tc.api, got, tc.want)
		}
	}
}

func TestOrderManagementObjectSourceVersions(t *testing.T) {
	const path = "../apextest/testdata/conformance/org_commerce_family/versioned-org.tsv"
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*106 || strings.Join(rows[0], "\t") != "source_api\tobject\tplain_anonymous\tplain_istest\tfeature_anonymous\tfeature_istest" {
		t.Fatal("incomplete commerce availability matrix")
	}
	for _, shape := range []struct {
		name     string
		features []string
		column   int
	}{{"plain", nil, 2}, {"feature", []string{"OrderManagement"}, 4}} {
		org := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&org, shape.features)
		for _, row := range rows[1:107] {
			storage.EnsureStandardObject(&org, row[1])
		}
		for _, named := range []bool{false, true} {
			machine := New(nil)
			machine.SetOrg(&org)
			column := shape.column
			if named {
				machine.EnableTestContext()
				column++
			}
			for v := 50; v <= 68; v++ {
				api := strconv.Itoa(v) + ".0"
				machine.currentMethod = Method{APIVersion: api}
				if named {
					machine.currentMethod.ClassName = "CommerceFamilyTest"
				}
				described := machine.schemaGlobalDescribe()
				start := 1 + (v-50)*106
				for i, row := range rows[start : start+106] {
					name, want := row[1], row[column]
					if row[0] != api || name != rows[i+1][1] || (want != "111" && want != "00Q") {
						t.Fatalf("invalid commerce observation %v", row)
					}
					_, hasDescribe := described.Coll.GetMap()[mapKey(String(strings.ToLower(name)))]
					hasType := machine.typeForName("", "Schema."+name, false).Kind != ValueNull
					queryErr := machine.enforceOrgShapeObjectAvailability(soql.Query{Object: name})
					var thrown *apexThrowError
					queryMatches := queryErr == nil && want[2] == '1' ||
						want[2] == 'Q' && errors.As(queryErr, &thrown) && strings.TrimPrefix(thrown.value.Type, "System.") == "QueryException"
					if hasDescribe != (want[0] == '1') || hasType != (want[1] == '1') || !queryMatches {
						t.Errorf("%s API %s %s: describe=%v type=%v query error=%v, native %s", rows[0][column], api, name, hasDescribe, hasType, queryErr, want)
					}
				}
			}
		}
	}
}

func TestOrderManagementWhatIDDescribeCacheAcrossVersions(t *testing.T) {
	for _, versions := range [][]string{{"50.0", "52.0"}, {"52.0", "50.0"}} {
		t.Run(strings.Join(versions, "-"), func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "OrderManagement"})
			storage.EnsureStandardObject(&org, "Coupon")
			machine := New(nil)
			machine.SetOrg(&org)
			for _, api := range versions {
				machine.currentMethod = Method{APIVersion: api}
				for _, object := range []string{"Task", "Event"} {
					desc, err := machine.describeFieldValue(object, "WhatId")
					if err != nil {
						t.Fatal(err)
					}
					hasCoupon := false
					for _, target := range desc.Fields["referenceTo"].Coll.GetList() {
						if target.Fields["object"].Text == "Coupon" {
							hasCoupon = true
							break
						}
					}
					if hasCoupon != (api == "52.0") {
						t.Errorf("API %s %s.WhatId includes Coupon = %t", api, object, hasCoupon)
					}
				}
			}
		})
	}
}
