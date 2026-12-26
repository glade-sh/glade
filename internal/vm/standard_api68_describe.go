package vm

import (
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Captured API68 changes apply only to an exact observed root shape. A source
// without a declared edition or with an unobserved combination stays on the
// existing catalog rather than acquiring an inferred profile.
func (vm *VM) standardAPI68Context() (profile string, major int, named, known bool) {
	if vm == nil || vm.Org == nil {
		return "", 0, false, false
	}
	profile, known = vm.standardAPI68Profile()
	if !known {
		return "", 0, false, false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	major, ok := apexversion.Major(version)
	if !ok || major < 62 || major > 68 {
		return "", 0, false, false
	}
	return profile, major, vm.currentClass != "" && !vm.currentTrigger, true
}

// standardAPI68ProfileMemo remembers the profile selected for one feature list.
// Org.Features is replaced, never edited in place, so an element-wise match
// proves the memo still describes the org.
type standardAPI68ProfileMemo struct {
	features []string
	profile  string
	known    bool

	captureProfile  string
	captureResolved bool
}

// standardAPI68Profile resolves the captured profile for the org's features.
// Every describe cache key asks for it, so the canonical signature is built
// once per feature list instead of once per describe.
func (vm *VM) standardAPI68Profile() (string, bool) {
	features := vm.Org.Features
	if memo := vm.standardAPI68Memo; memo != nil && slices.Equal(memo.features, features) {
		return memo.profile, memo.known
	}
	profile, known := storage.StandardAPI68DescribeProfile(features)
	vm.standardAPI68Memo = &standardAPI68ProfileMemo{features: slices.Clone(features), profile: profile, known: known}
	return profile, known
}

const api68ActivityWhatTarget = "ShiftAllocationRequest"
const anomalyEvent = "UniversalAnomalyEvent"

// schema-pe observes the event in saved classes at APIs 66–68. The default
// Developer 67 describe supplies the eighteen fields in their native order.
func (vm *VM) hasSavedAnomalyEvent() bool {
	if vm == nil || vm.currentClass == "" || vm.currentTrigger || vm.testContext != nil ||
		!(apexversion.Range{Since: 66, Until: 69}).Allows(vm.currentMethod.APIVersion) || !vm.defaultDeveloperFieldOrg() {
		return false
	}
	if _, supplied := vm.Org.Objects[anomalyEvent]; supplied {
		return false
	}
	class, ok := vm.lookupClass(vm.currentClass)
	return ok && !class.PlatformType && !methodHasModifier(class.Modifiers, AnonymousClassModifier)
}

// Plain Developer captures include this target in both activity reference
// lists and global describe at API 68, including the scratch variant with
// EnableSetPasswordInApi and LightningExperience.
func (vm *VM) hasPlainDeveloperAPI68ActivityTarget() bool {
	if vm == nil || vm.Org == nil || !vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
		return false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	major, known := apexversion.Major(version)
	return known && major == 68
}

// Extend only the captured activity target to the plain Developer settings
// variant. Its other API 68 describe additions still require an exact profile.
func (vm *VM) standardAPI68ObjectContext(name string) (profile string, major int, named, known bool) {
	profile, major, named, known = vm.standardAPI68Context()
	if !known && strings.EqualFold(name, api68ActivityWhatTarget) && vm.hasPlainDeveloperAPI68ActivityTarget() {
		profile, known = storage.StandardAPI68DescribeProfile([]string{project.StandardFieldEditionDeveloper})
		return profile, 68, vm.currentClass != "" && !vm.currentTrigger, known
	}
	return profile, major, named, known
}

func (vm *VM) standardAPI68PermissionInventory(object string) bool {
	profile, _ := vm.permissionProfile()
	return !vm.currentTrigger && storage.HasPermissionInventory(profile, object)
}

func (vm *VM) applyStandardAPI68DescribeCacheContext(key *describeCacheKey, object string) {
	_, major, named, known := vm.standardAPI68ObjectContext(object)
	key.DeveloperPermissionInventoryAPI = vm.developerApexPermissionInventoryAPI(object)
	// Keep the API 67 anonymous permission field describes separate from saved-test entries.
	key.FeatureNamedSource = key.FeatureNamedSource || (key.DeveloperPermissionInventoryAPI == 67 && named)
	key.API68CapturedShape = known && major == 68
	key.API68NamedRoute = key.API68CapturedShape && named
	key.API68PermissionInventory = key.API68CapturedShape && vm.standardAPI68PermissionInventory(object)
}

// Apply the observed global additions to a private per-call view. The cached
// base remains usable by callers at other source API versions.
func (vm *VM) projectStandardAPI68Global(value Value) Value {
	profile, major, named, ok := vm.standardAPI68Context()
	var names []string
	if ok {
		names = storage.StandardAPI68DescribeObjectNames(profile, named)
	} else if vm.hasPlainDeveloperAPI68ActivityTarget() {
		major = 68
		names = []string{api68ActivityWhatTarget}
	}
	showAnomalyEvent := vm.hasSavedAnomalyEvent()
	if showAnomalyEvent {
		names = append(names, anomalyEvent)
	}
	if len(names) == 0 {
		return value
	}
	changed := false
	projected := value
	for _, name := range names {
		visible := major == 68 || (showAnomalyEvent && name == anomalyEvent)
		for _, alias := range vm.schemaDescribeMapAliases(name) {
			key := mapKey(String(alias))
			_, exists := projected.Coll.GetMap()[key]
			if visible == exists {
				continue
			}
			if !changed {
				projected.SetMap(maps.Clone(value.Coll.GetMap()))
				projected.mapEntriesShared = false
				projected.Ref = newValueRef()
				changed = true
			}
			if visible {
				vm.putSchemaGlobalDescribeAlias(&projected, alias, name, sObjectTypeToken(name))
			} else {
				delete(projected.Coll.GetMap(), key)
			}
		}
	}
	if changed {
		fillDescribeMapStoredKeys(&projected)
	}
	return projected
}

// Apply field observations only after the shared prepared baseline is loaded,
// so another API version or source route cannot reuse this projection.
func (vm *VM) projectStandardAPI68Fields(name string, definition, source storage.ObjectDefinition) storage.ObjectDefinition {
	if api := vm.developerApexPermissionInventoryAPI(name); api != 0 {
		return projectDeveloperApexPermissionFields(vm.apexPermissionFields(name, api), api, definition, source)
	}
	profile, major, named, ok := vm.standardAPI68Context()
	if !ok || major != 68 {
		return definition
	}
	fields := storage.StandardAPI68DescribeFields(profile, name, named)
	permissionInventory := vm.standardAPI68PermissionInventory(name)
	permissions, _ := vm.permissionProfile()
	if permissionInventory {
		storage.AddStandardAPI68PermissionFields(fields, permissions, name)
	}
	if object, exists := storage.StandardAPI68DescribeObjectForRoute(profile, name, named); exists {
		// A newly advertised object's observed field map supersedes the older
		// generated baseline. Retain explicit project deltas, which are not
		// established absent by the clean-scratch capture.
		definition = cloneDescribeObjectDefinition(definition)
		definition.Fields = object.Fields
		if vm.Org != nil {
			if _, present := vm.resolveObjectName(name); present {
				baseline, hasBaseline := storage.StandardObjectDefinition(name)
				for fieldName, field := range source.Fields {
					if _, already := storage.ResolveFieldName(definition, "", fieldName); already {
						continue
					}
					oldName, oldExists := storage.ResolveFieldName(baseline, "", fieldName)
					configured, recorded := storage.StandardAPI68ConfiguredField(source, fieldName)
					if !recorded || configured || !hasBaseline || !oldExists || !reflect.DeepEqual(field, baseline.Fields[oldName]) {
						definition.Fields[fieldName] = field
					}
				}
			}
		}
		return definition
	}
	if len(fields) == 0 {
		return definition
	}
	definition = cloneDescribeObjectDefinition(definition)
	if definition.Fields == nil {
		definition.Fields = map[string]storage.Field{}
	}
	if permissionInventory {
		for fieldName := range definition.Fields {
			// A schema without a provenance snapshot leaves the field's origin
			// unknown, so only a recorded baseline field is proven absent.
			configured, recorded := storage.StandardAPI68ConfiguredField(source, fieldName)
			if storage.StandardAPI68PermissionFieldHidden(permissions, name, fieldName) && recorded && !configured {
				delete(definition.Fields, fieldName)
			}
		}
	}
	for fieldName, field := range fields {
		current, exists := storage.ResolveFieldName(definition, "", fieldName)
		if !exists {
			definition.Fields[fieldName] = field
		} else if permissionInventory && strings.HasPrefix(strings.ToLower(fieldName), "permissions") {
			definition.Fields[current] = storage.PermissionFieldWithFlags(definition.Fields[current], name, major)
		}
	}
	return definition
}

func (vm *VM) isStandardAPI68NewObject(name string) bool {
	_, ok := vm.standardAPI68ObjectDefinition(name)
	return ok
}

func (vm *VM) standardAPI68ObjectDefinition(name string) (storage.ObjectDefinition, bool) {
	profile, major, named, ok := vm.standardAPI68ObjectContext(strings.TrimSpace(name))
	if !ok || major != 68 {
		return storage.ObjectDefinition{}, false
	}
	return storage.StandardAPI68DescribeObjectForRoute(profile, strings.TrimSpace(name), named)
}

func (vm *VM) standardAPI68ObjectHidden(name string) bool {
	profile, major, named, ok := vm.standardAPI68Context()
	if !ok || major >= 68 {
		return false
	}
	_, observed := storage.StandardAPI68DescribeObjectForRoute(profile, strings.TrimSpace(name), named)
	return observed
}

// The captured named-only fields do not inherit the administrator shortcut:
// Salesforce exposed their read access only after an explicit field grant.
func (vm *VM) standardAPI68ExplicitFieldRead(object, field string) bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	user := vm.executionUser
	if vm.testContext != nil && vm.testContext.CurrentUser.Kind != "" {
		user = vm.testContext.CurrentUser
	}
	profileID := stringField(user, "ProfileId")
	parents := vm.assignedPermissionSetIDs(stringField(user, "Id"))
	parents = append(parents, vm.profileOwnedPermissionSetID(profileID), profileID)
	for _, parent := range parents {
		if allowed, observed := vm.explicitFieldPermission(parent, object, field, "isAccessible"); observed && allowed {
			return true
		}
	}
	return false
}
