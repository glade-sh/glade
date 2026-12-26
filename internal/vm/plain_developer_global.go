package vm

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// See internal/gladecli/testdata/plain_describe_query/RUN-FACTS.txt for the
// anonymous and saved test inventories of the empty Developer scratch org.
//
//go:embed plain_developer_global_keys.tsv
var plainDeveloperGlobalRows string

const plainGlobalInventoryField = "__plain_global_inventory"

var plainDeveloperGlobalInventory = loadPlainDeveloperGlobalInventory()

func loadPlainDeveloperGlobalInventory() [19][2][]string {
	var inventory [19][2][]string
	_, rows, _ := strings.Cut(strings.TrimSpace(plainDeveloperGlobalRows), "\n")
	for row := range strings.SplitSeq(rows, "\n") {
		cells := strings.Split(row, "\t")
		if len(cells) != 3 {
			panic("invalid plain Developer global describe row: " + row)
		}
		for route, ranges := range cells[1:] {
			if ranges == "-" {
				continue
			}
			for span := range strings.SplitSeq(ranges, ",") {
				start, end, split := strings.Cut(span, "-")
				if !split {
					end = start
				}
				lo, loErr := strconv.Atoi(start)
				hi, hiErr := strconv.Atoi(end)
				if loErr != nil || hiErr != nil || lo < 50 || hi < lo || hi > 68 {
					panic("invalid plain Developer global describe API range: " + row)
				}
				for major := lo; major <= hi; major++ {
					inventory[major-50][route] = append(inventory[major-50][route], cells[0])
				}
			}
		}
	}
	return inventory
}

func (vm *VM) projectPlainDeveloperGlobalInventory(value Value) Value {
	if vm.Org == nil || !vm.Org.HasFeature(project.PlainDeveloperDescribeShape) ||
		vm.currentCallerNamespace() != "" || vm.currentAsyncKind != "" ||
		!value.globalDescribeEntriesCanonical || !vm.defaultDeveloperFieldOrg() {
		return value
	}
	major, ok := apexversion.Major(vm.currentMethod.APIVersion)
	if !ok || major < 50 || major > 68 {
		return value
	}
	route := 0
	if vm.testContext != nil {
		if vm.testContext.Draining {
			return value
		}
		route = 1
	} else if vm.currentClass != "" {
		class, ok := vm.lookupClass(vm.currentClass)
		if !ok || !methodHasModifier(class.Modifiers, AnonymousClassModifier) {
			return value
		}
	}
	for name := range vm.Org.Objects {
		if isCustomObjectLikeName(name) && !storage.IsKnownStandardObject(name) {
			return value
		}
	}

	names := plainDeveloperGlobalInventory[major-50][route]
	entries := make(map[string]Value, len(names)*2)
	for _, name := range names {
		key := mapKey(String(strings.ToLower(name)))
		token, present := value.Coll.GetMap()[key]
		if !present {
			token = sObjectTypeToken(name)
		}
		entries[key] = token
		entries[mapKey(String(name))] = token
	}
	value.Ref = newValueRef()
	value.SetMap(entries)
	value.mapEntriesShared = false
	value.Fields = map[string]Value{plainGlobalInventoryField: Bool(true)}
	fillDescribeMapStoredKeys(&value)
	return value
}

const analyticsTaskStatusEvent = "AnalyticsTaskStatusEvent"

// The inventory capture measures the detailed event describe at API 62.
func (vm *VM) hasCapturedAnalyticsTaskStatusEvent(name string) bool {
	return strings.EqualFold(name, analyticsTaskStatusEvent) &&
		vm != nil && vm.Org != nil && vm.Org.HasFeature(project.PlainDeveloperDescribeShape) &&
		(apexversion.Range{Since: 62, Until: 63}).Allows(vm.currentMethod.APIVersion)
}
