package vm

import (
	_ "embed"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Each interval comprises consecutive source APIs at which the native
// anonymous global map contained the SObjectType token. Names record the
// token's spelling. This inventory conveys neither fields nor DML support.
//
//go:embed plain_global_inventory.tsv
var plainGlobalInventoryTSV string

type plainGlobalInterval struct {
	edition, name string
	first, last   int
}

var plainGlobalInventory = sync.OnceValue(func() []plainGlobalInterval {
	var inventory []plainGlobalInterval
	_, rows, _ := strings.Cut(plainGlobalInventoryTSV, "\n")
	for line := range strings.SplitSeq(strings.TrimSpace(rows), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			panic("invalid plain global describe inventory row")
		}
		edition, name := fields[0], fields[3]
		first, firstErr := strconv.Atoi(fields[1])
		last, lastErr := strconv.Atoi(fields[2])
		if (edition != "Developer" && edition != "Enterprise") || firstErr != nil || lastErr != nil || first < 50 || last > 68 || last < first || name == "" || len(inventory) == math.MaxUint16 {
			panic("invalid plain global describe inventory interval")
		}
		inventory = append(inventory, plainGlobalInterval{edition, name, first, last})
	}
	return inventory
})

const measuredGlobalInventoryField = "__global_describe_complete_inventory"
const rawGlobalDescribeClearedField = "__raw_global_describe_cleared"

// The capture ran as the default administrator in anonymous Apex. Keep named
// and test execution, namespaced callers, and unmeasured shapes on their own
// existing describe paths.
func (vm *VM) plainGlobalInventoryEdition() string {
	if vm.Org == nil || vm.Org.Namespace != "" || !vm.inTopLevelAnonymousSource() || vm.currentCallerNamespace() != "" {
		return ""
	}
	profile, _ := vm.standardAPI68Profile()
	switch vm.Org.PlainDescribeProfile(profile) {
	case "P0":
		if vm.Org.HasFeature(project.PlainDeveloperObjectShape) {
			return "Developer"
		}
	case "P11":
		return "Enterprise"
	}
	return ""
}

type plainGlobalProjection struct {
	base         map[string]Value
	edition      string
	api, baseLen int
	entries      map[string]Value
	shared       bool
}

// Apply the complete measured standard inventory only to getGlobalDescribe.
// Reuse tokens from the current map and retain additional project metadata
// and its generated entries. App/module describe and schema resolution for
// queries and DML continue to use their original catalogs.
func (vm *VM) withPlainGlobalInventory(raw, base Value) (Value, bool) {
	// Preserve a raw alias clear.
	if len(raw.Coll.GetMap()) == 0 || raw.Fields[rawGlobalDescribeClearedField].Bool {
		return base, false
	}
	edition := vm.plainGlobalInventoryEdition()
	if edition == "" {
		return base, false
	}
	version := vm.currentMethod.APIVersion
	if version == "" {
		version = vm.Org.APIVersion
	}
	major, known := apexversion.Major(version)
	if !known || major < 50 || major > 68 || vm.currentUserProfileName(vm.fieldPermissionPrincipal()) != "System Administrator" {
		return base, false
	}
	// Every getGlobalDescribe() returns a fresh map identity while its tokens
	// belong to this schema generation. Reuse the last projection so token
	// writes and the existing copy-on-write machinery see the same identities.
	memo := vm.plainGlobalProjection
	if memo == nil || memo.api != major || memo.edition != edition || memo.baseLen != len(base.Coll.GetMap()) || !sameMapBacking(memo.base, base.Coll.GetMap()) {
		inventory := plainGlobalInventory()
		build := func() map[string]Value {
			entries := make(map[string]Value, len(inventory))
			for i, row := range inventory {
				if row.edition != edition || major < row.first || major > row.last {
					continue
				}
				name := row.name
				key := mapKey(String(strings.ToLower(name)))
				token, exists := base.Coll.GetMap()[key]
				if !exists {
					token = measuredInventoryTypeToken(name)
				} else if current := token.Fields["object"].Text; current != name && strings.EqualFold(current, name) {
					// Keep the raw token's shared fields. Only its measured display spelling differs.
					token.inventoryDisplayName = uint16(i + 1)
				}
				entries[key] = token
			}
			for key, token := range base.Coll.GetMap() {
				// Source-owned custom objects and their generated share, history,
				// feed and change-event names have the custom schema separator.
				name := mapStoredKey(base, key).Text
				if strings.Contains(name, "__") {
					if _, catalog := storage.ResolveKnownStandardObjectName(name); !catalog {
						entries[key] = token
					}
				}
			}
			// The deployed plain Developer capture adds this single standard event
			// to the undeployed inventory (global_describe_changeevent_full).
			profile, _ := vm.standardAPI68Profile()
			metricKey := mapKey(String("collabtemplatemetricchangeevent"))
			if token, exists := base.Coll.GetMap()[metricKey]; exists && profile == "P0" && major >= 62 {
				for name := range vm.Org.Objects {
					if strings.Contains(name, "__") && !storage.IsKnownStandardObject(name) {
						entries[metricKey] = token
						break
					}
				}
			}
			if !raw.globalDescribeEntriesCanonical {
				// Apply only changes to the writable app/module catalog.
				pristine := vm.buildSchemaGlobalDescribe().Coll.GetMap()
				for key := range pristine {
					if _, present := raw.Coll.GetMap()[key]; !present {
						delete(entries, key)
					}
				}
				for key, token := range raw.Coll.GetMap() {
					if original, existed := pristine[key]; !existed || !original.Equal(token) {
						entries[key] = token
					}
				}
			}
			return entries
		}
		entries, shared := vm.sharedGlobalDescribeExtension(base.Coll.GetMap(), "plain-inventory", edition+version, build)
		if !shared {
			entries = build()
		}
		memo = &plainGlobalProjection{base: base.Coll.GetMap(), edition: edition, api: major, baseLen: len(base.Coll.GetMap()), entries: entries, shared: shared}
		vm.plainGlobalProjection = memo
	}
	projected := base
	projected.Ref = newValueRef()
	projected.SetMap(memo.entries)
	projected.Fields = map[string]Value{measuredGlobalInventoryField: Bool(true)}
	projected.mapEntriesShared = memo.shared
	projected.mapBackingShared = true
	return projected, true
}

func measuredInventoryTypeToken(name string) Value {
	token := sObjectTypeToken(name)
	token.Fields[measuredGlobalInventoryField] = String(name)
	return token
}

// A write through an alias changes the object in every holder of the token.
func (v Value) measuredTokenSpelling(current string) (string, bool) {
	if v.Kind == ValueObject && v.inventoryDisplayName != 0 {
		name := plainGlobalInventory()[v.inventoryDisplayName-1].name
		if strings.EqualFold(current, name) {
			return name, true
		}
	}
	return current, false
}
