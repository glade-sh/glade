package vm

import (
	_ "embed"
	"encoding/json"
	"maps"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

// Some entities have searchable metadata even when the org has no record
// storage for them. Add their rows to the private search view.
func (vm *VM) addSOSLEntityDefinitions(entities *storage.ObjectState) {
	add := func(name, label string, changeEvent bool) {
		id := storage.ID(name)
		if _, explicit := vm.Org.Objects["EntityDefinition"].Records[id]; explicit {
			return
		}
		// Explicit schema rows can be stored under a separate record ID.
		for _, explicit := range vm.Org.Objects["EntityDefinition"].Records {
			if strings.EqualFold(explicit.Fields["QualifiedApiName"].String, name) {
				return
			}
		}
		row, exists := entities.Records[id]
		if !exists {
			row = soql.VirtualEntityDefinitionRecord(storage.ObjectDefinition{APIName: name, Label: label})
		} else if hasSuffixFold(name, "__ChangeEvent") && storage.IsChangeEventObject(vm.Org.Objects[name].Definition) && row.Fields["Label"].String == name {
			// Trigger registration and CDC use the API name in the installed
			// schema. Search uses the same generated label before and after installation.
			row.Fields["Label"] = storage.StringValue(label)
			row.Fields["MasterLabel"] = storage.StringValue(label)
		}
		row.Fields["IsQueryable"] = storage.BooleanValue(false)
		row.Fields["IsSearchable"] = storage.BooleanValue(false)
		if _, known := row.Fields["IsCustomizable"]; !known {
			row.Fields["IsCustomizable"] = storage.BooleanValue(false)
		}
		if _, err := strconv.ParseBool(vm.Org.Objects[name].Definition.Metadata["triggerable"]); err != nil {
			row.Fields["IsTriggerable"] = storage.BooleanValue(changeEvent)
			row.Fields["IsApexTriggerable"] = row.Fields["IsTriggerable"]
		}
		row.Fields["IsRetrieveable"] = storage.BooleanValue(changeEvent)
		entities.PutRecord(id, row)
	}
	for _, name := range []string{"Account", "Quote"} {
		id := storage.ID(name)
		row, ok := entities.Records[id]
		if _, supplied := vm.Org.Objects["EntityDefinition"].Records[id]; ok && !supplied {
			row.Fields["IsSearchable"] = storage.BooleanValue(true)
			if _, known := row.Fields["IsCustomizable"]; !known {
				row.Fields["IsCustomizable"] = storage.BooleanValue(true)
			}
			row.Fields["IsRetrieveable"] = storage.BooleanValue(true)
			entities.PutRecord(id, row)
		}
	}
	// These event entities were returned by EntityDefinition label searches,
	// including at source APIs predating their global-describe entries.
	for _, base := range soslEntityCatalog.ChangeEventParents {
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
		add(name, label, true)
	}
	if vm.Org.HasFeatureReadOnly("NetworksEnabled") && usesDeveloperQuoteSearchInventory(vm.Org) {
		for name, object := range vm.Org.Objects {
			if !hasSuffixFold(name, "__c") || storage.IsCustomSettingDefinition(object.Definition) {
				continue
			}
			if event, label, ok := vm.listedChangeEventDefinition(storage.ChangeEventAPIName(name)); ok {
				add(event, label, true)
			}
		}
	}
	// Quote template data also exists in a plain Developer org with Quotes off.
	_, quotes := entities.Records["Quote"]
	if quotes || vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		add("QuoteTemplateRichTextData", "Quote Template Rich Text Data", false)
	}
}

// A metadata search numbers its result rows in base 62 and appends the
// standard Salesforce ID checksum. Row 36 ends in a, and row 62 in 10.
func entitySearchResultID(position int) string {
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	id := []byte("4ie000000000000")
	for i := len(id) - 1; position > 0; i-- {
		id[i] = digits[position%len(digits)]
		position /= len(digits)
	}
	return storage.ID18(string(id))
}

func (vm *VM) assignEntitySearchResultIDs(rows []Value, objectName string) {
	explicit := vm.Org.Objects[objectName].Records
	reserved := make(map[storage.ID]bool, len(explicit))
	for id := range explicit {
		reserved[storage.IDIdentityKey(id)] = true
	}
	// Use slots past the result window for collisions so every other
	// synthesized row keeps its positional identity.
	next := len(rows)
	for position, row := range rows {
		if reserved[storage.IDIdentityKey(sObjectIDFromFields(row.Fields))] {
			continue
		}
		resultID := entitySearchResultID(position)
		for reserved[storage.IDIdentityKey(storage.ID(resultID))] {
			resultID = entitySearchResultID(next)
			next++
		}
		row.Fields["Id"] = platformScalar("Id", resultID)
	}
}

func usesDeveloperQuoteSearchInventory(org *storage.OrgState) bool {
	if !org.HasFeatureReadOnly(project.StandardFieldEditionDeveloper) || !org.HasFeatureReadOnly("Quotes") {
		return false
	}
	for _, feature := range org.ResolvedFeaturesReadOnly() {
		switch feature {
		case project.StandardFieldEditionDeveloper, "Quotes", "Communities", "NetworksEnabled":
		default:
			return false
		}
	}
	return true
}

// The acc* and Quote* scans exhausted their standard candidates below
// LIMIT 30. For these labels, use the observed inventory across query routes;
// project entities and explicit metadata remain eligible.
func inDeveloperSearchInventory(name, label string, networks bool, entries map[string]entitySearchEntry) bool {
	if strings.Contains(name, "__") {
		return true
	}
	lower := strings.ToLower(label)
	surveyed := strings.HasPrefix(lower, "acc") || strings.HasPrefix(lower, "quote")
	if networks {
		// The complete Networks-enabled windows also cover these standard
		// label prefixes. Project-defined metadata can add matching rows.
		surveyed = surveyed || strings.HasPrefix(lower, "cont") || strings.HasPrefix(lower, "pro") || strings.HasPrefix(lower, "change") || strings.HasPrefix(lower, "template")
	}
	_, listed := entries[name]
	return !surveyed || listed
}

// Inspect the object definition before the virtual EntityDefinition row
// substitutes the API name for an omitted label.
func hasProjectEntitySearchLabel(definition storage.ObjectDefinition) bool {
	if definition.Label == "" {
		return false
	}
	standard, known := storage.StandardObjectDefinition(definition.APIName)
	return known && definition.Label != standard.Label
}

// Extend the private metadata table with the observed searchable entities
// missing from the record catalog. Explicit records can use a separate ID.
func (vm *VM) addDeveloperSearchMetadata(entities *storage.ObjectState, entries map[string]entitySearchEntry) {
	explicit := make(map[string]bool)
	for _, row := range vm.Org.Objects["EntityDefinition"].Records {
		explicit[strings.ToLower(row.Fields["QualifiedApiName"].String)] = true
	}
	for name, entry := range entries {
		id := storage.ID(name)
		if _, stored := vm.Org.Objects["EntityDefinition"].Records[id]; stored || explicit[strings.ToLower(name)] || isCustomSchemaName(name) {
			continue
		}
		definition := vm.Org.Objects[name].Definition
		row, exists := entities.Records[id]
		if !exists {
			row = soql.VirtualEntityDefinitionRecord(storage.ObjectDefinition{APIName: name, Label: entry.Label})
		} else if row.Fields["Label"].String == entry.Label || hasProjectEntitySearchLabel(definition) {
			continue
		}
		row.Fields["Label"] = storage.StringValue(entry.Label)
		entities.PutRecord(id, row)
	}
}

// The French scratch capture searched translated object labels. Keep its
// catalog in the metadata search view, independent of the describe route.
func (vm *VM) frenchEntitySearchCatalog() map[string]entitySearchEntry {
	if !vm.Org.HasFeatureReadOnly("NetworksEnabled") || !strings.EqualFold(vm.currentUserInfoField("LanguageLocaleKey", ""), "fr") {
		return nil
	}
	switch vm.currentUserProfileName(vm.fieldPermissionPrincipal()) {
	case "Standard User":
		return soslEntityCatalog.French
	case "System Administrator":
		return soslEntityCatalog.FrenchAdministrator
	}
	return nil
}

func (vm *VM) entityLabelSearchVisible(name string) bool {
	if storage.IsGeneratedShareObject(vm.Org.Objects[name].Definition) {
		return false
	}
	// The Network setting exposes AccountBrand and its share, subject to
	// read access to their parent. Project entities follow their own CRUD.
	if parent := strings.TrimSuffix(name, "Share"); parent == "AccountBrand" {
		return vm.Org.HasFeatureReadOnly("NetworksEnabled") && vm.currentUserObjectPermission(parent, "isAccessible")
	}
	return !isCustomSchemaName(name) || vm.currentUserObjectPermission(name, "isAccessible")
}

func observedEntitySearchPrefix(label string) bool {
	label = strings.ToLower(label)
	return strings.HasPrefix(label, "acc") || strings.HasPrefix(label, "cont") ||
		strings.HasPrefix(label, "pro") || strings.HasPrefix(label, "quote")
}

func explicitEntitySearchOperator(expr *sosl.SearchExpression) bool {
	if expr.Operator == "TERM" {
		return false
	}
	return !expr.Implicit || explicitEntitySearchOperator(expr.Left) || explicitEntitySearchOperator(expr.Right)
}

// Earlier captures established membership, after sorting, in the first
// 15 cont* and pro* results. Outside the org shapes with measured ordering,
// preserve that precedence and the existing order inside each group.
func orderLegacyEntityLabelWindow(records []storage.Record, prefix string) {
	prefix = strings.ToLower(prefix)
	if prefix != "cont" && prefix != "pro" {
		return
	}
	inWindow := func(record storage.Record) bool {
		entry, ok := soslEntityCatalog.English[record.Fields["QualifiedApiName"].String]
		return ok && entry.Rank <= 15 && strings.HasPrefix(strings.ToLower(entry.Label), prefix)
	}
	sort.SliceStable(records, func(i, j int) bool {
		return inWindow(records[i]) && !inWindow(records[j])
	})
}

func orderSOSLEntityDefinitions(records []storage.Record, entries map[string]entitySearchEntry) {
	sort.SliceStable(records, func(i, j int) bool {
		a := entries[records[i].Fields["QualifiedApiName"].String].Rank
		b := entries[records[j].Fields["QualifiedApiName"].String].Rank
		return a != 0 && (b == 0 || a < b)
	})
}

// A metadata search can see entities that have no record storage. Native
// captures establish the label and relative order within each result group.
// Equal ranks retain the existing QualifiedApiName order across groups.
type entitySearchEntry struct {
	Rank  int    `json:"rank"`
	Label string `json:"label"`
}

// The searchable catalog describes label matches. Its rows need no backing record storage.
//
//go:embed sosl_entity_catalog.json
var soslEntityCatalogJSON []byte

type entitySearchCatalog struct {
	ChangeEventParents  []string                     `json:"changeEventParents"`
	English             map[string]entitySearchEntry `json:"english"`
	EnglishNetworks     map[string]entitySearchEntry `json:"englishNetworksAdditions"`
	French              map[string]entitySearchEntry `json:"french"`
	FrenchAdministrator map[string]entitySearchEntry `json:"frenchAdministratorAdditions"`
}

var soslEntityCatalog = func() entitySearchCatalog {
	var catalog entitySearchCatalog
	if err := json.Unmarshal(soslEntityCatalogJSON, &catalog); err != nil {
		panic("invalid embedded SOSL entity catalog: " + err.Error())
	}
	// The wider search windows were measured with NetworksEnabled. Preserve
	// the baseline catalog for orgs with Networks disabled.
	network := maps.Clone(catalog.English)
	maps.Copy(network, catalog.EnglishNetworks)
	catalog.EnglishNetworks = network
	// The administrator sees the French inventory plus two additional entries.
	admin := maps.Clone(catalog.French)
	maps.Copy(admin, catalog.FrenchAdministrator)
	catalog.FrenchAdministrator = admin
	return catalog
}()
