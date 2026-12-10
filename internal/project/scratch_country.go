package project

import (
	"encoding/json"
	"strings"

	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/inputview"
)

// scratchCountryUsers maps a scratch definition country to the locale and time
// zone native gives the default admin user of a fresh org. The captures
// scratch_country_locale_no, _de and _gb record both. The g2p_whatid CA
// capture records the administrator locale only.
var scratchCountryUsers = map[string]config.TestUserConfig{
	"CA": {Locale: "en_CA"},
	"NO": {Locale: "no_NO", TimeZone: "Europe/Paris"},
	"DE": {Locale: "de_DE", TimeZone: "Europe/Berlin"},
	"GB": {Locale: "en_GB", TimeZone: "Europe/London"},
}

// Return the country and captured locale settings from the scratch definition.
// A language-only definition leaves the country unspecified.
func scratchCountryDefaults(v *inputview.View, root string) (string, config.TestUserConfig, bool) {
	if strings.TrimSpace(root) == "" {
		return "", config.TestUserConfig{}, false
	}
	defPath := scratchOrgConfigFiles(v, root)[0]
	if !pathInsideRoot(v, root, defPath) {
		return "", config.TestUserConfig{}, false
	}
	data, err := v.ReadFile(defPath) // #nosec G304 -- fixed config path under the loaded project root.
	if err != nil {
		return "", config.TestUserConfig{}, false
	}
	var def struct {
		Country  string `json:"country"`
		Edition  string `json:"edition"`
		Language json.RawMessage
	}
	if json.Unmarshal(data, &def) != nil {
		return "", config.TestUserConfig{}, false
	}
	country := strings.ToUpper(strings.TrimSpace(def.Country))
	if country == "CA" || (country == "" && len(def.Language) != 0) {
		// Both WhatId captures used Developer without optional signup features or settings.
		var signup struct {
			Edition, Language string
			Features          scratchFeatureNames
			Settings          map[string]any
		}
		if developerDefinitionShape(data) != PlainDeveloperObjectShape || json.Unmarshal(data, &signup) != nil ||
			!strings.EqualFold(signup.Edition, "Developer") || len(signup.Features) != 0 || len(signup.Settings) != 0 {
			return country, config.TestUserConfig{}, false
		}
		if country == "" && strings.EqualFold(signup.Language, "fr") {
			return country, config.TestUserConfig{Language: "fr"}, true
		}
		if signup.Language != "" && !strings.EqualFold(signup.Language, "en_US") {
			return country, config.TestUserConfig{}, false
		}
	}
	// A Developer scratch definition without a country gets the US defaults.
	if def.Country == "" && len(def.Language) == 0 && strings.EqualFold(def.Edition, "Developer") {
		return "US", config.TestUserConfig{Locale: "en_US", TimeZone: "America/Los_Angeles"}, true
	}
	defaults, ok := scratchCountryUsers[country]
	return country, defaults, ok
}

// ScratchCountryUserDefaults fills the user locale and time zone that the
// project's scratch definition country implies. Settings the project already
// configures keep their value.
func scratchCountryUserDefaults(v *inputview.View, root string, user config.TestUserConfig) config.TestUserConfig {
	if user.Locale != "" && user.TimeZone != "" {
		return user
	}
	_, defaults, ok := scratchCountryDefaults(v, root)
	if !ok {
		return user
	}
	if user.Locale == "" {
		user.Locale = defaults.Locale
	}
	if user.TimeZone == "" {
		user.TimeZone = defaults.TimeZone
	}
	return user
}
