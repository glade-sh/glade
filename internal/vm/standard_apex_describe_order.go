package vm

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) capturedHistoricalNetworkAPI() string {
	saved, err := apexversion.NormalizeSource(vm.currentMethod.SavedAPIVersion)
	if err == nil && apexversion.Before(saved, apexversion.MinSourceMajor) &&
		!vm.currentTrigger && len(vm.currentMethod.triggerLocalMethods) == 0 &&
		vm.Org != nil && vm.Org.Namespace == "" && vm.currentCallerNamespace() == "" &&
		vm.Org.HasFeatureReadOnly("NetworksEnabled") && vm.Org.HasFeatureReadOnly("Communities") &&
		usesDeveloperQuoteSearchInventory(vm.Org) && vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator" {
		return saved
	}
	return ""
}

func (vm *VM) capturedFieldMapAPI(object string) string {
	if strings.EqualFold(object, "Network") {
		if api := "saved/" + vm.capturedHistoricalNetworkAPI(); storage.CapturedApexDescribeOrder(object, api).HasObservations() {
			return api
		}
	}
	return vm.capturedApexDescribeAPI(object)
}

// isolatedCommerceDescribeEdition recognizes the two captured Commerce-enabled
// scratch configurations from b5b9_probe and standard_industries_schema.
func (vm *VM) isolatedCommerceDescribeEdition() string {
	if vm.Org == nil || vm.Org.Namespace != "" {
		return ""
	}
	features := vm.Org.ResolvedFeaturesReadOnly()
	for _, edition := range []string{project.StandardFieldEditionDeveloper, project.StandardFieldEditionEnterprise} {
		if slices.Equal(features, []string{"B2BCommerce", "CommerceEnabled", "Communities", "NetworksEnabled", edition}) {
			return edition
		}
	}
	return ""
}

func (vm *VM) capturedApexDescribeAPI(object string) string {
	if strings.EqualFold(object, "PricebookEntry") {
		if !(apexversion.Range{Since: 50, Until: 55}).Allows(vm.currentMethod.APIVersion) ||
			vm.Org == nil || vm.Org.Namespace != "" || vm.currentCallerNamespace() != "" || vm.currentTrigger ||
			!vm.describeAsEnglishUSAdministrator() {
			return ""
		}
		features := vm.Org.ResolvedFeaturesReadOnly()
		if slices.Equal(features, []string{"B2BCommerce", "CommerceEnabled", "Communities", "ContactsToMultipleAccounts",
			"MiddleNameEnabled", "NetworksEnabled", "OrderManagement", "OrderManagementEnabled", "PublicSectorAccess",
			project.StandardFieldEditionEnterprise}) {
			return vm.currentMethod.APIVersion
		}
		if edition := vm.isolatedCommerceDescribeEdition(); edition != "" &&
			(vm.inTopLevelAnonymousSource() || edition == project.StandardFieldEditionDeveloper && vm.testContext != nil) {
			return vm.currentMethod.APIVersion
		}
		return ""
	}
	if strings.EqualFold(object, "Network") {
		if vm.Org != nil && vm.Org.HasFeature("NetworksEnabled") {
			return vm.currentSourceExecutionPolicy().APIVersion
		}
		return ""
	}
	if vm.testContext == nil || vm.currentMethod.ClassName == "" || vm.currentTrigger ||
		vm.Org == nil || vm.Org.Namespace != "" {
		return ""
	}
	if strings.EqualFold(object, "WebStore") {
		if !vm.Org.HasFeature(project.StandardFieldEditionDeveloper) ||
			!vm.Org.HasFeature("B2BCommerce") || !vm.Org.HasFeature("Communities") || !vm.Org.HasFeature("CommerceEnabled") {
			return ""
		}
	} else if !vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		return ""
	}
	return vm.currentSourceExecutionPolicy().APIVersion
}

// The saved Lead and Order field maps at APIs 50–68 traverse the available
// fields in the same sequence as the plain Developer API 62 describe catalog.
func (vm *VM) developerFieldOrderCatalog(objectName string) string {
	for _, object := range []string{"Lead", "Order"} {
		if strings.EqualFold(objectName, object) && vm.savedFieldOrderContext() &&
			(vm.defaultDeveloperFieldOrg() || vm.Org.HasDeveloperOrdersShape() && vm.describeAsEnglishUSAdministrator()) {
			return object
		}
	}
	return ""
}

// The Orders-enabled capture establishes the complete standard projection.
// Both traversal routes follow the P0 catalog with the executing source API's
// Lead identity fields. Explicit custom fields retain their schema metadata.
func (vm *VM) apexFieldMapProjection(objectName string) storage.ApexDescribeFieldMap {
	if vm.Org.HasDeveloperOrdersShape() {
		if catalog := vm.developerFieldOrderCatalog(objectName); catalog != "" {
			var projection storage.ApexDescribeFieldMap
			olderLead := catalog == "Lead" && apexversion.Before(vm.currentMethod.APIVersion, 57)
			storage.VisitStandardRESTDescribeFields(catalog, "62.0", nil, func(name string) {
				if !olderLead || !identityPicklistDescribeField(name) {
					projection.CatalogOrder = append(projection.CatalogOrder, strings.ToLower(name))
				}
			})
			return projection
		}
	}
	return storage.CapturedApexDescribeOrder(objectName, vm.capturedFieldMapAPI(objectName))
}

// capturedDescribeOrderFields supplies only fields established by a capture.
// The standard schema remains the source of the field's other facets.
func capturedDescribeOrderFields(order []storage.ApexDescribeOrder) map[string]bool {
	fields := make(map[string]bool, 3*len(order))
	for _, row := range order {
		fields[row.Field] = true
		if row.Before != "" {
			fields[row.Before] = true
		}
		if row.After != "" {
			fields[row.After] = true
		}
	}
	return fields
}

// applyCapturedApexDescribeOrder positions the observed fields and their
// immediate neighbors. Fields without an observed position keep their
// relative order. A captured trailing group stays at the end of the map.
func applyCapturedApexDescribeOrder(fields *Value, projection storage.ApexDescribeFieldMap) {
	// The backing map also stores qualified and case-variant aliases.
	// Allocate positions for field tokens, then expand their aliases.
	aliases := make(map[string][]string)
	var original []string
	for _, key := range fields.Coll.GetMapOrder() {
		field, _ := sObjectFieldMapCanonicalFieldName(fields.Coll.GetMap()[key])
		field = strings.ToLower(field)
		if len(aliases[field]) == 0 {
			original = append(original, field)
		}
		aliases[field] = append(aliases[field], key)
	}
	if len(projection.CatalogOrder) != 0 {
		ordered := make([]string, 0, len(original))
		inCatalog := make(map[string]bool, len(projection.CatalogOrder))
		for _, name := range projection.CatalogOrder {
			name = strings.ToLower(name)
			if len(aliases[name]) != 0 {
				ordered = append(ordered, name)
				inCatalog[name] = true
			}
		}
		for _, field := range original {
			if !inCatalog[field] {
				ordered = append(ordered, field)
			}
		}
		original = ordered
	}
	slots := make([]string, len(original))
	placed := make(map[string]bool, 3*len(projection.Order))
	offset := 0
	for _, row := range projection.Order {
		if row.After == "" {
			offset = len(slots) - row.Index - 1
			break
		}
	}
	for _, row := range projection.Order {
		index := row.Index + offset
		for i, name := range []string{row.Before, row.Field, row.After} {
			slot := index + i - 1
			if name == "" || len(aliases[name]) == 0 || placed[name] || slot < 0 || slot >= len(slots) || slots[slot] != "" {
				continue
			}
			slots[slot] = name
			placed[name] = true
		}
	}
	next := 0
	for _, name := range original {
		if name == "" || placed[name] {
			continue
		}
		for slots[next] != "" {
			next++
		}
		slots[next] = name
	}
	order := make([]string, 0, len(fields.Coll.GetMapOrder()))
	for _, name := range slots {
		if name != "" {
			order = append(order, aliases[name]...)
		}
	}
	fields.SetMapOrder(append(order, aliases[""]...))
}
