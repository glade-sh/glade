package resource

import (
	"encoding/xml"
	"fmt"
	"maps"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

type businessHoursSettingsXML struct {
	XMLName xml.Name                 `xml:"BusinessHoursSettings"`
	Hours   []businessHoursRecordXML `xml:"businessHours"`
}

type businessHoursRecordXML struct {
	Name     string `xml:"name"`
	Active   *bool  `xml:"active"`
	Default  *bool  `xml:"default"`
	TimeZone string `xml:"timeZoneId"`
	Fields   []struct {
		XMLName xml.Name
		Value   string `xml:",chardata"`
	} `xml:",any"`
}

type duplicateRuleRecordXML struct {
	XMLName xml.Name `xml:"DuplicateRule"`
	Label   string   `xml:"masterLabel"`
	Active  *bool    `xml:"isActive"`
}

type sharingSetXML struct {
	XMLName  xml.Name `xml:"SharingSet"`
	Profiles []string `xml:"profiles"`
	Mappings []struct {
		AccessLevel string `xml:"accessLevel"`
		Object      string `xml:"object"`
		ObjectField string `xml:"objectField"`
		UserField   string `xml:"userField"`
	} `xml:"accessMappings"`
}

// withoutNamespaceToken drops the placeholder that package build tools replace.
func withoutNamespaceToken(name string) string {
	name = strings.TrimSpace(name)
	for _, token := range []string{"%%%NAMESPACE%%%", "%%%NAMESPACED_ORG%%%", "___NAMESPACE___"} {
		name = strings.ReplaceAll(name, token, "")
	}
	return name
}

// sharingRuleTargets lists whom the rules of one object share with. A rule or
// a file that cannot be read has an empty Kind.
func sharingRuleTargets(object string, body []byte) []storage.SharingRuleTarget {
	type selector struct {
		Targets []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	}
	var file struct {
		Rules []struct {
			XMLName         xml.Name
			AccessLevel     string   `xml:"accessLevel"`
			SharedTo        selector `xml:"sharedTo"`
			SharedFrom      selector `xml:"sharedFrom"`
			AccountSettings struct {
				Case        string `xml:"caseAccessLevel"`
				Contact     string `xml:"contactAccessLevel"`
				Opportunity string `xml:"opportunityAccessLevel"`
			} `xml:"accountSettings"`
		} `xml:",any"`
	}
	if err := xml.Unmarshal(body, &file); err != nil {
		return []storage.SharingRuleTarget{{Object: object}}
	}
	var out []storage.SharingRuleTarget
	for _, rule := range file.Rules {
		shared := storage.SharingRuleTarget{Object: object, Owner: rule.XMLName.Local == "sharingOwnerRules"}
		shared.Criteria = rule.XMLName.Local == "sharingCriteriaRules" || rule.XMLName.Local == "sharingGuestRules"
		if from := rule.SharedFrom.Targets; shared.Owner && len(from) == 1 {
			shared.Level = strings.TrimSpace(rule.AccessLevel)
			shared.FromKind, shared.FromName = from[0].XMLName.Local, strings.TrimSpace(from[0].Value)
		}
		if len(rule.SharedTo.Targets) == 0 {
			out = append(out, shared)
		}
		for _, target := range rule.SharedTo.Targets {
			shared.Kind, shared.Name = target.XMLName.Local, strings.TrimSpace(target.Value)
			out = append(out, shared)
			if object == "Account" && shared.Owner && (shared.Level == "Edit" || shared.Level == "Read") {
				// A child grant follows AccountId. It is not a rule on the child's owner.
				add := func(child, level string) {
					if level = strings.TrimSpace(level); level == "Read" || level == "Edit" {
						grant := shared
						grant.Object, grant.Level = child+".AccountId", level
						out = append(out, grant)
					}
				}
				add("Case", rule.AccountSettings.Case)
				add("Contact", rule.AccountSettings.Contact)
				add("Opportunity", rule.AccountSettings.Opportunity)
			}
		}
	}
	return out
}

// SetupRecordMetadataFiles includes only declared package views. The same paths
// feed runtime snapshots, so later disk changes cannot replace captured bodies.
func SetupRecordMetadataFiles(p project.Project) []string {
	owners := setupRecordMetadataOwners(p)
	paths := make([]string, 0, len(owners))
	for path := range owners {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// setupRecordMetadataOwners maps each declared file to its package view. The
// root project owns "" and a dependency or shim owns its kind and namespace.
func setupRecordMetadataOwners(p project.Project) map[string]string {
	files := make(map[string]string)
	seen := make(map[*project.Project]bool)
	var visit func(*project.Project, string)
	visit = func(current *project.Project, owner string) {
		if current == nil || seen[current] {
			return
		}
		seen[current] = true
		lists := [][]string{current.BusinessHoursSettingsFiles, current.SharingSettingsFiles, current.SharingSetFiles, current.OwnerSharingRuleFiles, current.AutoResponseRuleFiles, current.ApprovalProcessFiles, current.AssignmentRuleFiles, current.MatchingRuleFiles, current.PlatformEventChannelMemberFiles, current.DuplicateRuleFiles}
		if len(current.AutoResponseRuleFiles) > 0 {
			lists = append(lists, current.EmailTemplateFiles)
		}
		for _, list := range lists {
			for _, path := range list {
				if _, exists := files[path]; !exists {
					files[path] = owner
				}
			}
		}
		for _, dep := range current.ManagedPackageDependencies {
			if dep.Status == "loaded" {
				visit(dep.Project, "dependency:"+dep.Namespace)
			}
		}
		for _, shim := range current.PackageShims {
			if shim.Status == "loaded" {
				visit(shim.Project, "shim:"+shim.Namespace)
			}
		}
	}
	visit(&p, "")
	return files
}

func applySetupRecordMetadata(org *storage.OrgState, p project.Project, readMetadata func(string) ([]byte, error)) error {
	if org == nil {
		return nil
	}
	owners := setupRecordMetadataOwners(p)
	paths := SetupRecordMetadataFiles(p)
	if len(paths) == 0 {
		return nil
	}
	// Native MD01/ST01: deployed rules sit beside the org's default rules.
	for _, path := range paths {
		lower := strings.ToLower(path)
		if strings.HasSuffix(lower, ".duplicaterule-meta.xml") || strings.HasSuffix(lower, ".duplicaterule") {
			storage.EnsureDefaultDuplicateRules(org)
			break
		}
	}
	staged := *org
	staged.Metadata.ChangeEventEntities = append([]string(nil), org.Metadata.ChangeEventEntities...)
	staged.Metadata.SharingSets, staged.Metadata.SharingRules = nil, nil
	staged.Objects = maps.Clone(org.Objects)
	if staged.Objects == nil {
		staged.Objects = make(map[string]storage.ObjectState)
	}
	staged.IDSequences = maps.Clone(org.IDSequences)
	if staged.IDSequences == nil {
		staged.IDSequences = make(map[string]uint64)
	}
	for _, name := range []string{"BusinessHours", "DuplicateRule", "AssignmentRule", "ProcessDefinition"} {
		if state, exists := org.Objects[name]; exists {
			staged.Objects[name] = state.Clone()
		}
		storage.EnsureStandardObject(&staged, name)
	}
	generator := storage.NewStandardIDGenerator()
	generator.Sequences = staged.IDSequences
	// Assignment metadata uses the local runtime identity range.
	assignmentIDs := storage.NewRuntimeIDGeneratorForOrg(&staged)
	assignmentIDs.Sequences = staged.IDSequences
	for _, path := range paths {
		body, err := readMetadata(path)
		if err != nil {
			return fmt.Errorf("load setup metadata %s: %w", path, err)
		}
		lower := strings.ToLower(path)
		if strings.HasSuffix(lower, ".autoresponserules-meta.xml") || strings.HasSuffix(lower, ".autoresponserules") || strings.HasSuffix(lower, ".email-meta.xml") || strings.HasSuffix(lower, ".email") {
			continue // Captured for the auto-response loader, not setup rows.
		}
		if strings.HasSuffix(lower, ".platformeventchannelmember-meta.xml") || strings.HasSuffix(lower, ".platformeventchannelmember") {
			if err := applyChangeEventChannelMember(&staged, body); err != nil {
				return fmt.Errorf("load PlatformEventChannelMember metadata %s: %w", path, err)
			}
			continue
		}
		if strings.HasSuffix(lower, ".approvalprocess-meta.xml") || strings.HasSuffix(lower, ".approvalprocess") {
			var definition struct {
				XMLName     xml.Name `xml:"ApprovalProcess"`
				Active      bool     `xml:"active"`
				AllowRecall bool     `xml:"allowRecall"`
				Label       string   `xml:"label"`
				Allowed     []struct {
					Type string `xml:"type"`
				} `xml:"allowedSubmitters"`
				RecordEditability string `xml:"recordEditability"`
				Steps             []struct {
					AllowDelegate  *bool `xml:"allowDelegate"`
					RejectBehavior struct {
						Type string `xml:"type"`
					} `xml:"rejectBehavior"`
					Assigned struct {
						Approvers []struct {
							Name string `xml:"name"`
							Type string `xml:"type"`
						} `xml:"approver"`
						Multiple string `xml:"whenMultipleApprovers"`
					} `xml:"assignedApprover"`
					Criteria         *struct{}  `xml:"entryCriteria"`
					ApprovalActions  []struct{} `xml:"approvalActions"`
					RejectionActions []struct{} `xml:"rejectionActions"`
				} `xml:"approvalStep"`
				InitialActions []struct {
					Actions []struct {
						Name string `xml:"name"`
						Type string `xml:"type"`
					} `xml:"action"`
				} `xml:"initialSubmissionActions"`
				ApprovalActions    []struct{} `xml:"finalApprovalActions"`
				RejectionActions   []struct{} `xml:"finalRejectionActions"`
				RecallActions      []struct{} `xml:"recallActions"`
				FinalApprovalLock  *bool      `xml:"finalApprovalRecordLock"`
				FinalRejectionLock *bool      `xml:"finalRejectionRecordLock"`
				Criteria           struct {
					Formula string `xml:"formula"`
					Items   []struct {
						Field     string `xml:"field"`
						Operation string `xml:"operation"`
						Value     string `xml:"value"`
					} `xml:"criteriaItems"`
				} `xml:"entryCriteria"`
			}
			if err := xml.Unmarshal(body, &definition); err != nil {
				return fmt.Errorf("load ApprovalProcess metadata %s: %w", path, err)
			}
			fullName := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), ".approvalProcess-meta.xml"), ".approvalProcess")
			object, name, ok := strings.Cut(fullName, ".")
			if !ok || object == "" || name == "" {
				return fmt.Errorf("load ApprovalProcess metadata %s: expected object and developer name", path)
			}
			state := "Inactive"
			if definition.Active {
				state = "Active"
			}
			criteria := strings.TrimSpace(definition.Criteria.Formula)
			if len(definition.Criteria.Items) != 0 || criteria == "" {
				criteria = "unsupported"
			}
			routing := "unsupported"
			if len(definition.Allowed) == 1 && strings.EqualFold(definition.Allowed[0].Type, "owner") &&
				len(definition.Steps) == 1 && strings.EqualFold(definition.RecordEditability, "AdminOnly") &&
				len(definition.ApprovalActions) == 0 &&
				len(definition.RejectionActions) == 0 && len(definition.RecallActions) == 0 &&
				definition.FinalApprovalLock != nil && !*definition.FinalApprovalLock &&
				definition.FinalRejectionLock != nil && !*definition.FinalRejectionLock {
				step := definition.Steps[0]
				if step.AllowDelegate != nil && !*step.AllowDelegate && len(step.Assigned.Approvers) == 1 &&
					step.Criteria == nil && len(step.ApprovalActions) == 0 && len(step.RejectionActions) == 0 {
					approver := step.Assigned.Approvers[0]
					adhoc := approver.Name == "" && strings.EqualFold(approver.Type, "adhoc")
					if len(definition.InitialActions) == 0 && strings.EqualFold(step.RejectBehavior.Type, "RejectRequest") &&
						strings.EqualFold(step.Assigned.Multiple, "FirstResponse") {
						switch {
						case strings.EqualFold(approver.Name, "Owner") && strings.EqualFold(approver.Type, "relatedUserField"):
							routing = "owner"
						case adhoc:
							routing = "adhoc"
						}
					}
					// NATIVE save_ends_values/org.tsv:38-40 istest 62.0. A single
					// initial field update and one equality on the submitted row.
					if adhoc && !definition.AllowRecall && step.RejectBehavior.Type == "" && step.Assigned.Multiple == "" &&
						len(definition.InitialActions) == 1 && len(definition.InitialActions[0].Actions) == 1 &&
						len(definition.Criteria.Items) == 1 && definition.Criteria.Formula == "" {
						action, item := definition.InitialActions[0].Actions[0], definition.Criteria.Items[0]
						if action.Type == "FieldUpdate" && action.Name != "" && item.Operation == "equals" &&
							strings.HasPrefix(item.Field, object+".") && item.Value != "" {
							routing = "initialFieldUpdate"
						}
					}
				}
			}
			// Only the root project's definitions are captured shapes. A package
			// view keeps its own row and never routes locally.
			owner := owners[path]
			if owner != "" {
				routing = "unsupported"
			}
			fields := map[string]storage.Value{"DeveloperName": storage.StringValue(name), "Name": storage.StringValue(definition.Label), "State": storage.StringValue(state), "TableEnumOrId": storage.StringValue(object), "Type": storage.StringValue("Approval"), "GladeApprovalCriteria": storage.StringValue(criteria), "GladeApprovalRouting": storage.StringValue(routing), "GladeApprovalPackage": storage.StringValue(owner), "GladeApprovalRecall": storage.StringValue(strconv.FormatBool(definition.AllowRecall))}
			if routing == "initialFieldUpdate" {
				item := definition.Criteria.Items[0]
				fields["GladeApprovalEntryField"] = storage.StringValue(strings.TrimPrefix(item.Field, object+"."))
				fields["GladeApprovalEntryValue"] = storage.StringValue(item.Value)
				fields["GladeApprovalUpdate"] = storage.StringValue(definition.InitialActions[0].Actions[0].Name)
			}
			if err := upsertSetupMetadataRecord(&staged, &generator, "ProcessDefinition", fields, []string{"DeveloperName", "TableEnumOrId", "GladeApprovalPackage"}); err != nil {
				return err
			}
			continue
		}
		if strings.HasSuffix(lower, ".assignmentrules-meta.xml") || strings.HasSuffix(lower, ".assignmentrules") {
			var document struct {
				XMLName xml.Name `xml:"AssignmentRules"`
				Rules   []struct {
					Name   string `xml:"fullName"`
					Active bool   `xml:"active"`
				} `xml:"assignmentRule"`
			}
			if err := xml.Unmarshal(body, &document); err != nil {
				return fmt.Errorf("load AssignmentRule metadata %s: %w", path, err)
			}
			object := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), ".assignmentRules-meta.xml"), ".assignmentRules")
			for _, rule := range document.Rules {
				if strings.TrimSpace(rule.Name) == "" {
					return fmt.Errorf("load AssignmentRule metadata %s: missing fullName", path)
				}
				fields := map[string]storage.Value{"Name": storage.StringValue(rule.Name), "SobjectType": storage.StringValue(object), "Active": storage.BooleanValue(rule.Active)}
				if err := upsertSetupMetadataRecord(&staged, &assignmentIDs, "AssignmentRule", fields, []string{"Name", "SobjectType"}); err != nil {
					return err
				}
			}
			continue
		}
		if strings.HasSuffix(lower, ".matchingrule-meta.xml") || strings.HasSuffix(lower, ".matchingrule") {
			continue // Matching declarations are installed by the automation loader.
		}
		if base := strings.ToLower(filepath.Base(path)); base == "sharing.settings-meta.xml" || base == "sharing.settings" {
			if owners[path] != "" {
				continue // Org-wide settings come from the root project only.
			}
			var settings struct {
				KeepManualSharesOnTransfer *bool `xml:"enableKeepManualSharesOnTransfer"`
				ExternalSharingModel       *bool `xml:"enableExternalSharingModel"`
			}
			if err := xml.Unmarshal(body, &settings); err != nil {
				return fmt.Errorf("load SharingSettings metadata %s: %w", path, err)
			}
			if settings.KeepManualSharesOnTransfer != nil {
				staged.Metadata.KeepManualSharesOnTransfer = *settings.KeepManualSharesOnTransfer
			}
			staged.Metadata.ExternalSharingModelOff = settings.ExternalSharingModel != nil && !*settings.ExternalSharingModel
			continue
		}
		if strings.HasSuffix(lower, ".sharingset-meta.xml") || strings.HasSuffix(lower, ".sharingset") {
			if owners[path] != "" {
				continue // As the sharing settings, sharing sets belong to the org.
			}
			var set sharingSetXML
			if err := xml.Unmarshal(body, &set); err != nil {
				// Some object is shared, and it is not known which.
				staged.Metadata.SharingSets = append(staged.Metadata.SharingSets, storage.SharingSetMapping{})
				continue
			}
			for _, mapping := range set.Mappings {
				staged.Metadata.SharingSets = append(staged.Metadata.SharingSets, storage.SharingSetMapping{
					Profiles: set.Profiles, Object: withoutNamespaceToken(mapping.Object), ObjectField: withoutNamespaceToken(mapping.ObjectField),
					UserField: strings.TrimSpace(mapping.UserField), AccessLevel: strings.TrimSpace(mapping.AccessLevel),
				})
			}
			continue
		}
		if strings.HasSuffix(lower, ".sharingrules-meta.xml") || strings.HasSuffix(lower, ".sharingrules") {
			object := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), ".sharingRules-meta.xml"), ".sharingRules")
			staged.Metadata.SharingRules = append(staged.Metadata.SharingRules, sharingRuleTargets(withoutNamespaceToken(object), body)...)
			continue
		}
		if strings.HasSuffix(lower, ".duplicaterule-meta.xml") || strings.HasSuffix(lower, ".duplicaterule") {
			var rule duplicateRuleRecordXML
			if err := xml.Unmarshal(body, &rule); err != nil {
				return fmt.Errorf("load DuplicateRule metadata %s: %w", path, err)
			}
			fullName := trimKnownSuffix(trimKnownSuffix(filepath.Base(path), ".duplicateRule-meta.xml"), ".duplicateRule")
			object, name, ok := strings.Cut(fullName, ".")
			if !ok || object == "" || name == "" {
				return fmt.Errorf("load DuplicateRule metadata %s: expected object and developer name", path)
			}
			subtype := ""
			if strings.EqualFold(object, "PersonAccount") {
				object, subtype = "Account", "PersonAccount"
			}
			fields := map[string]storage.Value{"DeveloperName": storage.StringValue(name), "MasterLabel": storage.StringValue(rule.Label), "SobjectType": storage.StringValue(object)}
			if subtype != "" {
				fields["SobjectSubtype"] = storage.StringValue(subtype)
			}
			if rule.Active != nil {
				fields["IsActive"] = storage.BooleanValue(*rule.Active)
			}
			if err := upsertSetupMetadataRecord(&staged, &generator, "DuplicateRule", fields, []string{"DeveloperName", "SobjectType", "SobjectSubtype"}); err != nil {
				return err
			}
			continue
		}
		var settings businessHoursSettingsXML
		if err := xml.Unmarshal(body, &settings); err != nil {
			return fmt.Errorf("load BusinessHours metadata %s: %w", path, err)
		}
		for _, hours := range settings.Hours {
			if strings.TrimSpace(hours.Name) == "" {
				return fmt.Errorf("load BusinessHours metadata %s: missing name", path)
			}
			fields := map[string]storage.Value{"Name": storage.StringValue(hours.Name), "TimeZoneSidKey": storage.StringValue(hours.TimeZone)}
			if hours.Active != nil {
				fields["IsActive"] = storage.BooleanValue(*hours.Active)
			}
			if hours.Default != nil {
				fields["IsDefault"] = storage.BooleanValue(*hours.Default)
				if *hours.Default {
					state := staged.Objects["BusinessHours"]
					for id, record := range state.Records {
						if record.Fields["IsDefault"].Boolean {
							record = record.Clone()
							record.Fields["IsDefault"] = storage.BooleanValue(false)
							state.PutRecord(id, record)
						}
					}
					staged.Objects["BusinessHours"] = state
				}
			}
			for _, field := range hours.Fields {
				for _, day := range []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"} {
					for _, bound := range []string{"StartTime", "EndTime"} {
						name := day + bound
						if strings.EqualFold(field.XMLName.Local, name) && strings.TrimSpace(field.Value) != "" {
							fields[name] = storage.StringValue(strings.TrimSpace(field.Value))
						}
					}
				}
			}
			if err := upsertSetupMetadataRecord(&staged, &generator, "BusinessHours", fields, []string{"Name"}); err != nil {
				return err
			}
		}
	}
	for _, name := range []string{"BusinessHours", "DuplicateRule", "AssignmentRule", "ProcessDefinition"} {
		org.Objects[name] = staged.Objects[name]
		storage.RebuildObjectIndexes(org, name)
	}
	org.Metadata.ChangeEventEntities = staged.Metadata.ChangeEventEntities
	org.Metadata.KeepManualSharesOnTransfer = staged.Metadata.KeepManualSharesOnTransfer
	org.Metadata.ExternalSharingModelOff = staged.Metadata.ExternalSharingModelOff
	org.Metadata.SharingSets = staged.Metadata.SharingSets
	org.Metadata.SharingRules = staged.Metadata.SharingRules
	org.IDSequences = generator.Sequences
	org.ClearRuntimeSchemaStamp()
	return nil
}

func upsertSetupMetadataRecord(org *storage.OrgState, generator *storage.IDGenerator, object string, fields map[string]storage.Value, keys []string) error {
	state := org.Objects[object]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	var selected storage.ID
	for id, record := range state.Records {
		if record.System.IsDeleted {
			continue
		}
		match := true
		for _, key := range keys {
			if !strings.EqualFold(record.Fields[key].String, fields[key].String) {
				match = false
				break
			}
		}
		if match && (selected == "" || id < selected) {
			selected = id
		}
	}
	if selected == "" {
		for {
			id, err := generator.Next(object)
			if err != nil {
				return err
			}
			if _, _, exists := storage.LookupRecordByID(state.Records, id); !exists {
				selected = id
				break
			}
		}
	}
	record := state.Records[selected].Clone()
	record.ID, record.Object = selected, object
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	record.Fields["Id"] = storage.IDValue(selected)
	for name, value := range fields {
		record.Fields[name] = value
	}
	state.PutRecord(selected, record)
	org.Objects[object] = state
	return nil
}
