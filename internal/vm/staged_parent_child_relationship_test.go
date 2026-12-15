package vm

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// The API-independent catalog projects the API 67 native ParentRecords edges
// from standard_platform_child_fields on loaded and cached runtime paths.
func TestStagedParentChildRelationshipLoadedAndCachedVMRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, parent := range []string{"Account", "Case", "Contact", "Lead", "Opportunity", "Product2"} {
			t.Run(api+"/"+parent+"/loaded-child", func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = api
				storage.EnsureStandardObject(&org, parent)
				storage.EnsureStandardObject(&org, "ExtlRecShrStagedRecord")
				machine := New(nil)
				machine.SetOrg(&org)
				for _, describeRoute := range []string{"first-describe", "cached-describe"} {
					t.Run(describeRoute, func(t *testing.T) {
						matches := 0
						for _, value := range machine.describeChildRelationships(parent) {
							if value.Fields["relationshipName"].Text != "ParentRecords" {
								continue
							}
							matches++
							if value.Fields["childSObject"].Fields["object"].Text != "ExtlRecShrStagedRecord" || value.Fields["field"].Fields["field"].Text != "ParentRecordId" {
								t.Fatalf("native describe edge = %+v", value)
							}
						}
						if matches != 1 {
							t.Fatalf("ParentRecords describe edges = %d; want 1", matches)
						}
					})
				}
			})
		}
	}
}

// The full walk in standard_platform_child_fields/org.tsv captures absence as
// well as presence. Compare only the edges selected by that fixture's cases.tsv.
func TestStandardChildDescribeSourceVersions(t *testing.T) {
	const fixture = "../../testdata/conformance/standard_platform_child_fields/"
	observed := map[string][]string{}
	for _, row := range testutil.ReadCaptureTSV(t, fixture+"org.tsv")[1:] {
		fields := strings.Split(row[2], "|")
		if len(fields) != 12 {
			t.Fatalf("invalid native field describe %v", row)
		}
		key := row[0] + "/" + row[1]
		observed[key] = append(observed[key], strings.Join(fields[:4], "|"))
	}
	org := storage.NewOrgState()
	parents := map[string]bool{}
	selected := map[string]string{}
	cases := testutil.ReadCaptureTSV(t, fixture+"cases.tsv")[1:]
	for _, c := range cases {
		key := strings.Join(c, "|")
		selected[key] = key
		parents[c[0]] = true
		storage.EnsureStandardObject(&org, c[0])
		storage.EnsureStandardObject(&org, c[2])
	}
	probe := func(t *testing.T, org storage.OrgState) {
		machine := New(nil)
		machine.SetOrg(&org)
		for _, api := range testutil.ApexCaptureAPIs() {
			machine.currentMethod.APIVersion = api
			var got []string
			for parent := range parents {
				for _, v := range machine.describeChildRelationships(parent) {
					key := strings.Join([]string{parent, v.Fields["relationshipName"].Text,
						v.Fields["childSObject"].Fields["object"].Text, v.Fields["field"].Fields["field"].Text}, "|")
					if canonical, ok := selected[key]; ok {
						got = append(got, canonical)
					}
				}
			}
			slices.Sort(got)
			for _, route := range []string{"anonymous", "named", "istest"} {
				want := observed[api+"/"+route]
				slices.Sort(want)
				if len(want) == 0 || !slices.Equal(got, want) {
					t.Errorf("%s/%s: got %v, want %v", api, route, got, want)
				}
			}
		}
	}
	t.Run("catalog", func(t *testing.T) { probe(t, org) })
	for _, c := range cases {
		selected[strings.Join(c[:3], "|")+"|"+strings.ToLower(c[3])] = strings.Join(c, "|")
	}
	for _, child := range []string{"ExtlRecShrStagedRecord", "MessagingEndUser"} {
		state := org.Objects[child]
		state.Definition = state.Definition.Clone()
		for i := range state.Definition.Relations {
			r := &state.Definition.Relations[i]
			r.Field = strings.ToLower(r.Field)
		}
		org.Objects[child] = state
	}
	t.Run("case-alias", func(t *testing.T) { probe(t, org) })
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	restored, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("restored-case-alias", func(t *testing.T) { probe(t, restored) })
}
