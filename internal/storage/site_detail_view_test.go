package storage

import "testing"

func siteDetailsBySite(t *testing.T, org *OrgState) map[ID]Record {
	t.Helper()
	details := SiteDetailReadView(org).Objects["SiteDetail"].Records
	bySite := make(map[ID]Record, len(details))
	ids := make(map[ID]bool, len(details))
	for id, detail := range details {
		key := siteDetailKey(detail)
		if _, duplicate := bySite[key]; duplicate {
			t.Fatalf("Site %s has more than one detail", key)
		}
		if ids[IDIdentityKey(id)] || id != detail.ID {
			t.Fatalf("detail record ID %s is not unique", id)
		}
		ids[IDIdentityKey(id)] = true
		bySite[key] = detail
	}
	return bySite
}

func TestSiteDetailViewPreservesProjectSchema(t *testing.T) {
	empty := OrgState{Features: []string{"Sites"}}
	view := SiteDetailReadView(&empty)
	if detail := view.Objects["SiteDetail"]; detail.Definition.APIName != "SiteDetail" || len(detail.Records) != 0 || len(empty.Objects) != 0 {
		t.Fatal("a Sites-only org must expose an empty read view without storing a table")
	}

	org := NewOrgState()
	SeedProjectVisualforceSite(&org, "Root", "Root", "", true, false, false, nil, "")
	for range 2 {
		details := siteDetailsBySite(t, &org)
		if len(details) != 1 || details["0DM000000000001"].ID == "" {
			t.Fatal("expected a detail for the deployed root")
		}
		if _, stored := org.Objects["SiteDetail"]; stored {
			t.Fatal("reading a deployed Site added SiteDetail to the stored project schema")
		}
	}
}

func TestSiteDetailViewFollowsSiteRows(t *testing.T) {
	org := NewOrgState()
	ApplyProjectOrgShape(&org, []string{"Sites"})
	if _, ok := org.Objects["Site"].Records[localSiteID]; !ok {
		t.Fatal("Sites org has no fallback Site")
	}
	EnsureStandardObject(&org, "SiteDetail")
	if details := siteDetailsBySite(t, &org); len(details) != 0 {
		t.Fatalf("fallback Site has %d details, want none", len(details))
	}
	SeedInitialProjectVisualforceSite(&org, "Root", "Root", "", true)
	SeedProjectVisualforceSite(&org, "Prefixed", "Prefixed", "first", true, false, false, nil, "")
	if stored := len(org.Objects["SiteDetail"].Records); stored != 0 {
		t.Fatalf("deployment stored %d SiteDetail rows, want a derived view", stored)
	}
	var prefixed ID
	for id, site := range org.Objects["Site"].Records {
		if site.Fields["Name"].String == "Prefixed" {
			prefixed = id
		}
	}
	details := siteDetailsBySite(t, &org)
	if len(details) != 2 {
		t.Fatalf("got %d details, want one for each deployed Site", len(details))
	}
	detail := details[IDIdentityKey(prefixed)]
	if key := detail.Fields["DurableId"]; key.Kind != ValueString || len(key.String) != 15 {
		t.Errorf("DurableId = %+v, want the 15-character text key", key)
	}
	if got := detail.Fields["SecureUrl"].String; got != projectSiteSecureURL("first").String {
		t.Errorf("SecureUrl = %q", got)
	}
	detailID := detail.ID

	edited := org.Objects["Site"].Records[prefixed].Clone()
	edited.Fields["UrlPathPrefix"] = StringValue("edited")
	sites := mutableSeedObject(&org, "Site")
	sites.PutRecord(prefixed, edited)
	org.Objects["Site"] = sites
	detail = siteDetailsBySite(t, &org)[IDIdentityKey(prefixed)]
	if got := detail.Fields["SecureUrl"].String; got != projectSiteSecureURL("edited").String || detail.ID != detailID {
		t.Errorf("after a prefix edit, detail %s has SecureUrl %q", detail.ID, got)
	}

	t.Run("legacy spellings with a deleted detail", func(t *testing.T) {
		legacy := org.CloneCopyOnWrite()
		sites := mutableSeedObject(&legacy, "Site")
		site := sites.Records[prefixed]
		site.ID = ID(ID18(string(IDIdentityKey(prefixed))))
		sites.PutRecord(site.ID, site)
		site.ID = IDIdentityKey(prefixed)
		site.ExplicitNulls = map[string]bool{"UrlPathPrefix": true}
		sites.PutRecord(site.ID, site)
		legacy.Objects["Site"] = sites

		t.Run("deleted Site spelling", func(t *testing.T) {
			deleted := legacy.CloneCopyOnWrite()
			rows := mutableSeedObject(&deleted, "Site")
			row := rows.Records[site.ID]
			row.System.IsDeleted = true
			rows.PutRecord(row.ID, row)
			deleted.Objects["Site"] = rows
			got := SiteDetailReadView(&deleted).Objects["SiteDetail"].Records[detail.ID]
			if got.ID != detail.ID || got.System.IsDeleted || got.Fields["SecureUrl"].String != projectSiteSecureURL("edited").String {
				t.Fatal("the deleted spelling hid the live Site detail")
			}
		})

		overrides := mutableSeedObject(&legacy, "SiteDetail")
		tombstone := detail
		tombstone.ID = "0GV000000000XYZ"
		tombstone.System.IsDeleted = true
		overrides.PutRecord(tombstone.ID, tombstone)
		legacy.Objects["SiteDetail"] = overrides
		for range 128 {
			rows := SiteDetailReadView(&legacy).Objects["SiteDetail"].Records
			live := rows[detail.ID]
			if len(rows) != 3 || !rows[tombstone.ID].System.IsDeleted || live.System.IsDeleted ||
				live.Fields["SecureUrl"].String != projectSiteSecureURL("").String {
				t.Fatalf("got %d details and live URL %q, want the root URL alongside the tombstone", len(rows), live.Fields["SecureUrl"].String)
			}
		}
	})

	sites = mutableSeedObject(&org, "Site")
	sites.DeleteRecord(prefixed)
	org.Objects["Site"] = sites
	if details := siteDetailsBySite(t, &org); len(details) != 1 || details[IDIdentityKey(prefixed)].ID != "" {
		t.Errorf("got %d details after removing a Site, want only the remaining Site's", len(details))
	}
}

func TestSiteDetailViewUsesImportedDetailForItsSite(t *testing.T) {
	const importedURL = "https://fixture.example.invalid/"
	for _, method := range []struct {
		name  string
		apply func(*OrgState, Fixture) error
	}{
		{"ApplyFixture", ApplyFixture},
		{"ApplyAndDiscard", func(org *OrgState, fixture Fixture) error { return fixture.ApplyAndDiscard(org) }},
	} {
		for _, key := range []Value{StringValue("0DM000000000001"), StringValue(ID18("0DM000000000001")), IDValue("0DM000000000001")} {
			t.Run(method.name, func(t *testing.T) {
				org := NewOrgState()
				SeedProjectVisualforceSite(&org, "FixtureSite", "Fixture Site", "", true, false, false, nil, "")
				SeedProjectVisualforceSite(&org, "OtherSite", "Other Site", "other", true, false, false, nil, "")
				// The import reuses the record ID that the view derives for
				// the other Site. Both Sites keep exactly one detail.
				importedID := siteDetailsBySite(t, &org)["0DM000000000002"].ID
				if importedID == "" {
					t.Fatal("the other Site has no derived detail")
				}
				for range 2 {
					fixture := NewFixture()
					fixture.Objects = []FixtureObject{{Name: "SiteDetail", Records: []FixtureRecord{{
						ID: "0GV000000000XYZ", Fields: map[string]Value{"DurableId": StringValue("0DM000000000001")},
					}, {
						ID: importedID, Fields: map[string]Value{"durableid": key, "SecureUrl": StringValue(importedURL)},
					}}}}
					if err := method.apply(&org, fixture); err != nil {
						t.Fatal(err)
					}
					stored := org.Objects["SiteDetail"].Records
					details := SiteDetailReadView(&org).Objects["SiteDetail"].Records
					if len(stored) != 2 || len(details) != 3 {
						t.Fatalf("got %d stored rows and %d view rows, want two imported details and one derived detail", len(stored), len(details))
					}
					imported := details[importedID]
					if imported.Fields["SecureUrl"].String != importedURL {
						t.Fatal("the saved detail lost its imported URL")
					}
					if registration := imported.Fields["IsRegistrationEnabled"]; registration.Kind != ValueBoolean || registration.Boolean {
						t.Errorf("imported detail IsRegistrationEnabled = %+v, want the derived value", registration)
					}
					for _, other := range details {
						if siteDetailKey(other) == "0DM000000000002" && other.Fields["SecureUrl"].String != projectSiteSecureURL("other").String {
							t.Errorf("the other Site's detail has SecureUrl %q", other.Fields["SecureUrl"].String)
						}
					}
				}
			})
		}
	}
}
