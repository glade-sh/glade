package project

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

func TestDuplicateRuleDiscoverySourceAndMetadataAPIRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, suffix := range []string{"", "-meta.xml"} {
			route := "metadata"
			if suffix != "" {
				route = "source"
			}
			t.Run(api+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
				matching := filepath.Join(root, "force-app/main/default/matchingRules/Contact.matchingRule"+suffix)
				duplicate := filepath.Join(root, "force-app/main/default/duplicateRules/Contact.Grove_Email_Check.duplicateRule"+suffix)
				writeFile(t, matching, "<MatchingRules/>")
				writeFile(t, duplicate, "<DuplicateRule/>")
				p, err := Load(root)
				if err != nil {
					t.Fatal(err)
				}
				// Project JSON lets this regression compile before discovery exists.
				body, err := json.Marshal(p)
				if err != nil {
					t.Fatal(err)
				}
				var files struct {
					Matching  []string `json:"matchingRuleFiles"`
					Duplicate []string `json:"duplicateRuleFiles"`
				}
				if err := json.Unmarshal(body, &files); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(files.Matching, []string{matching}) || !slices.Equal(files.Duplicate, []string{duplicate}) {
					t.Fatalf("rule discovery: matching=%v duplicate=%v; want %s and %s", files.Matching, files.Duplicate, matching, duplicate)
				}
			})
		}
	}
}

func TestDeveloperScratchDuplicateRuleDefaults(t *testing.T) {
	for _, tc := range []struct {
		name, definition, config string
		enabled, defaultContact  bool
	}{
		{"developer", `{"edition":"Developer"}`, "", false, true},
		{"developer disabled", `{"edition":"Developer"}`, "duplicateRules:\n  standard: off\n", false, false},
		{"developer enabled", `{"edition":"Developer"}`, "duplicateRules:\n  standard: on\n", true, false},
		{"unspecified", "", "", false, false},
		{"unspecified enabled", "", "duplicateRules:\n  standard: on\n", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			if tc.definition != "" {
				writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), tc.definition)
			}
			if tc.config != "" {
				writeFile(t, filepath.Join(root, "glade.yml"), tc.config)
			}
			p, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if p.DefaultContactInsertRule != tc.defaultContact {
				t.Errorf("default Contact insert rule = %t, want %t", p.DefaultContactInsertRule, tc.defaultContact)
			}
			if explicit := p.StandardDuplicateRules && !p.DefaultContactInsertRule; explicit != tc.enabled {
				t.Errorf("explicit standard duplicate rules = %t, want %t", explicit, tc.enabled)
			}
			if want := tc.enabled || tc.defaultContact; p.StandardDuplicateRules != want {
				t.Fatalf("effective standard duplicate rules = %t, want %t", p.StandardDuplicateRules, want)
			}
		})
	}
}

func TestStandardDuplicateRulesRequireOptInAcrossScratchShapes(t *testing.T) {
	for _, tc := range []struct {
		name, definition, config string
		want, defaultContact     bool
	}{
		{name: "undeclared"},
		{name: "developer", definition: `{"edition":"Developer"}`, defaultContact: true},
		{name: "empty settings", definition: `{"edition":"Developer","settings":{},"features":[]}`, defaultContact: true},
		{name: "enterprise", definition: `{"edition":"Enterprise"}`},
		{name: "developer with features", definition: `{"edition":"Developer","features":["MultiCurrency"]}`},
		{name: "unrelated config", definition: `{"edition":"Developer"}`, config: "test:\n  permissionSets: []\n", defaultContact: true},
		{name: "explicit off", definition: `{"edition":"Developer"}`, config: "duplicateRules:\n  standard: off\n"},
		{name: "explicit on", config: "duplicateRules:\n  standard: on\n", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{}`)
			if tc.definition != "" {
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.definition)
			}
			if tc.config != "" {
				writeFile(t, filepath.Join(root, "glade.yml"), tc.config)
			}
			p, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if p.DefaultContactInsertRule != tc.defaultContact {
				t.Errorf("default Contact insert rule = %t, want %t", p.DefaultContactInsertRule, tc.defaultContact)
			}
			if explicit := p.StandardDuplicateRules && !p.DefaultContactInsertRule; explicit != tc.want {
				t.Errorf("explicit standard duplicate rules = %t, want %t", explicit, tc.want)
			}
			if want := tc.want || tc.defaultContact; p.StandardDuplicateRules != want {
				t.Fatalf("effective standard duplicate rules = %t, want %t", p.StandardDuplicateRules, want)
			}
		})
	}
}
