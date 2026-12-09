package apextest

import (
	"encoding/xml"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// ApplyScratchRecordTypeVisibility sets the initial availability of record
// types deployed to a Developer scratch project. Profile and assigned
// permission-set grants apply during setup.
func ApplyScratchRecordTypeVisibility(p *project.Project, features []string, definition *storage.ObjectDefinition) {
	if p == nil || p.SchemaSnapshot != "" || !slices.Contains(features, project.StandardFieldEditionDeveloper) {
		return
	}
	if strings.EqualFold(definition.APIName, "Account") {
		// Person Account record types have separate profile mappings.
		if slices.ContainsFunc(features, func(feature string) bool { return strings.EqualFold(feature, "PersonAccounts") }) {
			return
		}
	} else if !strings.EqualFold(definition.APIName, "PersonAccount") && !strings.HasSuffix(strings.ToLower(definition.APIName), "__c") {
		return
	}
	for i := range definition.RecordTypes {
		recordType := &definition.RecordTypes[i]
		// PersonAccounts supplies the built-in PersonAccount mapping.
		if strings.EqualFold(definition.APIName, "PersonAccount") && strings.EqualFold(recordType.DeveloperName, "PersonAccount") {
			continue
		}
		if !recordType.Default && !strings.EqualFold(recordType.DeveloperName, "Master") {
			recordType.Unavailable = true
		}
	}
}

// Keep the pre-grant baseline for profiles that do not declare a mapping.
// The ordinary object definition still carries the default principal's grants.
func collectProjectRecordTypeDescribeProfiles(org *storage.OrgState, p project.Project, readProfile func(string) ([]byte, error)) {
	scopes := make(map[string]storage.RecordTypeDescribeProfiles)
	for _, file := range sortedProfileFilesForDefaults(p.ProfileFiles) {
		name := strings.ToLower(profileNameFromPath(file))
		data, err := readProfile(file)
		var profile profileXML
		if name == "" || err != nil || xml.Unmarshal(data, &profile) != nil {
			continue
		}
		for _, visibility := range profile.RecordTypeVisibilities {
			object, developer, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
			if !ok || strings.EqualFold(object, "PersonAccount") {
				continue
			}
			canonical, ok := storage.ResolveObjectName(*org, object)
			if !ok {
				continue
			}
			recordTypes := org.Objects[canonical].Definition.RecordTypes
			if hasPersonAccountRecordType(recordTypes) {
				continue
			}
			i := recordTypeDeveloperIndex(recordTypes, developer)
			if i < 0 {
				i = recordTypeDeveloperIndex(recordTypes, stripRecordTypeNamespaceToken(developer))
			}
			if i < 0 {
				continue
			}
			key := strings.ToLower(canonical)
			scope, exists := scopes[key]
			if !exists {
				scope.Baseline = make(map[string]storage.RecordTypeDescribeMapping, len(recordTypes))
				scope.Profiles = make(map[string]map[string]storage.RecordTypeDescribeMapping)
				for _, recordType := range recordTypes {
					scope.Baseline[strings.ToLower(recordType.DeveloperName)] = storage.RecordTypeDescribeMapping{
						Available: (recordType.Active || recordType.Available) && !recordType.Unavailable,
						Default:   recordType.Default,
					}
				}
				scopes[key] = scope
			}
			if name == "system administrator" {
				continue
			}
			if scope.Profiles[name] == nil {
				scope.Profiles[name] = make(map[string]storage.RecordTypeDescribeMapping)
			}
			developerKey := strings.ToLower(recordTypes[i].DeveloperName)
			mapping := scope.Profiles[name][developerKey]
			mapping.Available = mapping.Available || visibility.Visible
			mapping.Default = mapping.Default || (visibility.Visible && visibility.Default)
			scope.Profiles[name][developerKey] = mapping
		}
	}
	if len(scopes) == 0 {
		scopes = nil
	}
	org.Metadata.RecordTypeDescribeProfiles = scopes
}
