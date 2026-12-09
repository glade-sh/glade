package project

import (
	"path/filepath"
	"testing"
)

func TestScratchDefinitionStandardDuplicateRules(t *testing.T) {
	for _, tc := range []struct {
		name, definition, config string
		want                     bool
	}{
		{"unspecified", "", "", false},
		{"plain Developer", `{"edition":"Developer"}`, "", true},
		{"empty features and settings", `{"edition":"Developer","features":[],"settings":{}}`, "", true},
		{"unrelated config", `{"edition":"Developer"}`, "test:\n  permissionSets: []\n", true},
		{"explicit off", `{"edition":"Developer"}`, "duplicateRules:\n  standard: off\n", false},
		{"explicit on", "", "duplicateRules:\n  standard: on\n", true},
		{"Enterprise", `{"edition":"Enterprise"}`, "", false},
		{"custom features", `{"edition":"Developer","features":["Communities"]}`, "", false},
		{"password feature", `{"edition":"Developer","features":["EnableSetPasswordInApi"]}`, "", false},
		{"desktop setting", `{"edition":"Developer","settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`, "", false},
		{"country override", `{"edition":"Developer","country":"CA"}`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, "project")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), "{}")
			if tc.definition != "" {
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), tc.definition)
			}
			if tc.config != "" {
				writeFile(t, filepath.Join(base, "glade.yml"), tc.config)
			}
			p, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if p.StandardDuplicateRules != tc.want {
				t.Errorf("standard duplicate rules = %t, want %t", p.StandardDuplicateRules, tc.want)
			}
		})
	}
}
