package vm

import (
	_ "embed"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/storage"
)

// Each row is a contiguous interval of observed source APIs for a named
// token in the default Developer administrator's test global describe.
//
//go:embed plain_test_global_inventory.tsv
var plainTestGlobalInventoryRows string

const globalDescribeTestInventoryField = "__global_describe_test_inventory"
const plainTestInventoryTokenField = "__plain_test_inventory_name"
const agentHealthAlertEvent = "AgentHealthAlertEvent"

var plainTestGlobalInventory = sync.OnceValue(func() [19]map[string]string {
	var inventories [19]map[string]string
	for i := range inventories {
		inventories[i] = make(map[string]string)
	}
	for row := range strings.Lines(plainTestGlobalInventoryRows) {
		cols := strings.Fields(row)
		if len(cols) != 3 {
			panic("invalid plain Developer test inventory row")
		}
		name := cols[0]
		first, firstErr := strconv.Atoi(cols[1])
		last, lastErr := strconv.Atoi(cols[2])
		if firstErr != nil || lastErr != nil || first < 50 || last > 68 || first > last {
			panic("invalid plain Developer test inventory API range")
		}
		key := strings.ToLower(name)
		for api := first; api <= last; api++ {
			inventories[api-50][key] = name
		}
	}
	return inventories
})

func (vm *VM) plainDeveloperTestInventoryAPI() (int, bool) {
	api, captured := vm.plainDeveloperSavedDescribeAPI()
	return api, captured && vm.currentClass != "" && !vm.testContext.SeeAllData && vm.testContext.RunAsDepth == 0
}

func plainTestInventoryTypeToken(name string) Value {
	token := sObjectTypeToken(name)
	token.Fields[plainTestInventoryTokenField] = String(name)
	return token
}

// Captured inventory tokens can describe their identity even when their
// object is absent from the local schema catalog. Only use this fallback on
// the token route, where the observation establishes describe support.
func (vm *VM) describeInventoryTokenDefinition(token Value, name string) (string, storage.ObjectDefinition, bool) {
	canonical, definition, ok := vm.describeAPI68ObjectDefinition(name)
	if ok {
		return canonical, definition, true
	}
	if canonical, definition, ok = vm.capturedInventoryTokenDefinition(token, name); ok {
		return canonical, definition, true
	}
	// NATIVE describe_object_identity/org.tsv: every token of the global
	// describe answers getDescribe, also one Glade has no schema for.
	if _, captured := storage.StandardObjectDescribeIdentityFor(name); captured {
		return name, storage.ObjectDefinition{APIName: name, Metadata: map[string]string{measuredGlobalInventoryField: name}}, true
	}
	return "", storage.ObjectDefinition{}, false
}

func (vm *VM) capturedInventoryTokenDefinition(token Value, name string) (string, storage.ObjectDefinition, bool) {
	// The anonymous inventory capture also describes every enumerated token.
	if canonical := token.Fields[measuredGlobalInventoryField].Text; canonical != "" && strings.EqualFold(canonical, name) {
		return canonical, storage.ObjectDefinition{
			APIName:  canonical,
			Metadata: map[string]string{measuredGlobalInventoryField: canonical},
		}, true
	}
	api, captured := vm.plainDeveloperTestInventoryAPI()
	if !captured || !strings.EqualFold(token.Fields[plainTestInventoryTokenField].Text, name) {
		return "", storage.ObjectDefinition{}, false
	}
	canonical, present := plainTestGlobalInventory()[api-50][strings.ToLower(name)]
	if !present {
		return "", storage.ObjectDefinition{}, false
	}
	definition := storage.ObjectDefinition{
		APIName:  canonical,
		Metadata: map[string]string{plainTestInventoryTokenField: canonical},
	}
	// global_describe_inventory_token/org.tsv, API 68 saved Developer test.
	if canonical == agentHealthAlertEvent {
		definition.KeyPrefix = "4KQ"
		definition.Label = "Agent Health Alert Event"
		definition.PluralLabel = "Agent Health Alert Events"
	}
	return canonical, definition, true
}

// Retain project-owned objects and their derived history, change-event and
// sharing entities. The native inventory covers built-in names in a clean org.
func (vm *VM) withPlainDeveloperTestInventory(base, raw Value) (Value, bool) {
	api, captured := vm.plainDeveloperTestInventoryAPI()
	if !captured || len(raw.Coll.GetMap()) == 0 {
		return base, false
	}
	memo := vm.plainTestGlobals[api]
	if memo == nil || !sameMapBacking(base.Coll.GetMap(), memo.base) {
		private := memo != nil && !memo.shared
		build := func() map[string]Value {
			native := plainTestGlobalInventory()[api-50]
			entries := maps.Clone(base.Coll.GetMap())
			for key := range base.Coll.GetMap() {
				// A token payload can be written in the local runtime. The map
				// key still identifies the schema entry when a write changes it.
				name := mapStoredKey(base, key).Text
				if _, present := native[strings.ToLower(name)]; present || name == "" {
					continue
				}
				// Project metadata can add objects and their derived entities
				// (Foo__History, Foo__ChangeEvent, and so on). Some installed
				// standard catalog entries also use double underscores.
				if strings.Contains(name, "__") {
					if _, catalog := storage.ResolveKnownStandardObjectName(name); !catalog {
						continue
					}
				}
				delete(entries, key)
			}
			for key, name := range native {
				mapName := mapKey(String(key))
				if _, present := entries[mapName]; present {
					continue
				}
				if private {
					// A base-token write can replace the underlying map. Keep
					// the VM's own inventory tokens when rebuilding over it.
					previous, present := memo.extended[mapName]
					if _, inherited := memo.base[mapName]; present && !inherited {
						entries[mapName] = previous
						continue
					}
				}
				entries[mapName] = plainTestInventoryTypeToken(name)
			}
			// Apply raw app/module edits last so neither filtering nor synthesis
			// can drop an inserted key or restore a removed one.
			if original := vm.plainTestGlobalRawBases[raw.Ref]; original != nil {
				for key := range original {
					if _, present := raw.Coll.GetMap()[key]; !present {
						delete(entries, key)
					}
				}
				omitted := vm.globalDescribeOmittedObjects()
				for key, value := range raw.Coll.GetMap() {
					name := mapStoredKey(raw, key).Text
					if slices.ContainsFunc(omitted, func(hidden string) bool { return strings.EqualFold(hidden, name) }) {
						continue
					}
					// Original entries are tokens with distinct reference identities.
					if originalToken, present := original[key]; !present || originalToken.Ref != value.Ref {
						entries[key] = value
					}
				}
			}
			return entries
		}
		var projected map[string]Value
		var shared bool
		if !private && raw.globalDescribeEntriesCanonical {
			projected, shared = vm.sharedGlobalDescribeExtension(base.Coll.GetMap(), "plain-developer-test", strconv.Itoa(api), build)
		}
		if !shared {
			projected = build()
		}
		memo = &versionedGlobalDescribeExtension{base: base.Coll.GetMap(), extended: projected, shared: shared}
		if vm.plainTestGlobals == nil {
			vm.plainTestGlobals = make(map[int]*versionedGlobalDescribeExtension)
		}
		vm.plainTestGlobals[api] = memo
	}
	base.SetMap(memo.extended)
	base.Ref = newValueRef()
	base.mapBackingShared = true
	base.mapEntriesShared = memo.shared
	fields := map[string]Value{globalDescribeTestInventoryField: Bool(true)}
	maps.Copy(fields, base.Fields)
	base.Fields = fields
	vm.fillGlobalDescribeProjectionKeys(&base, "")
	if !raw.globalDescribeEntriesCanonical {
		base.SetMapKeys(maps.Clone(base.Coll.GetMapKeys()))
		for key := range raw.Coll.GetMapKeys() {
			if _, present := base.Coll.GetMap()[key]; present {
				base.Coll.GetMapKeys()[key] = raw.Coll.GetMapKeys()[key]
			}
		}
	}
	return base, true
}
