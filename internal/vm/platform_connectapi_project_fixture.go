package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/connectapifixture"
)

func (vm *VM) SetConnectAPIProjectFixtures(load func() (*connectapifixture.Catalog, error), matched func(string)) {
	vm.connectAPIFixtures = load
	vm.connectAPIFixtureMatched = matched
}

func (vm *VM) callProjectConnectAPIFixture(callee string, args []Value, resolved *Method) (Value, bool, error) {
	if vm.testContext != nil || vm.connectAPIFixtures == nil || !hasTypePrefixFold(callee, "ConnectApi") {
		return Null, false, nil
	}
	sourceAPI := vm.connectAPIAPIVersion()
	if !connectapifixture.SupportsVersion(callee, sourceAPI) {
		return Null, false, nil
	}
	if resolved == nil {
		className, methodName, _ := vm.splitClassMember(callee)
		method, ok := vm.generatedPlatformMethodForArgs(className, methodName, args, true)
		if !ok {
			return Null, false, nil
		}
		resolved = &method
	}
	types := make([]string, len(resolved.Params))
	for i, param := range resolved.Params {
		types[i] = param.Type
	}
	if !connectapifixture.SupportsOverload(callee, types, sourceAPI) {
		return Null, false, nil
	}
	topics := strings.EqualFold(callee, connectapifixture.CMSByTopicsMethod)
	if topics && !validProjectCMSTopicArgs(args) {
		return Null, false, nil
	}
	catalog, err := vm.connectAPIFixtures()
	if err != nil {
		return Null, true, connectAPIProjectFixtureError(fmt.Sprintf("invalid local ConnectApi fixture config: %v", err))
	}
	if catalog == nil {
		return Null, false, nil
	}
	signature := connectapifixture.Signature(callee, types)
	request := make([]any, len(args))
	// Cart constructors materialize every field as null. Select the fixture by
	// the populated properties, while preserving null positional arguments.
	omitNullFields := hasTypePrefixFold(callee, "ConnectApi.CommerceCart")
	for i, arg := range args {
		converted, err := connectAPIProjectFixtureInput(arg, omitNullFields)
		if err != nil {
			return Null, true, connectAPIProjectFixtureError("unable to encode local ConnectApi fixture arguments for " + signature)
		}
		request[i] = converted
	}
	fixture, found, err := catalog.Match(signature, request)
	if err != nil {
		return Null, true, connectAPIProjectFixtureError("unable to encode local ConnectApi fixture arguments for " + signature)
	}
	if !found {
		if topics {
			return Null, false, nil
		}
		return Null, true, connectAPIProjectFixtureError("no local ConnectApi fixture matches " + signature)
	}
	if vm.connectAPIFixtureMatched != nil {
		vm.connectAPIFixtureMatched(fixture.ID)
	}
	if fixture.Error != "" {
		return Null, true, connectAPIProjectFixtureError("local ConnectApi fixture " + fixture.ID + ": " + fixture.Error)
	}
	if strings.EqualFold(resolved.ReturnType, "void") {
		return Null, true, nil
	}
	value, err := vm.connectAPIProjectFixtureResult(resolved.ReturnType, fixture.Result, topics)
	if err != nil {
		return Null, true, connectAPIProjectFixtureError(fmt.Sprintf("invalid result for local ConnectApi fixture %s: %v", fixture.ID, err))
	}
	return value, true, nil
}

func connectAPIProjectFixtureError(message string) error {
	return newExceptionError("ConnectApi.ConnectApiException", message)
}

func connectAPIProjectFixtureInput(value Value, omitNullFields bool) (out any, err error) {
	defer recoverJSONConversionError(&err)
	walker := jsonValueWalker{connectAPIFixtureDTOs: true}
	return walker.convert(value, omitNullFields), nil
}

// Fixture values use the generated DTO schema without changing the public
// JSON.deserialize behavior for ConnectApi platform objects.
func (vm *VM) connectAPIProjectFixtureResult(typeName string, raw any, topics bool) (Value, error) {
	if raw == nil || !strings.Contains(strings.ToLower(typeName), "connectapi.") {
		return vm.typedValueFromJSON(typeName, raw, true)
	}
	if collectionBase(typeName) == "List" {
		items, ok := raw.([]any)
		if !ok {
			return Null, jsonTypeMappingError(typeName, raw)
		}
		elementType, _ := collectionElementType(typeName)
		result := typedList(typeName)
		for _, item := range items {
			value, err := vm.connectAPIProjectFixtureResult(elementType, item, topics)
			if err != nil {
				return Null, err
			}
			result.List = append(result.List, value)
		}
		return result, nil
	}
	if keyType, elementType, ok := mapTypeArgs(typeName); ok {
		fields, ok := jsonObjectFields(raw)
		if !ok {
			return Null, jsonTypeMappingError(typeName, raw)
		}
		result := typedMap(typeName)
		for _, field := range fields {
			key, err := vm.typedJSONMapKey(keyType, field.name, jsonTypedInput{})
			if err != nil {
				return Null, err
			}
			value, err := vm.connectAPIProjectFixtureResult(elementType, field.value, topics)
			if err != nil {
				return Null, err
			}
			encoded := vm.mapKey(key)
			result.MapOrder = append(result.MapOrder, encoded)
			result.Map[encoded] = value
			result.MapKeys[encoded] = key
		}
		return result, nil
	}
	generated, ok := lookupGeneratedPlatformType(strings.ToLower(typeName))
	if !ok || generated.Kind != apexast.DeclarationClass {
		return vm.typedValueFromJSON(typeName, raw, true)
	}
	fields, ok := jsonObjectFields(raw)
	if !ok {
		return Null, jsonTypeMappingError(typeName, raw)
	}
	result := Object(generated.Name)
	result.cmsTopicFixtureObject = topics
	if topics && strings.EqualFold(generated.Name, "ConnectApi.ManagedContentNodeValue") {
		if node, handled, err := decodeProjectCMSTopicNode(result, fields); handled {
			return node, err
		}
	}
	for _, item := range fields {
		field, _, ok := vm.generatedPlatformField(generated.Name, item.name, false)
		if !ok {
			return Null, fmt.Errorf("unknown fixture result field %s.%s", generated.Name, item.name)
		}
		if _, exists := result.Fields[field.Name]; exists {
			return Null, fmt.Errorf("duplicate fixture result field %s.%s", generated.Name, field.Name)
		}
		value, err := vm.connectAPIProjectFixtureResult(field.Type, item.value, topics)
		if err != nil {
			return Null, fmt.Errorf("%s.%s: %w", generated.Name, field.Name, err)
		}
		result.Fields[field.Name] = value
	}
	if topics && strings.EqualFold(generated.Name, "ConnectApi.ManagedContentVersionCollection") &&
		result.Fields["items"].Kind != ValueList {
		return Null, fmt.Errorf("expected a collection with an items array")
	}
	return result, nil
}
