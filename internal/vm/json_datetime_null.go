package vm

import "github.com/glade-sh/glade/internal/apexversion"

// Root document deserialization rejects quoted "null" for both temporal types.
// The Datetime null token and parser conversions have separate native coverage.
func (vm *VM) jsonRootTemporalNullError(typeName string, input jsonTypedInput) error {
	if !input.root || (input.value != nil && input.value != "null") {
		return nil
	}
	documentString := input.value == "null" && input.source != ""
	switch canonicalJSONScalarType(typeName) {
	case "Datetime":
	case "Time":
		if !documentString && (input.value != nil || input.parser) {
			return nil
		}
	default:
		return nil
	}
	if vm.Org != nil && vm.Org.Namespace != "" {
		return nil
	}
	if source, known := vm.lookupClass(vm.currentMethod.ClassName); known && source.Namespace != "" {
		return nil
	}
	if class, registered := vm.lookupClass(typeName); registered && !class.PlatformType {
		return nil
	}
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known || major < 50 || major > 68 {
		return nil
	}
	// A bare null token is rejected too, except from JSONParser (g2p-004,
	// g2p_json_root_null_scalars).
	if input.value == nil && !input.parser && vm.newRefusals() {
		return jsonDeserializeException("Invalid format: \"null\"")
	}
	if !documentString && major != 62 && major != 63 && major != 67 {
		return nil
	}
	return jsonDeserializeException("Invalid format: \"null\"")
}
