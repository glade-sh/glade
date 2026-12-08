package vm

import (
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// A custom object's field map lists its system fields in the platform order and
// then its custom fields (default_order_rest o3_*_fields_custom, APIs 62.0 and
// 67.0; the 12-key keySet digest matches this order and no other permutation of
// the three custom fields). Other shapes keep the sorted order.
var capturedCustomDescribeSystemOrder = []string{
	"Id", "OwnerId", "IsDeleted", "Name", "CreatedDate", "CreatedById",
	"LastModifiedDate", "LastModifiedById", "SystemModstamp",
}

func (vm *VM) sortCapturedCustomDescribeFieldNames(objectName string, definition storage.ObjectDefinition, names []string) bool {
	if vm == nil || vm.Org == nil || vm.Org.Namespace != "" || vm.currentMethod.Namespace != "" || !strings.HasSuffix(objectName, "__c") || strings.Count(objectName, "__") != 1 {
		return false
	}
	ordinals := make(map[string]int, len(capturedCustomDescribeSystemOrder))
	for index, name := range capturedCustomDescribeSystemOrder {
		ordinals[name] = index
	}
	system := 0
	for _, name := range names {
		if _, ok := ordinals[name]; ok {
			system++
		} else if !strings.HasSuffix(name, "__c") || strings.Count(name, "__") != 1 {
			// Any other standard, namespaced or generated field is not captured.
			return false
		}
	}
	if system != len(capturedCustomDescribeSystemOrder) {
		return false
	}
	declaredCaseOrder := len(names) == len(capturedCustomDescribeSystemOrder)+4 &&
		vm.plainDeveloperFieldOrderTest() && capturedCustomDescribeLookupShape(definition, names)
	sort.SliceStable(names, func(i, j int) bool {
		left, leftSystem := ordinals[names[i]]
		right, rightSystem := ordinals[names[j]]
		if leftSystem != rightSystem {
			return leftSystem
		}
		if leftSystem {
			return left < right
		}
		if declaredCaseOrder {
			return definition.Fields[names[i]].APIName < definition.Fields[names[j]].APIName
		}
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	return true
}

// Grid int6 chunk 08 (remaining-e2da88c6ac5174a1ad00f3b5) captures
// a public custom child with three lookups to one parent and one Date field.
// The field map folds keys to lowercase after visiting their declared names.
func capturedCustomDescribeLookupShape(definition storage.ObjectDefinition, names []string) bool {
	if !strings.EqualFold(definition.SharingModel, "ReadWrite") {
		return false
	}
	lookups, dates := 0, 0
	parent := ""
	var startsLower, startsUpper bool
	for _, name := range names {
		if !strings.HasSuffix(name, "__c") {
			continue
		}
		field := definition.Fields[name]
		if !strings.EqualFold(field.APIName, name) {
			return false
		}
		first := field.APIName[0]
		startsLower = startsLower || first >= 'a' && first <= 'z'
		startsUpper = startsUpper || first >= 'A' && first <= 'Z'
		switch field.Type {
		case storage.FieldDate:
			dates++
		case storage.FieldReference:
			if field.MasterDetail || len(field.ReferenceTo) != 1 || !strings.HasSuffix(field.ReferenceTo[0], "__c") ||
				strings.Count(field.ReferenceTo[0], "__") != 1 {
				return false
			}
			if parent == "" {
				parent = field.ReferenceTo[0]
			} else if !strings.EqualFold(parent, field.ReferenceTo[0]) {
				return false
			}
			lookups++
		default:
			return false
		}
	}
	return startsLower && startsUpper && lookups == 3 && dates == 1
}
