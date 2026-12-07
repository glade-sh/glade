package vm

import (
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

// Some entities have searchable metadata even when the org has no record
// storage for them. Add their rows to the private search view.
func (vm *VM) addSOSLEntityDefinitions(entities *storage.ObjectState) {
	add := func(name, label string) {
		id := storage.ID(name)
		if _, exists := entities.Records[id]; exists {
			return
		}
		// Explicit schema rows can be stored under a separate record ID.
		for _, explicit := range vm.Org.Objects["EntityDefinition"].Records {
			if strings.EqualFold(explicit.Fields["QualifiedApiName"].String, name) {
				return
			}
		}
		row := soql.VirtualEntityDefinitionRecord(storage.ObjectDefinition{APIName: name, Label: label})
		entities.PutRecord(id, row)
	}
	// These event entities were returned by EntityDefinition label searches,
	// including at source APIs predating their global-describe entries.
	for _, base := range []string{
		"Account", "AccountCleanInfo", "AccountContactRole", "Contact", "ContentVersion",
		"Contract", "ProcessInstance", "ProcessInstanceStep", "Product2", "Quote",
		"QuoteLineItem", "WorkAccess",
	} {
		parent, present := entities.Records[storage.ID(base)]
		name := base + "ChangeEvent"
		if !present || !vm.Org.AllowsStandardObject(name) {
			continue
		}
		_, label, listed := vm.listedChangeEventDefinition(name)
		if !listed {
			// The Quote events are present when the parent feature is enabled.
			label = parent.Fields["Label"].String + " Change Event"
		}
		add(name, label)
	}
	// Quote template data also exists in a plain Developer org with Quotes off.
	_, quotes := entities.Records["Quote"]
	if quotes || vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		add("QuoteTemplateRichTextData", "Quote Template Rich Text Data")
	}
}

// These three prefixes returned fewer rows than LIMIT in the Quotes-enabled
// Developer capture. Their standard candidates are the plain Developer
// inventory plus the entities exposed by the Quotes setting.
func usesCapturedSOSLEntityInventory(org *storage.OrgState, patterns []sosl.SearchTerm) bool {
	if len(patterns) != 1 || !patterns[0].Prefix {
		return false
	}
	switch strings.ToLower(patterns[0].Text) {
	case "quote", "account", "acc":
	default:
		return false
	}
	features := org.ResolvedFeaturesReadOnly()
	return len(features) == 2 && org.HasFeatureReadOnly(project.StandardFieldEditionDeveloper) && org.HasFeatureReadOnly("Quotes")
}

func inCapturedSOSLEntityInventory(name string) bool {
	switch strings.ToLower(name) {
	case "quote", "quotechangeevent", "quotedocument", "quotefeed", "quotehistory",
		"quotelineitem", "quotelineitemchangeevent", "quotelineitemhistory", "quoteshare":
		return true
	default:
		return storage.PlainDeveloperObjectPresent(name, storage.PlainDeveloperAnyRoute)
	}
}

// Native entity_definition_sosl observations sort names after LIMIT. They
// establish precedence between the returned entities and other matching
// labels, but no relative order inside either set. Keep API name order as
// the tie breaker and retain all candidates for other limits and WHEREs.
var entityDefinitionLabelWindows = map[string]map[string]bool{
	"cont": {
		"Contact": true, "ContactChangeEvent": true, "ContactFeed": true, "ContactHistory": true, "ContactShare": true,
		"ContentDocument": true, "ContentVersion": true, "ContentVersionChangeEvent": true, "ContentVersionHistory": true,
		"Contract": true, "ContractChangeEvent": true, "ContractContactRole": true, "ContractFeed": true, "ContractHistory": true, "ContractStatus": true,
	},
	"pro": {
		"ProcessDefinition": true, "ProcessInstance": true, "ProcessInstanceChangeEvent": true, "ProcessInstanceHistory": true,
		"ProcessInstanceStep": true, "ProcessInstanceStepChangeEvent": true, "ProcessNode": true,
		"Product2": true, "Product2ChangeEvent": true, "Product2Feed": true, "Product2History": true, "ProductEntitlementTemplate": true,
		"ProductServiceCampaignItemStatus": true, "ProductServiceCampaignStatus": true, "Profile": true,
	},
}

func orderSOSLEntityDefinitions(records []storage.Record, prefix string) {
	first := entityDefinitionLabelWindows[strings.ToLower(prefix)]
	if first == nil {
		return
	}
	sort.SliceStable(records, func(i, j int) bool {
		return first[records[i].Fields["QualifiedApiName"].String] && !first[records[j].Fields["QualifiedApiName"].String]
	})
}
