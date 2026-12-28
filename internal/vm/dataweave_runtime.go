package vm

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/dataweave"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) dataWeaveCreateScript(args []Value) (Value, error) {
	caller := vm.currentCallerNamespace()
	namespace := caller
	var name Value
	switch {
	case len(args) == 1:
		name = args[0]
	case len(args) == 2:
		name = args[1]
		if args[0].Kind == ValueString {
			namespace = args[0].Text
			if namespace == "" && vm.Org != nil {
				namespace = vm.Org.Namespace
			}
		} else if args[0].Kind != ValueNull {
			return Null, fmt.Errorf("DataWeave.Script.createScript expects namespace String")
		}
	default:
		return Null, fmt.Errorf("DataWeave.Script.createScript expects script name String")
	}
	if name.Kind != ValueString {
		return Null, fmt.Errorf("DataWeave.Script.createScript expects script name String")
	}
	source, err := vm.dataWeaveSource(namespace, name.Text)
	if err != nil {
		return Null, err
	}
	if !source.IsGlobal && !strings.EqualFold(source.Namespace, caller) {
		return Null, dataWeaveSourceNotFound(name.Text)
	}
	script := Object("DataWeave.Script")
	script.Fields["name"] = String(source.Name)
	script.Fields["__gladeSource"] = String(source.Content)
	script.Fields["__gladeAPIVersion"] = String(source.APIVersion)
	script.Fields["__gladeNamespace"] = String(source.Namespace)
	return script, nil
}

func (vm *VM) dataWeaveSource(namespace, name string) (storage.DataWeaveResourceMetadata, error) {
	var found *storage.DataWeaveResourceMetadata
	if vm.Org != nil {
		for _, source := range vm.Org.Metadata.DataWeaveResources {
			if !strings.EqualFold(source.Namespace, namespace) || !strings.EqualFold(source.Name, name) {
				continue
			}
			if found != nil {
				return storage.DataWeaveResourceMetadata{}, fmt.Errorf("ambiguous DataWeave resource %s.%s", namespace, name)
			}
			copy := source
			found = &copy
		}
	}
	if found == nil || found.ContentPath == "" {
		return storage.DataWeaveResourceMetadata{}, dataWeaveSourceNotFound(name)
	}
	return *found, nil
}

func dataWeaveSourceNotFound(name string) error {
	return newExceptionError("NoDataFoundException", "Could not find DataWeave script "+name)
}

// A dynamic handle already passed its visibility check in createScript. A
// generated handle passed it through Apex class and constructor resolution.
func (vm *VM) dataWeaveExecutionResource(receiver Value) (storage.DataWeaveResourceMetadata, error) {
	if source, ok := receiver.Fields["__gladeSource"]; ok {
		return storage.DataWeaveResourceMetadata{
			Name:       receiver.Fields["name"].Text,
			Content:    source.Text,
			APIVersion: receiver.Fields["__gladeAPIVersion"].Text,
			Namespace:  receiver.Fields["__gladeNamespace"].Text,
		}, nil
	}
	namespace, name, _ := dataWeaveGeneratedResource(receiver.Type)
	return vm.dataWeaveSource(namespace, name)
}

func (vm *VM) executeDataWeaveSource(receiver, inputs Value) (Value, error) {
	script, err := vm.dataWeaveExecutionResource(receiver)
	if err != nil {
		return Null, err
	}
	request := dataweave.Request{Name: script.Name, Source: script.Content, APIVersion: script.APIVersion, Inputs: make(map[string]dataweave.Input)}
	request.Modules = make(map[string]dataweave.Module)
	if vm.Org != nil {
		for _, resource := range vm.Org.Metadata.DataWeaveResources {
			if resource.ContentPath == "" || !strings.EqualFold(resource.Namespace, script.Namespace) {
				continue
			}
			request.Modules[resource.Name] = dataweave.Module{Name: resource.Name, Namespace: resource.Namespace, APIVersion: resource.APIVersion, Source: resource.Content}
		}
	}

	for raw, value := range inputs.Coll.GetMap() {
		key := mapStoredKey(inputs, raw)
		if key.Kind != ValueString {
			return Null, fmt.Errorf("DataWeave input names must be Strings")
		}
		if value.Kind == ValueObject && strings.EqualFold(value.Type, "Blob") {
			request.Inputs[key.Text] = dataweave.Input{Data: []byte(blobText(value)), Blob: true}
			continue
		}
		if value.Kind == ValueString {
			request.Inputs[key.Text] = dataweave.Input{Data: []byte(value.Text)}
			continue
		}
		typed, err := vm.dataWeaveInputValue(value, make(map[uint64]bool), 0)
		if err != nil {
			return Null, err
		}
		request.Inputs[key.Text] = dataweave.Input{Typed: &typed}
	}
	runtime, err := gladehome.DataWeaveRuntime()
	if err != nil {
		message := "DataWeave toolchain could not be verified. Run glade toolchain status dataweave for details"
		if errors.Is(err, gladehome.ErrDataWeaveToolchainMissing) {
			message = gladehome.ErrDataWeaveToolchainMissing.Error()
		}
		return Null, dataWeaveToolchainError(message, err)
	}
	ctx := vm.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	output, err := runtime.Execute(ctx, request)
	if err != nil {
		return Null, dataWeaveExecutionError(err)
	}
	if output.Typed == nil && !strings.EqualFold(output.Charset, "UTF-8") && !strings.EqualFold(output.Charset, "UTF8") {
		return Null, unsupportedCallError("DataWeave output charset " + output.Charset)
	}
	result := Object("DataWeave.Result")
	if output.Typed != nil {
		value, err := vm.dataWeaveOutputValue(*output.Typed, 0)
		if err != nil {
			return Null, err
		}
		result.Fields["value"] = value
		result.Fields["__gladeTypedResult"] = Bool(true)
		if order := dataWeaveSObjectListFieldOrder(value, *output.Typed); order.Kind != ValueNull {
			result.Fields["__gladeDataWeaveFieldOrder"] = order
		}
	} else {
		result.Fields["valueAsString"] = String(string(output.Data))
		switch strings.ToLower(output.MIMEType) {
		case "application/json", "text/plain", "application/csv", "application/octet-stream":
			result.Fields["value"] = result.Fields["valueAsString"]
		}
	}
	result.Fields["mimeType"] = String(output.MIMEType)
	result.Fields["__gladeSourceDriven"] = Bool(true)
	return result, nil
}

func dataWeaveExecutionError(err error) error {
	var engineError *dataweave.EngineError
	if errors.As(err, &engineError) {
		if engineError.Type == "UnsupportedFeature" {
			return &RuntimeError{Type: engineError.Type, Message: engineError.Message}
		}
		if engineError.Unsupported {
			return UnsupportedFeature("DataWeave: " + engineError.Message)
		}
		if engineError.Type == "System.TypeException" {
			return newExceptionError("System.TypeException", engineError.Message)
		}
		return newExceptionError("DataWeaveScriptException", engineError.Message)
	}
	var hostError *dataweave.HostError
	if !errors.As(err, &hostError) {
		return err
	}
	var message string
	switch hostError.Kind {
	case "unsupported-infix":
		return dataWeaveToolchainError(hostError.Detail, err)
	case "unsupported-feature":
		return &RuntimeError{Type: "UnsupportedFeature", Message: hostError.Detail}
	case "toolchain":
		message = "DataWeave toolchain could not be verified"
	case "process":
		message = "DataWeave engine process failed"
	case "protocol":
		message = "DataWeave engine returned an invalid response"
	default:
		return err
	}
	return dataWeaveToolchainError(message+". Run glade toolchain status dataweave for details. "+
		"To reinstall, run glade toolchain install dataweave", err)
}

func dataWeaveToolchainError(message string, cause error) error {
	return &dataWeaveToolchainFailure{RuntimeError: &RuntimeError{Type: "UnsupportedFeature", Message: message}, cause: cause}
}

// The structured diagnostic is safe to show. The cause may contain process
// stderr or local paths and is available only through error inspection.
type dataWeaveToolchainFailure struct {
	*RuntimeError
	cause error
}

func (e *dataWeaveToolchainFailure) Unwrap() []error { return []error{e.RuntimeError, e.cause} }

func dataWeaveScriptObject(receiver Value) bool {
	if receiver.Kind != ValueObject {
		return false
	}
	if strings.EqualFold(receiver.Type, "DataWeave.Script") {
		return true
	}
	_, _, generated := dataWeaveGeneratedResource(receiver.Type)
	return generated
}

func dataWeaveScriptHandleName(receiver Value) (string, bool) {
	if receiver.Kind != ValueObject {
		return "", false
	}
	if strings.EqualFold(receiver.Type, "DataWeave.Script") {
		name := receiver.Fields["name"].Text
		return name, name != ""
	}
	_, name, generated := dataWeaveGeneratedResource(receiver.Type)
	return name, generated
}

func dataWeaveGeneratedResource(typeName string) (namespace, name string, ok bool) {
	const resourceType = "DataWeaveScriptResource"
	if !hasTypePrefixFold(typeName, resourceType) {
		prefix, tail, separated := strings.Cut(typeName, ".")
		if !separated || !hasTypePrefixFold(tail, resourceType) {
			return "", "", false
		}
		namespace, typeName = prefix, tail
	}
	name = typeName[len(resourceType)+1:]
	return namespace, name, name != "" && !strings.Contains(name, ".")
}
