package vm

import "github.com/glade-sh/glade/internal/apexversion"

// The api68plumb_date_probe rows at API 50–68 reject JSON null and the
// quoted string "null" at a scalar Date root.
func (vm *VM) jsonRootDateNullError(typeName string, input jsonTypedInput) error {
	if !input.root || canonicalJSONScalarType(typeName) != "Date" {
		return nil
	}
	if input.value != nil {
		if text, ok := input.value.(string); !ok || text != "null" {
			return nil
		}
	}
	if class, registered := vm.lookupClass(typeName); registered && !class.PlatformType {
		return nil
	}
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known || major < 50 || major > 68 {
		return nil
	}
	return jsonDeserializeException("Invalid format: \"null\"")
}
