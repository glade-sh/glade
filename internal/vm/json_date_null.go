package vm

import "github.com/glade-sh/glade/internal/apexversion"

// Native source-50/58/62/68 JSON observations reject a null token for a
// scalar Date root. Fields, collection entries and JSONParser retain their
// separate null behavior. The string "null" retains its separately captured gate.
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
	if !known {
		return nil
	}
	if input.value == nil {
		if major < 50 || major > 68 {
			return nil
		}
	} else if major != 62 && major != 63 && major != 67 && major != 68 {
		return nil
	}
	return jsonDeserializeException("Invalid format: \"null\"")
}
