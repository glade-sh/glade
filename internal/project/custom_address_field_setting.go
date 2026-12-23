package project

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// CustomAddressFieldSettingAbsent reports the captured default org shape for
// custom Address fields: at least one scratch definition that Glade reads
// parses, and no org shape input names the custom Address field setting with
// any value. The inputs are the scratch definitions Glade reads and deployed
// settings source (CustomAddressField.settings-meta.xml), for the project root
// and every loaded dependency view.
//
// Native deployments of a custom Address field fail with "Invalid data type."
// in that shape. A project without a readable scratch definition, an
// unreadable definition, or an explicit setting value of either kind is not
// captured and reports false.
func CustomAddressFieldSettingAbsent(p Project) bool {
	definitions := 0
	for _, root := range effectiveOrgShapeRoots(p) {
		for _, path := range scratchOrgConfigFiles(p.inputs, root) {
			data, err := p.inputs.ReadFile(path)
			if err != nil {
				continue
			}
			var def scratchOrgDefinition
			if json.Unmarshal(data, &def) != nil {
				return false
			}
			for block := range def.Settings {
				if strings.EqualFold(block, "customAddressFieldSettings") {
					return false
				}
			}
			definitions++
		}
		for _, path := range sourceSettingsFiles(p.inputs, root) {
			if strings.EqualFold(strings.TrimSuffix(filepath.Base(path), sourceSettingsSuffix), "CustomAddressField") {
				return false
			}
		}
	}
	return definitions > 0
}
