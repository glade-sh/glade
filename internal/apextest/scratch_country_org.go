package apextest

import (
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Apply the captured scratch definition settings to the seeded organization.
// Per-user test settings are applied separately.
func applyScratchCountryOrg(org *storage.OrgState, root string, inputs ...*inputview.View) {
	var v *inputview.View
	if len(inputs) > 0 {
		v = inputs[0]
	}
	country, defaults, ok := project.ScratchCountryDefaultsWithInputs(v, root)
	if !ok || org == nil {
		return
	}
	organizations := org.Objects["Organization"]
	for id, record := range organizations.Records {
		record = record.Clone()
		if country != "" {
			record.Fields["Country"] = storage.StringValue(country)
		}
		switch {
		case defaults.Language != "":
			record.Fields["LanguageLocaleKey"] = storage.StringValue(defaults.Language)
		case country == "CA":
			record.Fields["SignupCountryIsoCode"] = storage.StringValue(country)
		default:
			record.Fields["DefaultLocaleSidKey"] = storage.StringValue(defaults.Locale)
			record.Fields["TimeZoneSidKey"] = storage.StringValue(defaults.TimeZone)
		}
		organizations.PutRecord(id, record)
	}
	org.Objects["Organization"] = organizations
	if country == "" || country == "CA" {
		return
	}
	users := org.Objects["User"]
	for _, id := range []storage.ID{"005-local-user", storage.ID(storage.DefaultUserID)} {
		if record, found := users.Records[id]; found {
			record = record.Clone()
			record.Fields["Country"] = storage.StringValue(country)
			users.PutRecord(id, record)
		}
	}
	org.Objects["User"] = users
}

// ApplyScratchCountryAnonymousOrg applies the captured scratch country or
// language to the org used by anonymous routes. Explicit test.user settings win.
func ApplyScratchCountryAnonymousOrg(org *storage.OrgState, p project.Project) {
	if org == nil {
		return
	}
	if _, _, ok := project.ScratchCountryDefaultsWithInputs(p.Inputs(), p.Root); !ok {
		return
	}
	applyScratchCountryOrg(org, p.Root, p.Inputs())
	user := project.ScratchCountryUserDefaultsWithInputs(p.Inputs(), p.Root, p.Test.User)
	users := org.Objects["User"]
	for _, id := range []storage.ID{"005-local-user", storage.ID(storage.DefaultUserID)} {
		record, found := users.Records[id]
		if !found {
			continue
		}
		record = record.Clone()
		for field, value := range map[string]string{
			"TimeZoneSidKey": user.TimeZone, "LocaleSidKey": user.Locale,
			"LanguageLocaleKey": user.Language, "DefaultCurrencyIsoCode": user.DefaultCurrencyISOCode,
		} {
			if value != "" {
				record.Fields[field] = storage.StringValue(value)
			}
		}
		users.PutRecord(id, record)
		org.Objects["User"] = users
		return
	}
}
