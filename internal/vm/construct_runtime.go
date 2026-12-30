package vm

import (
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func (vm *VM) allowsReflectionClassConstruction(target, typeName string, class Class) bool {
	if target == "" {
		return false
	}
	return strings.EqualFold(target, typeName) ||
		strings.EqualFold(target, class.Name) ||
		strings.EqualFold(target, class.runtimeName()) ||
		strings.EqualFold(target, vm.classTypeToken(class))
}

func reflectionConstructableAccess(access string) bool {
	switch strings.ToLower(strings.TrimSpace(access)) {
	case "public", "global", "webservice":
		return true
	default:
		return false
	}
}

func (vm *VM) reflectionConstructableClass(class Class) bool {
	if strings.Contains(class.Name, ".") && vm.classIsTestScoped(class.Name) {
		return true
	}
	return reflectionConstructableAccess(class.Access)
}

// resolveConstructorTypeName canonicalizes a constructor's type name and, for
// non-collection / non-SObject names, resolves it against the current execution
// context (nested types, namespace top-level classes, unique nested types). It
// is the name-resolution prologue of constructValueWithLiteral, separated so the
// construction switch reads as pure dispatch.
func (vm *VM) resolveConstructorTypeName(typeName string, args []Value, namedArgs map[string]Value) string {
	if record, ok := vm.explicitSchemaRecordType(typeName); ok {
		return "Schema." + record
	}
	// An explicit System qualification selects the platform runtime type even
	// when the project defines an unqualified class with the same short name.
	// Canonical runtime values are stored without the System prefix.
	if len(typeName) > len("System.") && strings.EqualFold(typeName[:len("System.")], "System.") {
		if platformType := typeName[len("System."):]; isCanonicalRuntimeTypeName(platformType) {
			return canonicalRuntimeTypeName(platformType)
		}
	}
	constructorClassSelected := false
	if !strings.Contains(typeName, ".") {
		resolved := vm.resolveTypeNameInCurrentExecutionContext(typeName)
		topLevel, topLevelOK := vm.resolveCurrentNamespaceTopLevelClassName(typeName)
		if topLevelOK && isCanonicalRuntimeTypeName(resolved) && vm.classConstructorCanAccept(topLevel, args, namedArgs) {
			typeName = topLevel
			constructorClassSelected = true
		} else if resolved != "" && vm.classConstructorCanAccept(resolved, args, namedArgs) {
			typeName = resolved
			constructorClassSelected = true
		} else if topLevelOK && vm.classConstructorCanAccept(topLevel, args, namedArgs) {
			typeName = topLevel
			constructorClassSelected = true
		} else if resolved, ok := vm.resolveTopLevelClassName(typeName); ok && vm.classConstructorCanAccept(resolved, args, namedArgs) {
			typeName = resolved
			constructorClassSelected = true
		}
	}
	if isCanonicalRuntimeTypeName(typeName) {
		typeName = canonicalRuntimeTypeName(typeName)
	}
	if !strings.Contains(typeName, ".") && isCommonSObjectTypeName(typeName) && len(namedArgs) == 0 {
		if resolved := vm.resolveNestedTypeNameInCurrentExecutionContext(typeName); resolved != "" && vm.classConstructorCanAccept(resolved, args, namedArgs) {
			typeName = resolved
		} else if resolved, ok := vm.resolveCurrentNamespaceTopLevelClassName(typeName); ok && vm.classConstructorCanAccept(resolved, args, namedArgs) {
			typeName = resolved
		}
	}
	if !constructorClassSelected && collectionBase(typeName) == "" && !isMapType(typeName) && !isCanonicalRuntimeTypeName(typeName) && !vm.isSObjectType(typeName) && !isCommonSObjectTypeName(typeName) {
		if resolved := vm.resolveTypeNameInCurrentExecutionContext(typeName); resolved != "" && !strings.EqualFold(resolved, typeName) {
			typeName = resolved
		} else if resolved, ok := vm.resolveTopLevelClassName(typeName); ok {
			typeName = resolved
		} else if resolved, ok := vm.resolveClassName(typeName); ok {
			if !strings.Contains(typeName, ".") && !strings.Contains(resolved, ".") {
				if nested, nestedOK := vm.resolveUniqueNestedTypeName(typeName); nestedOK {
					typeName = nested
				} else {
					typeName = resolved
				}
			} else {
				typeName = resolved
			}
		} else if resolved, ok := vm.resolveUniqueNestedTypeName(typeName); ok {
			typeName = resolved
		} else {
			typeName = canonicalRuntimeTypeName(typeName)
		}
	}
	if collectionBase(typeName) == "" && !isMapType(typeName) && !strings.Contains(typeName, ".") && !isCommonSObjectTypeName(typeName) && !isCanonicalRuntimeTypeName(typeName) {
		if _, ok := vm.lookupClass(typeName); !ok {
			if nested, nestedOK := vm.resolveOnlyNestedTypeName(typeName); nestedOK {
				typeName = nested
			}
		}
	}
	return typeName
}

// constructCollectionValue handles the List, Set, and Map constructors. It
// returns handled=false when typeName is not a collection type so the caller
// continues with platform and user-class construction.
func (vm *VM) constructCollectionValue(typeName string, args []Value, namedArgs map[string]Value, literalArgs bool) (Value, bool, error) {
	if literalArgs {
		if err := vm.numericSlotCollectionLiteral(typeName, args); err != nil {
			return Null, true, err
		}
	}
	switch {
	case collectionBase(typeName) == "List":
		if len(namedArgs) > 0 {
			return Null, true, fmt.Errorf("List constructor does not accept named fields")
		}
		if !literalArgs && len(args) == 1 && args[0].Kind == ValueInt {
			v, err := vm.constructArrayValue(typeName, args[0])
			vm.markCollectionRefsEscaped(v)
			vm.rememberLocalOnlyCollection(v)
			return v, true, err
		}
		if !literalArgs && len(args) == 1 && args[0].Kind == ValueList {
			if elementType, ok := collectionElementType(typeName); ok && collectionBase(elementType) != "" {
				if element, err := vm.coerceAssignable(elementType, args[0]); err == nil {
					v, err := vm.coerceAssignable(typeName, List(element))
					vm.markCollectionRefsEscaped(v)
					vm.rememberLocalOnlyCollection(v)
					return v, true, err
				}
			}
		}
		// A typed null list supplies zero members to the copy constructor.
		if !literalArgs && len(args) == 1 && (args[0].Kind == ValueList || args[0].Kind == ValueSet || typedNullCollectionBase(args[0]) == "List") {
			value := List(append([]Value(nil), collectionMembers(args[0])...)...)
			// Copying native Id slots preserves their membership.
			if element, ok := collectionElementType(typeName); ok && strings.EqualFold(canonicalRuntimePlatformType(element), "Id") && args[0].Kind == ValueList {
				value.nativeListMembership = args[0].nativeListMembership
			}
			v, err := vm.coerceAssignable(typeName, value)
			// A List built from a field map's key set remembers where the names
			// came from, so a Set built from it renders like the key set
			// (review_round9 ks_list_set). Iteration keeps the platform order.
			if vm.heapMaySample && err == nil {
				vm.sampleMapKeys(args[0], v)
			}
			if err == nil && args[0].describeKeySetText {
				v.describeKeySetText = true
			}
			vm.markCollectionRefsEscaped(v)
			vm.rememberLocalOnlyCollection(v)
			return v, true, err
		}
		v, err := vm.coerceAssignable(typeName, List(args...))
		vm.markCollectionRefsEscaped(v)
		vm.rememberLocalOnlyCollection(v)
		return v, true, err
	case collectionBase(typeName) == "Set":
		if len(namedArgs) > 0 {
			return Null, true, fmt.Errorf("Set constructor does not accept named fields")
		}
		if !literalArgs && len(args) == 1 && (args[0].Kind == ValueList || args[0].Kind == ValueSet) {
			v, err := vm.constructTrackedSet(typeName, collectionMembers(args[0]), false, &Result{})
			// A Set built from a field map's key set renders like it
			// (review_round8 ks_copy); only the text order carries over, and
			// the copy stays writable.
			if args[0].describeKeySetText && err == nil {
				v.describeKeySetText = true
			}
			vm.markCollectionRefsEscaped(v)
			vm.rememberLocalOnlyCollection(v)
			return v, true, err
		}
		v, err := vm.constructTrackedSet(typeName, args, literalArgs, &Result{})
		vm.markCollectionRefsEscaped(v)
		vm.rememberLocalOnlyCollection(v)
		return v, true, err
	case isMapType(typeName):
		if len(namedArgs) != 0 {
			return Null, true, fmt.Errorf("Map constructor does not accept named fields")
		}
		if len(args) > 0 && allMapEntryValues(args) {
			value := Map()
			value.Type = typeName
			for _, entry := range args {
				keyValue := entry.Fields["__key"]
				item := entry.Fields["__value"]
				key, coerced, err := writeTo(value).entry(vm, keyValue, item, initialWrite, nil)
				if err != nil {
					return Null, true, fmt.Errorf("Map constructor: %w", err)
				}
				encodedKey, err := vm.mapEntryKey(value, key)
				if err != nil {
					return Null, true, err
				}
				if _, exists := value.Coll.GetMap()[encodedKey]; !exists {
					value.AddMapOrder(encodedKey)
				}
				if vm.heapMaySample {
					coerced = vm.mapInteger(coerced)
				}
				value.Coll.GetMap()[encodedKey] = coerced
				value.Coll.GetMapKeys()[encodedKey] = key
			}
			vm.markCollectionRefsEscaped(value)
			vm.rememberLocalOnlyCollection(value)
			return value, true, nil
		}
		if len(args) == 1 && args[0].Kind == ValueMap {
			value := Map()
			value.Type = typeName
			// A copy constructed from a describe field map retains its
			// case-insensitive field lookup; putAll into an ordinary map does not.
			source := args[0]
			if isSObjectFieldMapValue(source) {
				source = vm.copySObjectFieldMapEntries(source)
			}
			if source.Runtime == copiedSObjectFieldMapRuntime {
				value.Runtime = copiedSObjectFieldMapRuntime
			}
			for _, rawKey := range orderedValueMapKeys(source) {
				item := source.Coll.GetMap()[rawKey]
				keyValue := mapStoredKey(source, rawKey)
				if isGlobalDescribeMap(source) && keyValue.Kind == ValueString && hasUpperCaseLetter(keyValue.Text) {
					// The global describe stores case aliases for lookups; a copy holds
					// only its lower-case keys (org capture global_describe_size).
					continue
				}
				key, coerced, err := writeTo(value).entry(vm, keyValue, item, initialWrite, nil)
				if err != nil {
					return Null, true, fmt.Errorf("Map constructor: %w", err)
				}
				encodedKey, err := vm.mapEntryKey(value, key)
				if err != nil {
					return Null, true, err
				}
				if _, exists := value.Coll.GetMap()[encodedKey]; !exists {
					value.AddMapOrder(encodedKey)
				}
				value.Coll.GetMap()[encodedKey] = coerced
				value.Coll.GetMapKeys()[encodedKey] = key
			}
			vm.markCollectionRefsEscaped(value)
			vm.rememberLocalOnlyCollection(value)
			return value, true, nil
		}
		if len(args) == 1 && (args[0].Kind == ValueList || args[0].Kind == ValueMap || typedNullCollectionBase(args[0]) == "List" || (args[0].Kind == ValueNull && isMapType(args[0].Type))) {
			source := args[0]
			if source.Kind == ValueNull {
				return Null, true, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
			}
			if source.Kind == ValueMap {
				records, ok := queryResultRecordsList(source)
				if !ok {
					return Null, true, fmt.Errorf("Map constructor does not accept positional values")
				}
				source = records
			}
			value, err := vm.mapFromSObjectList(typeName, source)
			if err != nil {
				return Null, true, err
			}
			vm.markCollectionRefsEscaped(value)
			vm.rememberLocalOnlyCollection(value)
			return value, true, nil
		}
		if len(args) != 0 {
			return Null, true, fmt.Errorf("Map constructor does not accept positional values (%s)", valueShape(args[0]))
		}
		value := Map()
		value.Type = typeName
		vm.rememberLocalOnlyCollection(value)
		return value, true, nil
	}
	return Null, false, nil
}

// copySObjectFieldMapEntries materializes the observable lower-case keys of a
// describe field map. Its internal alias entries are not independent map keys.
func (vm *VM) copySObjectFieldMapEntries(source Value) Value {
	value := Map()
	value.Type = "Map<String,Schema.SObjectField>"
	value.Runtime = copiedSObjectFieldMapRuntime
	keys, _ := vm.sObjectFieldMapCanonicalKeySet(source)
	for _, key := range keys.Coll.GetSet() {
		encoded := mapKey(key)
		item, ok := source.Coll.GetMap()[encoded]
		if !ok {
			item, ok = vm.specialMapLookup(source, key)
		}
		if !ok {
			continue
		}
		value.Coll.GetMap()[encoded] = item
		value.Coll.GetMapKeys()[encoded] = key
		value.AddMapOrder(encoded)
	}
	return value
}

func (vm *VM) constructValueWithLiteral(typeName string, args []Value, namedArgs map[string]Value, result *Result, literalArgs bool) (Value, error) {
	return vm.constructValueWithOptions(typeName, args, namedArgs, result, constructionOptions{literalArgs: literalArgs})
}

type constructionOptions struct {
	namedArgOrder    []string
	literalArgs      bool
	reflectionTarget string
}

func (vm *VM) constructValueWithOptions(typeName string, args []Value, namedArgs map[string]Value, result *Result, opts constructionOptions) (Value, error) {
	explicitSystemRuntimeType := len(typeName) > len("System.") &&
		strings.EqualFold(typeName[:len("System.")], "System.") &&
		isCanonicalRuntimeTypeName(typeName[len("System."):])
	typeName = vm.resolveConstructorTypeName(typeName, args, namedArgs)
	if hasTypePrefixFold(typeName, "ConnectApi") {
		if generated, ok := lookupGeneratedPlatformTypeNamed(typeName); ok {
			if class, registered := vm.classEntry(generated.Name); !registered || class.PlatformType {
				if value, handled, err := vm.constructConnectAPIValue(generated, args, namedArgs); handled || err != nil {
					return value, err
				}
			}
		}
	}
	// Native winter27_context controls show these platform constructors abort
	// outside test or UI execution, before Apex catch clauses can run.
	if vm.testContext == nil && !vm.uiExceptionContext && vm.currentPage.Kind != ValueObject {
		name := strings.TrimPrefix(strings.ToLower(typeName), "system.")
		switch name {
		case "aurahandledexception", "invalidparametervalueexception", "noaccessexception", "nodatafoundexception", "touchhandledexception":
			class, found := vm.lookupClass(typeName)
			if explicitSystemRuntimeType || !found || class.PlatformType {
				return Null, &RuntimeError{Type: "System.LimitException", Message: "Can only throw this exception type from VisualForce or Aura context"}
			}
		}
	}
	if strings.HasPrefix(strings.ToLower(typeName), "flow.interview.") {
		if len(args) != 1 || args[0].Kind != ValueMap || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects input variable map", typeName)
		}
		name := typeName[len("Flow.Interview."):]
		if _, registered := vm.classEntry(typeName); !registered && !vm.hasFlowInterview(name) {
			return Null, newExceptionError("System.TypeException", "Invalid type: "+typeName)
		}
		interview := Object(typeName)
		interview.Fields["flowName"] = String(name)
		interview.Fields["variables"] = args[0]
		return interview, nil
	}
	if scalarConstructorForbidden(typeName) {
		return Null, fmt.Errorf("Type cannot be constructed: %s", strings.TrimPrefix(typeName, "System."))
	}
	if value, handled, err := vm.constructCollectionValue(typeName, args, namedArgs, opts.literalArgs); handled || err != nil {
		if err == nil && value.Kind == ValueList {
			element, _ := collectionElementType(typeName)
			value.listOrigin = ordinaryList
			if strings.EqualFold(element, "SObject") {
				value.listOrigin = allocatedSObjectList
			}
		}
		return value, err
	}
	if strings.EqualFold(typeName, "XmlStreamReader") {
		// XML oracle R162: null is a valid overload argument with a native NPE.
		if len(args) == 1 && len(namedArgs) == 0 && args[0].Kind == ValueNull {
			return Null, xmlNullArgument(1)
		}
		if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueString {
			return Null, fmt.Errorf("XmlStreamReader constructor expects XML String")
		}
		return newXmlStreamReader(args[0].Text)
	}
	if strings.EqualFold(typeName, "Continuation") {
		return newContinuation(args, namedArgs)
	}
	if strings.EqualFold(typeName, "VisualEditor.DataRow") {
		if (len(args) != 2 && len(args) != 3) || len(namedArgs) != 0 {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor expects label, value, and optional selected")
		}
		if args[0].Kind != ValueString && args[0].Kind != ValueNull {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor expects label String")
		}
		if len(args) == 3 && args[2].Kind != ValueBool {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor selected expects Boolean")
		}
		row := Object("VisualEditor.DataRow")
		row.Fields["label"] = args[0]
		row.Fields["value"] = args[1]
		row.Fields["selected"] = Bool(false)
		if len(args) == 3 {
			row.Fields["selected"] = args[2]
		}
		return row, nil
	}
	if strings.EqualFold(typeName, "VisualEditor.DynamicPickListRows") {
		return newVisualEditorDynamicPickListRows(args, namedArgs)
	}
	if strings.EqualFold(typeName, "Auth.UserData") {
		return constructAuthUserData(args, namedArgs)
	}
	if strings.EqualFold(typeName, "Auth.VerificationResult") {
		return constructAuthVerificationResult(args, namedArgs)
	}
	if isJweTokenType(typeName) {
		if class, registered := vm.lookupClass(typeName); !registered || class.PlatformType {
			return constructJweToken(args, namedArgs)
		}
	}
	if strings.EqualFold(typeName, "Auth.TokenValidationResult") {
		if len(namedArgs) != 0 || len(args) != 1 || (args[0].Kind != ValueBool && args[0].Kind != ValueNull) {
			return Null, fmt.Errorf("Auth.TokenValidationResult constructor expects Boolean")
		}
		value := Object("Auth.TokenValidationResult")
		value.Fields["isValid"] = args[0]
		return value, nil
	}
	if strings.EqualFold(typeName, "Auth.JWTBearerTokenExchange") && len(args) == 2 && len(namedArgs) == 0 {
		// The two-argument constructor keeps the endpoint and the signed JWS
		// so a missing certificate can surface when the request is made.
		exchange := Object("Auth.JWTBearerTokenExchange")
		exchange.Fields["tokenEndpoint"] = args[0]
		exchange.Fields["jws"] = args[1]
		return exchange, nil
	}
	if strings.EqualFold(typeName, "Auth.JWT") {
		if len(args) != 0 {
			return Null, fmt.Errorf("Auth.JWT constructor expects 0 arguments")
		}
		jwt := newAuthJWT()
		for field, value := range namedArgs {
			jwt.Fields[field] = value
		}
		return jwt, nil
	}
	if strings.EqualFold(typeName, "compression.ZipWriter") || strings.EqualFold(typeName, "compression.ZipReader") {
		class, registered := vm.lookupClass(typeName)
		// A source-defined class retains constructor precedence. Require actual
		// generated members as well as passive shape; an empty source class is
		// also passive but must not become a native ZIP object.
		if !registered || (len(class.Methods) > 0 && passiveRuntimeClass(class)) {
			switch strings.ToLower(typeName) {
			case "compression.zipwriter":
				if len(args) != 0 || len(namedArgs) != 0 {
					return Null, fmt.Errorf("compression.ZipWriter constructor expects 0 arguments")
				}
				return newCompressionZipWriter(), nil
			case "compression.zipreader":
				if len(args) != 1 || len(namedArgs) != 0 || (args[0].Kind != ValueNull && (args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "Blob"))) {
					return Null, fmt.Errorf("compression.ZipReader constructor expects Blob archive")
				}
				return vm.newCompressionZipReader(args[0])
			}
		}
	}
	if value, handled, err := constructProcessPluginDescribeResultParameter(typeName, args, namedArgs); handled || err != nil {
		return value, err
	}
	if generated, ok := lookupGeneratedPlatformTypeNamed(typeName); ok {
		if value, handled, err := vm.constructGeneratedMetadataDTO(generated, args, namedArgs); handled || err != nil {
			return value, err
		}
	}
	if class, ok := vm.lookupClass(typeName); ok && (!vm.isSObjectType(typeName) || vm.classConstructorCanAccept(typeName, args, namedArgs)) && !platformVersionTypeName(typeName) && !explicitSystemRuntimeType {
		typeName = class.runtimeName()
		if class.IsInterface {
			return Null, fmt.Errorf("cannot instantiate interface %s", typeName)
		}
		reflectionConstruction := vm.allowsReflectionClassConstruction(opts.reflectionTarget, typeName, class)
		if !reflectionConstruction {
			if err := vm.checkClassAccess(typeName, typeName); err != nil {
				return Null, err
			}
		}
		if reflectionConstruction && vm.currentCallerNamespace() != class.Namespace && !vm.reflectionConstructableClass(class) {
			return Null, fmt.Errorf("%s is not instantiable through Type.newInstance", typeName)
		}
		if class.IsAbstract {
			return Null, fmt.Errorf("cannot instantiate abstract class %s", typeName)
		}
		if len(class.EnumValues) > 0 {
			return Null, fmt.Errorf("cannot instantiate enum %s", typeName)
		}
		// A resolved source class can shadow a platform type without inheriting
		// the platform type's constructor restrictions.
		if class.PlatformType && generatedPlatformConstructorUnsupported(typeName) {
			return Null, unsupportedCallError(typeName + " constructor")
		}
		if err := vm.ensureClassInitialized(typeName); err != nil {
			return Null, err
		}
		class, _ = vm.lookupClass(typeName)
		passiveDTO := generatedPlatformTypeName(typeName) && passiveRuntimeClass(class) && vm.isPassivePlatformDTOType(typeName)
		isSObjectCtor := vm.isSObjectType(typeName)
		object := Object(typeName)
		vm.rememberLocalOnlyObject(object)
		// R202/X010: source-defined exceptions carry their construction
		// location, just like exceptions constructed by the platform path.
		// Only an exception reads the frames; capturing them qualifies every
		// frame's symbol, which every other `new` would pay for nothing.
		if isExceptionType(typeName) {
			if class.PlatformType {
				object.exceptionFlags |= exceptionPlatformClass
			}
			// The uncaught anonymous rows in exception_rhs_call_frames/org.tsv
			// cover an empty nested exception owned by the throwing class.
			if len(vm.callStack) == 1 && vm.callStack[0].anonymousDirectCandidate {
				entry := &vm.callStack[0]
				owner := classNameFromMethod(entry.Symbol)
				member, nested := strings.CutPrefix(strings.ToLower(class.Name), strings.ToLower(owner)+".")
				entry.anonymousDirectThrow = owner != "" && nested && !strings.Contains(member, ".") &&
					class.Nested && !class.Dependency && !class.PlatformType && class.Namespace == "" &&
					class.APIVersion == entry.APIVersion && strings.EqualFold(class.SuperClass, "Exception") &&
					len(class.Fields) == 0 && len(class.StaticFields) == 0 && len(class.Methods) == 0 &&
					len(class.Constructors) == 0 && len(class.Interfaces) == 0 &&
					len(class.StaticInitializers) == 0 && len(class.InstanceInitializers) == 0
			}
			object = annotateConstructedException(object, vm.exceptionFrames(vm.rawStackFrames()))
		}
		if !passiveDTO {
			for field, value := range namedArgs {
				object.Fields[field] = value
			}
		}
		vm.initializeFields(&object, typeName)
		initializeGeneratedPlatformValue(&object)
		if isSObjectCtor {
			vm.initializeConstructedSObjectSchemaDefaults(&object, typeName)
		}
		if passiveDTO {
			vm.initializePassiveCollectionFields(&object, typeName)
		}
		if passiveDTO {
			vm.bindPassiveNamedConstructorFields(&object, namedArgs)
		} else {
			for field, value := range namedArgs {
				object.Fields[field] = value
			}
		}
		ctorArgs := args
		ctor, matchedCtor, ambiguous := vm.matchConstructor(class, args)
		if passiveDTO && len(namedArgs) != 0 {
			ctor, ctorArgs, matchedCtor, ambiguous = vm.matchConstructorWithNamedArgs(class, args, namedArgs)
		}
		legacyCaller := vm.currentMethod.usesLegacyHierarchyOrgDefaults()
		if reflectionConstruction {
			legacyCaller = class.usesLegacyHierarchyOrgDefaults()
		}
		if matchedCtor && explicitConstructorChain(ctor) == "this" {
			// A delegating constructor supplies the constructing frame for
			// its own class's initializers.
			legacyCaller = ctor.usesLegacyHierarchyOrgDefaults()
		}
		if !matchedCtor || vm.laterInitializers(class, ctor) != "this" {
			if err := vm.runInstanceInitializers(class, ctor, object, result, legacyCaller); err != nil {
				return Null, err
			}
		}
		if _, set := object.Fields["__messageSet"]; set && isExceptionType(typeName) {
			// The constructor of Exception runs after the initializer blocks and
			// clears a message that one of them set.
			// NATIVE VmBlock internal/apextest/testdata/conformance/exception-own-message/org.tsv
			for _, name := range []string{"message", "__messageSet"} {
				vm.heapFieldChange(object, name, Value{})
				delete(object.Fields, name)
			}
		}
		if !passiveDTO {
			delete(object.Fields, sobjectExplicitFieldsField)
			for _, field := range sObjectConstructorNamedArgFields(typeName, isSObjectCtor, namedArgs, opts.namedArgOrder) {
				value := namedArgs[field]
				if isSObjectCtor {
					vm.setExplicitSObjectFieldValue(&object, field, value)
				} else {
					object.Fields[field] = value
				}
			}
		}
		if matchedCtor {
			if err := vm.commerceInventoryOutsideTestError(typeName); err != nil {
				return Null, err
			}
			if class.PlatformType {
				if err := validateCartConstructor(typeName, ctorArgs); err != nil {
					return Null, err
				}
			}
			if err := vm.callImplicitSuperConstructor(class, ctor, object, result); err != nil {
				return Null, err
			}
			constructed, err := vm.callConstructorWithReceiver(class, ctor, object, ctorArgs, result)
			if err != nil {
				return Null, err
			}
			if constructed.Kind == ValueObject {
				object = constructed
			}
			// Linked platform stubs can lack the generated-constructor marker.
			// Native Cache exception captures confirm String message initialization;
			// every platform exception constructor shape ((), (String), (Exception),
			// (String, Exception)) mirrors the generated-platform path. Source
			// constructors and executable bodies are preserved.
			if class.PlatformType && ctor.IsConstructor && len(ctor.Program.Instructions) == 0 &&
				isExceptionType(typeName) && len(ctor.Params) == len(ctorArgs) &&
				exceptionConstructorArgsCanApply(typeName, ctorArgs) {
				if _, err := applyExceptionConstructorArgs(&object, ctorArgs); err != nil {
					return Null, err
				}
			}
			if passiveDTO {
				bindPassiveConstructorArgs(&object, ctor, ctorArgs)
				vm.bindPassivePaymentConstructor(&object, ctor, ctorArgs)
				bindCartValidationOutputRelatedEntity(&object, ctorArgs)
				bindCommerceConstructorAliases(&object)
			}
		} else if ambiguous {
			return Null, fmt.Errorf("ambiguous %s constructor with %d argument(s)", typeName, len(args))
		} else if len(args) != 0 {
			if isExceptionType(typeName) {
				handled, err := applyExceptionConstructorArgs(&object, args)
				if err != nil {
					return Null, err
				}
				if handled {
					if err := vm.callImplicitSuperConstructor(class, Method{}, object, result); err != nil {
						return Null, err
					}
					return object, nil
				}
			}
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		} else {
			if err := vm.callImplicitSuperConstructor(class, Method{}, object, result); err != nil {
				return Null, err
			}
			if vm.heapMaySample {
				vm.noteImplicitConstruction(&class)
			}
		}
		if !passiveDTO {
			delete(object.Fields, sobjectExplicitFieldsField)
			for _, field := range sObjectConstructorNamedArgFields(typeName, isSObjectCtor, namedArgs, opts.namedArgOrder) {
				value := namedArgs[field]
				if isSObjectCtor {
					vm.setExplicitSObjectFieldValue(&object, field, value)
				} else {
					object.Fields[field] = value
				}
			}
		}
		return object, nil
	}
	switch typeName {
	case "Location":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Location constructor expects 0 arguments")
		}
		return newLocation(Null, Null), nil
	case "Apex.Stack":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Apex.Stack constructor expects 0 arguments")
		}
		stack := Object("Apex.Stack")
		stack.Fields["values"] = List()
		return stack, nil
	case "ApexPages.Action":
		if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueString {
			return Null, fmt.Errorf("ApexPages.Action constructor expects expression String")
		}
		action := Object("ApexPages.Action")
		action.Fields["expression"] = args[0]
		return action, nil
	case "ApexPages.Component", "ApexPages.ComponentIteration":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return newApexPagesComponentValue(typeName), nil
	case "Http":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Http constructor expects 0 arguments")
		}
		return Object("Http"), nil
	case "HttpRequest":
		if len(args) != 0 {
			return Null, fmt.Errorf("HttpRequest constructor expects 0 arguments")
		}
		request := newHttpRequest()
		for field, value := range namedArgs {
			request.Fields[field] = value
		}
		return request, nil
	case "HttpResponse":
		if len(args) != 0 {
			return Null, fmt.Errorf("HttpResponse constructor expects 0 arguments")
		}
		response := newHttpResponse()
		for field, value := range namedArgs {
			response.Fields[field] = value
		}
		return response, nil
	case "Database.DMLOptions", "Database.DmlOptions", "DMLOptions", "DmlOptions":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.DMLOptions constructor expects 0 arguments")
		}
		options := newDatabaseDMLOptions()
		for field, value := range namedArgs {
			options.Fields[field] = value
		}
		return options, nil
	case "Database.UnitOfWork":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.UnitOfWork constructor expects 0 arguments")
		}
		if len(namedArgs) != 0 {
			return Null, fmt.Errorf("Database.UnitOfWork constructor does not accept named arguments")
		}
		return newDatabaseUnitOfWork(), nil
	case "Database.AssignmentRuleHeader":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.AssignmentRuleHeader constructor expects 0 arguments")
		}
		return newDatabaseHeaderObject("Database.AssignmentRuleHeader"), nil
	case "Database.DuplicateRuleHeader":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.DuplicateRuleHeader constructor expects 0 arguments")
		}
		return newDatabaseHeaderObject("Database.DuplicateRuleHeader"), nil
	case "Database.EmailHeader":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.EmailHeader constructor expects 0 arguments")
		}
		return newDatabaseHeaderObject("Database.EmailHeader"), nil
	case "Database.LocaleOptions":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.LocaleOptions constructor expects 0 arguments")
		}
		return Object("Database.LocaleOptions"), nil
	case "Database.Cursor":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.Cursor constructor expects 0 arguments")
		}
		return Object("Database.Cursor"), nil
	case "Database.CursorFetchResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.CursorFetchResult constructor expects 0 arguments")
		}
		obj := Object("Database.CursorFetchResult")
		obj.Fields["records"] = List()
		obj.Fields["nextIndex"] = Int(0)
		obj.Fields["numDeletedRecords"] = Int(0)
		obj.Fields["done"] = Bool(false)
		return obj, nil
	case "Database.DeletedRecord":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.DeletedRecord constructor expects 0 arguments")
		}
		obj := Object("Database.DeletedRecord")
		obj.Fields["id"] = Null
		obj.Fields["deletedDate"] = Null
		return obj, nil
	case "Database.EmptyRecycleBinResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.EmptyRecycleBinResult constructor expects 0 arguments")
		}
		obj := Object("Database.EmptyRecycleBinResult")
		obj.Fields["success"] = Bool(false)
		obj.Fields["id"] = Null
		obj.Fields["errors"] = List()
		return obj, nil
	case "Database.DeleteResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.DeleteResult constructor expects 0 arguments")
		}
		obj := Object("Database.DeleteResult")
		obj.Fields["success"] = Bool(false)
		obj.Fields["id"] = Null
		obj.Fields["errors"] = List()
		return obj, nil
	case "Database.GetDeletedResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.GetDeletedResult constructor expects 0 arguments")
		}
		obj := Object("Database.GetDeletedResult")
		obj.Fields["deletedRecords"] = List()
		obj.Fields["earliestDateAvailable"] = Null
		obj.Fields["latestDateCovered"] = Null
		return obj, nil
	case "Database.GetUpdatedResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.GetUpdatedResult constructor expects 0 arguments")
		}
		obj := Object("Database.GetUpdatedResult")
		obj.Fields["ids"] = List()
		obj.Fields["latestDateCovered"] = Null
		return obj, nil
	case "Database.MergeResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.MergeResult constructor expects 0 arguments")
		}
		obj := Object("Database.MergeResult")
		obj.Fields["success"] = Bool(false)
		obj.Fields["id"] = Null
		obj.Fields["errors"] = List()
		obj.Fields["mergedRecordIds"] = List()
		obj.Fields["updatedRelatedIds"] = List()
		return obj, nil
	case "Database.BatchableContextImpl":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.BatchableContextImpl constructor expects 0 arguments")
		}
		obj := Object("Database.BatchableContextImpl")
		return obj, nil
	case "Database.DuplicateError":
		if len(args) != 0 {
			return Null, fmt.Errorf("Database.DuplicateError constructor expects 0 arguments")
		}
		obj := Object("Database.DuplicateError")
		obj.Fields["duplicateresult"] = Null
		obj.Fields["fields"] = List()
		obj.Fields["message"] = Null
		obj.Fields["statusCode"] = Null
		return obj, nil
	case "AsyncOptions":
		if len(args) != 0 {
			return Null, fmt.Errorf("AsyncOptions constructor expects 0 arguments")
		}
		options := Object("AsyncOptions")
		options.Fields["maximumQueueableStackDepth"] = Null
		options.Fields["minimumQueueableDelayInMinutes"] = Null
		for field, value := range namedArgs {
			options.Fields[field] = value
		}
		return options, nil
	case "StaticResourceCalloutMock", "MultiStaticResourceCalloutMock":
		if len(args) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		mock := Object(typeName)
		mock.Fields["headers"] = typedMap("Map<String,String>")
		mock.Fields["statusCode"] = Int(200)
		if typeName == "MultiStaticResourceCalloutMock" {
			mock.Fields["staticResources"] = typedMap("Map<String,String>")
		}
		for field, value := range namedArgs {
			mock.Fields[field] = value
		}
		return mock, nil
	case "RestRequest":
		if len(args) != 0 {
			return Null, fmt.Errorf("RestRequest constructor expects 0 arguments")
		}
		request := newRestRequest()
		for field, value := range namedArgs {
			request.Fields[field] = value
		}
		return request, nil
	case "RestResponse":
		if len(args) != 0 {
			return Null, fmt.Errorf("RestResponse constructor expects 0 arguments")
		}
		response := newRestResponse()
		for field, value := range namedArgs {
			response.Fields[field] = value
		}
		return response, nil
	case "XmlStreamWriter":
		if len(args) != 0 {
			return Null, fmt.Errorf("XmlStreamWriter constructor expects 0 arguments")
		}
		if len(namedArgs) != 0 {
			return Null, fmt.Errorf("XmlStreamWriter constructor does not accept named arguments")
		}
		return newXmlStreamWriter(), nil
	case "Continuation":
		return newContinuation(args, namedArgs)
	case "PageReference", "ApexPages.PageReference":
		if len(args) > 1 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("PageReference constructor expects optional URL String or ApexPage record")
		}
		rawURL := ""
		if len(args) == 1 {
			if args[0].Kind == ValueNull {
				return Null, newExceptionError("NullPointerException", "Argument 1 cannot be null")
			}
			if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "ApexPage") {
				_, name, ok := objectFieldValue(args[0], "Name")
				if !ok || name.Kind != ValueString || strings.TrimSpace(name.Text) == "" {
					return Null, fmt.Errorf("PageReference ApexPage record expects Name")
				}
				rawURL = "/apex/" + strings.TrimSpace(name.Text)
			} else if args[0].Kind == ValueString {
				rawURL = args[0].Text
			} else {
				return Null, fmt.Errorf("PageReference constructor expects URL String or ApexPage record")
			}
		}
		return vm.rememberHeapPageReference(vm.newPageReference(rawURL)), nil
	case "Cookie", "System.Cookie":
		if len(namedArgs) != 0 {
			return Null, fmt.Errorf("Cookie constructor does not support named arguments")
		}
		if len(args) >= 2 {
			if _, isID := typedIDValueText(args[1]); isID {
				value, err := vm.coerceAssignable("String", args[1])
				if err != nil {
					return Null, err
				}
				args = append([]Value(nil), args...)
				args[1] = value
			}
		}
		return newCookie(args)
	case "Domain":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Domain constructor expects 0 arguments")
		}
		// Z003 observes compilation only; H024-H028 reject the getters.
		// An unparsed Domain has no observed org identity to populate.
		return Object("Domain"), nil
	case "DomainCreator":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("DomainCreator constructor expects 0 arguments")
		}
		return Object("DomainCreator"), nil
	case "VisualEditor.DataRow":
		if (len(args) != 2 && len(args) != 3) || len(namedArgs) != 0 {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor expects label, value, and optional selected")
		}
		if args[0].Kind != ValueString && args[0].Kind != ValueNull {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor expects label String")
		}
		if len(args) == 3 && args[2].Kind != ValueBool {
			return Null, fmt.Errorf("VisualEditor.DataRow constructor selected expects Boolean")
		}
		row := Object("VisualEditor.DataRow")
		row.Fields["label"] = args[0]
		row.Fields["value"] = args[1]
		row.Fields["selected"] = Bool(false)
		if len(args) == 3 {
			row.Fields["selected"] = args[2]
		}
		return row, nil
	case "VisualEditor.DynamicPickListRows":
		return newVisualEditorDynamicPickListRows(args, namedArgs)
	case "UserProvisioning.ProvisioningBatchable", "UserProvisioning.PluginBatchable":
		if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueList {
			return Null, fmt.Errorf("%s constructor expects List<SObject>", typeName)
		}
		value := Object(typeName)
		value.Fields["newRows"] = args[0]
		return value, nil
	case "UserProvisioning.CollectingBatchable":
		if len(args) != 3 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("UserProvisioning.CollectingBatchable constructor expects reconOffset, uprId, connectedAppId")
		}
		value := Object(typeName)
		value.Fields["reconOffset"] = args[0]
		value.Fields["uprId"] = args[1]
		value.Fields["connectedAppId"] = args[2]
		return value, nil
	case "UserProvisioning.LinkingBatchable":
		if len(args) != 1 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("UserProvisioning.LinkingBatchable constructor expects uprId")
		}
		value := Object(typeName)
		value.Fields["uprId"] = args[0]
		return value, nil
	case "UserProvisioning.CommittingBatchable", "UserProvisioning.DeletingBatchable", "UserProvisioning.UPASCleaningBatchable":
		if len(args) > 1 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects uprId", typeName)
		}
		value := Object(typeName)
		if len(args) == 1 {
			value.Fields["uprId"] = args[0]
		}
		return value, nil
	case "UserProvisioning.RequestingBatchable":
		if len(args) > 1 || len(namedArgs) != 0 || (len(args) == 1 && args[0].Kind != ValueList) {
			return Null, fmt.Errorf("UserProvisioning.RequestingBatchable constructor expects List<SObject>")
		}
		value := Object(typeName)
		if len(args) == 1 {
			value.Fields["newRows"] = args[0]
		}
		return value, nil
	case "Dom.Document":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Dom.Document constructor expects 0 arguments")
		}
		return newDomDocument(), nil
	case "Dom.XmlNode":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Dom.XmlNode constructor expects 0 arguments")
		}
		return newDomXmlNode("ELEMENT", "", "", ""), nil
	case "Auth.UserData":
		return constructAuthUserData(args, namedArgs)
	case "Auth.VerificationResult":
		return constructAuthVerificationResult(args, namedArgs)
	case "Auth.AuthConfiguration":
		return constructAuthConfigurationValue(args, namedArgs)
	case "Package.Version":
		return Null, fmt.Errorf("Package.Version cannot be constructed")
	case "Version":
		if len(args) != 2 && len(args) != 3 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Version constructor expects major, minor[, patch]")
		}
		version := Object("Version")
		fields := []string{"major", "minor", "patch"}
		for i, arg := range args {
			if arg.Kind == ValueNull && i < 2 {
				return Null, newExceptionError("System.NullPointerException", fmt.Sprintf("Argument %d cannot be null", i+1))
			}
			if arg.Kind == ValueNull || (arg.Kind == ValueInt && arg.Int < 0) {
				component := []string{"Major version", "Minor version", "Patch"}[i]
				return Null, newExceptionError("System.InvalidParameterValueException", component+" number is null or out of range (>= 0)")
			}
			if arg.Kind != ValueInt {
				return Null, fmt.Errorf("Version constructor expects Integer components")
			}
			version.Fields[fields[i]] = arg
		}
		if len(args) == 2 {
			version.Fields["patch"] = Null
		}
		version.Fields["__gladePatchSpecified"] = Bool(len(args) == 3)
		return version, nil
	case "Metadata.DeployContainer":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.DeployContainer constructor expects 0 arguments")
		}
		container := Object("Metadata.DeployContainer")
		container.Fields["components"] = typedList("List<Metadata.Metadata>")
		for field, value := range namedArgs {
			container.Fields[field] = value
		}
		return container, nil
	case "Metadata.CustomMetadata":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.CustomMetadata constructor expects 0 arguments")
		}
		metadata := Object("Metadata.CustomMetadata")
		metadata.Fields["description"] = Null
		metadata.Fields["fullName"] = Null
		metadata.Fields["label"] = Null
		metadata.Fields["protected_x"] = Null // Unset scalar DTO fields are null.
		metadata.Fields["values"] = typedList("List<Metadata.CustomMetadataValue>")
		for field, value := range namedArgs {
			metadata.Fields[field] = value
		}
		return metadata, nil
	case "Metadata.CustomMetadataValue":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.CustomMetadataValue constructor expects 0 arguments")
		}
		value := Object("Metadata.CustomMetadataValue")
		value.Fields["field"] = Null
		value.Fields["value"] = Null
		for field, fieldValue := range namedArgs {
			value.Fields[field] = fieldValue
		}
		return value, nil
	case "Metadata.CustomObject":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.CustomObject constructor expects 0 arguments")
		}
		metadata := Object("Metadata.CustomObject")
		metadata.Fields["deploymentStatus"] = Null
		metadata.Fields["description"] = Null
		metadata.Fields["enableActivities"] = Bool(false)
		metadata.Fields["enableReports"] = Bool(false)
		metadata.Fields["fullName"] = Null
		metadata.Fields["label"] = Null
		metadata.Fields["pluralLabel"] = Null
		for field, value := range namedArgs {
			metadata.Fields[field] = value
		}
		return metadata, nil
	case "Metadata.CustomField":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.CustomField constructor expects 0 arguments")
		}
		field := Object("Metadata.CustomField")
		field.Fields["description"] = Null
		field.Fields["externalId"] = Bool(false)
		field.Fields["fullName"] = Null
		field.Fields["label"] = Null
		field.Fields["required"] = Bool(false)
		field.Fields["type"] = Null
		field.Fields["unique"] = Bool(false)
		for name, value := range namedArgs {
			field.Fields[name] = value
		}
		return field, nil
	case "Metadata.Metadata":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.Metadata constructor expects 0 arguments")
		}
		metadata := Object("Metadata.Metadata")
		metadata.Fields["fullName"] = Null
		for field, value := range namedArgs {
			metadata.Fields[field] = value
		}
		return metadata, nil
	case "Metadata.DeployResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.DeployResult constructor expects 0 arguments")
		}
		result := metadataDeployResultConstructorObject()
		for field, value := range namedArgs {
			result.Fields[field] = value
		}
		return result, nil
	case "Metadata.DeployDetails":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.DeployDetails constructor expects 0 arguments")
		}
		details := metadataDeployDetailsObject()
		for field, value := range namedArgs {
			details.Fields[field] = value
		}
		return details, nil
	case "Metadata.DeployMessage":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.DeployMessage constructor expects 0 arguments")
		}
		message := metadataDeployMessageObject()
		for field, value := range namedArgs {
			message.Fields[field] = value
		}
		return message, nil
	case "Metadata.DeployCallbackContext":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.DeployCallbackContext constructor expects 0 arguments")
		}
		context := Object("Metadata.DeployCallbackContext")
		for field, value := range namedArgs {
			context.Fields[field] = value
		}
		return context, nil
	case "Metadata.AsyncResult":
		if len(args) != 0 {
			return Null, fmt.Errorf("Metadata.AsyncResult constructor expects 0 arguments")
		}
		result := metadataAsyncResultObject("0Af000000000001", true, "Succeeded", "")
		for field, value := range namedArgs {
			result.Fields[field] = value
		}
		return result, nil
	case "SelectOption":
		if len(args) < 2 || len(args) > 3 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("SelectOption constructor expects value, label[, disabled]")
		}
		for i, arg := range args {
			if arg.Kind == ValueNull {
				return Null, newExceptionError("System.NullPointerException", fmt.Sprintf("Argument %d cannot be null", i+1))
			}
		}
		value, err := vm.coerceAssignable("String", args[0])
		if err != nil {
			return Null, fmt.Errorf("SelectOption constructor value expects String: %w", err)
		}
		label, err := vm.coerceAssignable("String", args[1])
		if err != nil {
			return Null, fmt.Errorf("SelectOption constructor label expects String: %w", err)
		}
		disabled := Bool(false)
		escapeItem := Bool(true)
		if len(args) >= 3 {
			if args[2].Kind != ValueBool {
				return Null, fmt.Errorf("SelectOption constructor disabled expects Boolean")
			}
			disabled = args[2]
		}
		return newSelectOption(value, label, disabled, escapeItem), nil
	case "ApexPages.StandardController":
		if len(args) == 1 && len(namedArgs) == 0 && args[0].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument cannot be null")
		}
		if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueObject {
			return Null, fmt.Errorf("ApexPages.StandardController constructor expects SObject")
		}
		controller := Object("ApexPages.StandardController")
		controller.Fields["record"] = args[0]
		controller.Fields["__glade_caller_provided"] = Bool(true)
		return controller, nil
	case "ApexPages.KnowledgeArticleVersionStandardController":
		if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueObject {
			return Null, fmt.Errorf("ApexPages.KnowledgeArticleVersionStandardController constructor expects SObject")
		}
		controller := Object("ApexPages.KnowledgeArticleVersionStandardController")
		controller.Fields["record"] = args[0]
		return controller, nil
	case "ApexPages.StandardSetController":
		if len(args) == 1 && len(namedArgs) == 0 && args[0].Kind == ValueNull {
			return Null, newExceptionError("NullPointerException", "Argument 1 cannot be null")
		}
		if len(args) != 1 || len(namedArgs) != 0 || (args[0].Kind != ValueList && !(args[0].Kind == ValueObject && args[0].Type == "Database.QueryLocator")) {
			return Null, fmt.Errorf("ApexPages.StandardSetController constructor expects List or QueryLocator")
		}
		if args[0].Kind == ValueList && vm.testContext == nil && vm.CurrentPage().Fields["url"].Text == "" && !vm.inVisualforceRemoting() {
			return Null, NewUncatchablePlatformFault("No Visualforce context has been established!")
		}
		return newStandardSetController(args[0])
	case "ApexPages.Message":
		return newApexPagesMessage(args)
	case "Messaging.SendEmailResult":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.SendEmailResult constructor expects 0 arguments")
		}
		return newSendEmailResult(), nil
	case "Messaging.EmailFileAttachment":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.EmailFileAttachment constructor expects 0 arguments")
		}
		return newEmailFileAttachment(), nil
	case "Messaging.SingleEmailMessage":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return newSingleEmailMessage(), nil
	case "Messaging.MassEmailMessage":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return newMassEmailMessage(), nil
	case "Messaging.SendEmailOptions":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return Object(typeName), nil
	case "Messaging.CustomNotification":
		if len(namedArgs) != 0 || (len(args) != 0 && len(args) != 6) {
			return Null, fmt.Errorf("Messaging.CustomNotification constructor expects 0 or 6 arguments")
		}
		for _, arg := range args {
			if arg.Kind != ValueNull && arg.Kind != ValueString && !(arg.Kind == ValueObject && strings.EqualFold(arg.Type, "Id")) {
				return Null, fmt.Errorf("Messaging.CustomNotification constructor expects String arguments")
			}
		}
		return newCustomNotification(args), nil
	case "Messaging.PushNotification":
		if len(namedArgs) != 0 || len(args) > 1 {
			return Null, fmt.Errorf("Messaging.PushNotification constructor expects optional payload")
		}
		if len(args) == 1 && args[0].Kind != ValueMap {
			return Null, fmt.Errorf("Messaging.PushNotification constructor expects Map<String,Object> payload")
		}
		return newPushNotification(args), nil
	case "Messaging.ActionResult":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.ActionResult constructor expects 0 arguments")
		}
		return newActionResult(), nil
	case "Messaging.ActionResult.Builder", "Messaging.Builder":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return newActionResultBuilder(), nil
	case "Messaging.ActionableNotification":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.ActionableNotification constructor expects 0 arguments")
		}
		return newActionableNotification(), nil
	case "Messaging.ActionableNotification.Builder":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.ActionableNotification.Builder constructor expects 0 arguments")
		}
		return newActionableNotificationBuilder(), nil
	case "Messaging.InboundEmail":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.InboundEmail constructor expects 0 arguments")
		}
		return newInboundEmail(), nil
	case "Messaging.InboundEnvelope":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.InboundEnvelope constructor expects 0 arguments")
		}
		return newInboundEnvelope(), nil
	case "Messaging.InboundEmailResult":
		if len(args) != 0 || len(namedArgs) != 0 {
			return Null, fmt.Errorf("Messaging.InboundEmailResult constructor expects 0 arguments")
		}
		return newInboundEmailResult(), nil
	case "URL":
		if len(namedArgs) != 0 {
			return Null, fmt.Errorf("URL constructor does not accept named fields")
		}
		var raw string
		switch len(args) {
		case 1:
			if args[0].Kind == ValueNull {
				return Null, newExceptionError("System.NullPointerException", "Argument cannot be null.")
			}
			if args[0].Kind != ValueString {
				return Null, fmt.Errorf("URL constructor expects String")
			}
			raw = args[0].Text
		case 2:
			if args[0].Kind != ValueObject || args[0].Type != "URL" || args[1].Kind != ValueString {
				return Null, fmt.Errorf("URL constructor expects URL context and String spec")
			}
			baseRaw, err := platformScalarText(args[0], "URL")
			if err != nil {
				return Null, err
			}
			base, err := parseURLValue(baseRaw)
			if err != nil {
				return Null, err
			}
			ref, err := parseURLValue(args[1].Text)
			if err != nil {
				return Null, err
			}
			// A query-only spec replaces the final path segment (D103/D106).
			if ref.Path == "" && (ref.RawQuery != "" || ref.ForceQuery) {
				base.Path = base.Path[:strings.LastIndexByte(base.Path, '/')+1]
				base.RawPath = ""
			}
			raw = base.ResolveReference(ref).String()
		case 3, 4:
			if args[0].Kind != ValueString || args[1].Kind != ValueString || args[len(args)-1].Kind != ValueString {
				return Null, fmt.Errorf("URL constructor expects protocol, host, [port,] file")
			}
			protocol, host, file := args[0].Text, args[1].Text, args[len(args)-1].Text
			if len(args) == 4 {
				if args[2].Kind != ValueInt {
					return Null, fmt.Errorf("URL constructor port expects Integer")
				}
				host = fmt.Sprintf("%s:%d", host, args[2].Int)
			}
			raw = protocol + ":" + file
			if host != "" {
				raw = protocol + "://" + host + file
			}
		default:
			return Null, fmt.Errorf("URL constructor expects spec, context and spec, or protocol, host, [port,] file")
		}
		if err := validateURLConstructorValue(raw); err != nil {
			return Null, err
		}
		return platformScalar("URL", raw), nil
	}
	if generatedPlatformConstructorUnsupported(typeName) {
		return Null, unsupportedCallError(typeName + " constructor")
	}
	if value, handled, err := vm.constructGeneratedPlatformValue(typeName, args, namedArgs); handled || err != nil {
		return value, err
	}
	if componentApexRuntimeType(typeName) {
		if len(args) != 0 {
			return Null, fmt.Errorf("%s constructor expects 0 arguments", typeName)
		}
		return newComponentApexValue(typeName, namedArgs), nil
	}
	objectType := typeName
	if record, ok := vm.explicitSchemaRecordType(typeName); ok {
		objectType = record
	}
	var definition storage.ObjectDefinition
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(typeName); ok {
			objectType = canonical
			definition = vm.Org.Objects[canonical].Definition
		}
	}
	object := Object(objectType)
	vm.rememberLocalOnlyObject(object)
	if isExceptionType(objectType) {
		stack := vm.rawStackFrames()
		if vm.currentMethod.Name == "" && len(stack) > 0 {
			stack[len(stack)-1].Symbol = "AnonymousBlock"
			stack[len(stack)-1].Column = 1
		}
		object = annotateConstructedException(object, vm.exceptionFrames(stack))
	}
	if definition.APIName != "" {
		vm.initializeConstructedSObjectSchemaDefaults(&object, objectType)
	}
	for _, field := range sObjectConstructorNamedArgFields(objectType, definition.APIName != "", namedArgs, opts.namedArgOrder) {
		value := namedArgs[field]
		if strings.EqualFold(field, "Id") && definition.KeyPrefix != "" {
			if id, ok := sObjectIDFromValue(value); ok && validateApexIDShape(string(id)) == nil && !strings.HasPrefix(string(id), definition.KeyPrefix) {
				return Null, newExceptionError("TypeException", "Invalid id value for this SObject type: "+value.String())
			}
		}
		explicitField := false
		var fieldDefinition storage.Field
		if definition.APIName != "" {
			if canonical, ok := storage.ResolveFieldName(definition, vm.Org.Namespace, field); ok {
				field = canonical
				fieldDefinition = definition.Fields[field]
				explicitField = true
			}
		} else if vm.Org != nil {
			// Catalog-only standard objects need the same explicit Boolean
			// binding as installed objects, including the dotted null view.
			// Keep defaults and other field kinds on their existing paths.
			if _, known := storage.ResolveKnownStandardObjectName(objectType); known {
				if prepared, _, ok := vm.sObjectFieldDefinition(objectType, field); ok {
					if canonical, candidate, present := storage.ResolveFieldDefinition(prepared, vm.Org.Namespace, field); present && candidate.Type == storage.FieldBoolean {
						field = canonical
						fieldDefinition = candidate
						explicitField = true
					}
				}
			}
		}
		if explicitField {
			if err := sObjectTypedIDAssignmentError(value, fieldDefinition); err != nil {
				return Null, err
			}
			if _, err := vm.numericSlotFieldStore(objectType, field, value); err != nil {
				return Null, err
			}
			value = coerceSObjectFieldRuntimeValue(value, fieldDefinition)
			vm.setExplicitSObjectFieldValue(&object, field, value)
		} else {
			_, relationship := vm.parentRelationshipMetadata(objectType, field)
			// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv WprTV62.insertQueriedParent istest 68.0
			if relationship && value.Kind == ValueList {
				row, err := vm.onlyQueriedRow(value)
				if err != nil {
					return Null, err
				}
				value = row
			}
			object.Fields[field] = value
			if definition.APIName != "" {
				if relationship {
					// A named parent relationship keeps its constructor position
					// alongside scalar fields (sobject_json/org.tsv:20,300).
					markExplicitSObjectField(&object, field)
				}
			}
		}
	}
	vm.registerSObjectAliasRecord(object)
	if !vm.isSObjectLikeType(objectType) {
		vm.initializeFields(&object, objectType)
	}
	initializeGeneratedPlatformValue(&object)
	if looksManagedQualifiedType(objectType) {
		for i, arg := range args {
			object.Fields[fmt.Sprintf("__arg%d", i)] = arg
		}
		return object, nil
	}
	if len(args) != 0 {
		if isExceptionType(typeName) {
			handled, err := applyExceptionConstructorArgs(&object, args)
			if err != nil {
				return Null, err
			}
			if handled {
				return object, nil
			}
		}
		return Null, fmt.Errorf("%s constructor does not accept arguments", typeName)
	}
	return object, nil
}

// SObject named fields retain source order, including ordinary records (R222/R223).
func sObjectConstructorNamedArgFields(_ string, isSObjectCtor bool, namedArgs map[string]Value, namedArgOrder []string) []string {
	if !isSObjectCtor || len(namedArgOrder) == 0 {
		fields := make([]string, 0, len(namedArgs))
		for field := range namedArgs {
			fields = append(fields, field)
		}
		if isSObjectCtor {
			sort.Strings(fields)
		}
		return fields
	}
	fields := make([]string, 0, len(namedArgs))
	seen := make(map[string]bool, len(namedArgs))
	for _, field := range namedArgOrder {
		if _, ok := namedArgs[field]; !ok || seen[field] {
			continue
		}
		fields = append(fields, field)
		seen[field] = true
	}
	remaining := make([]string, 0, len(namedArgs)-len(fields))
	for field := range namedArgs {
		if !seen[field] {
			remaining = append(remaining, field)
		}
	}
	sort.Strings(remaining)
	return append(fields, remaining...)
}

func scalarConstructorForbidden(typeName string) bool {
	typeName = strings.TrimPrefix(strings.TrimSpace(typeName), "System.")
	switch strings.ToLower(typeName) {
	case "date", "datetime", "decimal", "double":
		return true
	default:
		return false
	}
}

func (vm *VM) classConstructorCanAccept(typeName string, args []Value, namedArgs map[string]Value) bool {
	if len(namedArgs) != 0 {
		return false
	}
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return false
	}
	// A loaded class with no declared constructors has an implicit zero-arg
	// constructor, including when its name shadows a schema record type.
	if len(class.Constructors) == 0 && len(args) == 0 {
		return true
	}
	if len(namedArgs) != 0 {
		_, _, ok, ambiguous := vm.matchConstructorWithNamedArgs(class, args, namedArgs)
		return ok && !ambiguous
	}
	_, ok, ambiguous := vm.matchConstructor(class, args)
	if ok && !ambiguous {
		return true
	}
	return !ambiguous && isExceptionType(class.runtimeName()) && exceptionConstructorArgsCanApply(class.runtimeName(), args)
}

// resolveCurrentNamespaceTopLevelClassName is asked for every "new". Its
// owners include the class in the method's name, so the method's own context
// keeps the answers.
func (vm *VM) resolveCurrentNamespaceTopLevelClassName(typeName string) (string, bool) {
	ctx := vm.typeContextHere()
	if ctx == nil {
		return vm.resolveCurrentNamespaceTopLevelClassNameUncached(typeName)
	}
	held, known := ctx.topLevel[typeName]
	if known && !typeContextVerify {
		return held.text, held.ok
	}
	name, ok := vm.resolveCurrentNamespaceTopLevelClassNameUncached(typeName)
	if known {
		held.checkBytes(typeName, name)
	}
	remember(vm, ctx, &ctx.topLevel, typeName, keptName{text: name, ok: ok})
	return name, ok
}

func (vm *VM) resolveCurrentNamespaceTopLevelClassNameUncached(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.Contains(typeName, ".") {
		return "", false
	}
	var owners [3]string
	ownerCount := vm.fillCurrentTypeResolutionOwners(&owners)
	for _, owner := range owners[:ownerCount] {
		if class, ok := vm.lookupClass(owner); ok {
			namespace := strings.TrimSpace(class.Namespace)
			if namespace != "" {
				if candidate, found := vm.lookupClassInNamespace(namespace, typeName); found && !strings.Contains(candidate.Name, ".") {
					return candidate.runtimeName(), true
				}
				continue
			}
			if candidate, found := vm.lookupClass(typeName); found && strings.TrimSpace(candidate.Namespace) == "" && !strings.Contains(candidate.Name, ".") {
				return candidate.Name, true
			}
		}
	}
	return "", false
}

func (vm *VM) fillCurrentTypeResolutionOwners(owners *[3]string) int {
	count := 0
add:
	for _, candidate := range [...]string{vm.currentClass, vm.currentMethod.ClassName, classNameFromMethod(vm.currentMethod.Name)} {
		owner := strings.TrimSpace(candidate)
		if owner == "" {
			continue
		}
		for _, prior := range owners[:count] {
			if sameLowerTypeOwner(owner, prior) {
				continue add
			}
		}
		owners[count] = owner
		count++
	}
	return count
}

// Class identifiers retain strings.ToLower equality, which differs from
// Unicode simple folding for final sigma, long s and dotted capital I.
func sameLowerTypeOwner(left, right string) bool {
	if left == right {
		return true
	}
	if isASCIIString(left) && isASCIIString(right) {
		return strings.EqualFold(left, right)
	}
	return strings.ToLower(left) == strings.ToLower(right)
}

func constructAuthConfigurationValue(args []Value, namedArgs map[string]Value) (Value, error) {
	if len(args) != 2 || len(namedArgs) != 0 {
		return Null, fmt.Errorf("Auth.AuthConfiguration constructor expects community URL and start URL")
	}
	config := Object("Auth.AuthConfiguration")
	config.Fields["communityUrl"] = args[0]
	config.Fields["startUrl"] = args[1]
	config.Fields["authProviders"] = typedList("List<AuthProvider>")
	authConfig := Object("Auth.AuthConfig")
	authConfig.Fields["Url"] = args[0]
	config.Fields["authConfig"] = authConfig
	return config, nil
}

func newVisualEditorDynamicPickListRows(args []Value, namedArgs map[string]Value) (Value, error) {
	if len(args) > 2 || len(namedArgs) != 0 {
		return Null, fmt.Errorf("VisualEditor.DynamicPickListRows constructor expects rows and optional containsAllRows")
	}
	rows := Object("VisualEditor.DynamicPickListRows")
	list := typedList("List<VisualEditor.DataRow>")
	if len(args) > 0 {
		if args[0].Kind != ValueList {
			return Null, fmt.Errorf("VisualEditor.DynamicPickListRows constructor expects List<VisualEditor.DataRow>")
		}
		list = args[0]
	}
	rows.Fields["rows"] = list
	rows.Fields["containsAllRows"] = Bool(false)
	if len(args) == 2 {
		if args[1].Kind != ValueBool {
			return Null, fmt.Errorf("VisualEditor.DynamicPickListRows constructor expects Boolean containsAllRows")
		}
		rows.Fields["containsAllRows"] = args[1]
	}
	return rows, nil
}

func applyExceptionConstructorArgs(object *Value, args []Value) (bool, error) {
	switch len(args) {
	case 0:
		return true, nil
	case 1:
		// An explicitly typed null Exception selects the
		// cause overload and retains the default message.
		if (args[0].Kind == ValueObject || isEventBusExceptionType(object.Type) && args[0].Kind == ValueNull) && isExceptionType(args[0].Type) {
			object.Fields["__causeInitialized"] = Bool(true)
			object.Fields["__cause"] = args[0]
			return true, nil
		}
		setExceptionMessage(object, args[0])
		if args[0].Kind == ValueString &&
			(args[0].Type == "" || strings.EqualFold(args[0].Type, "String")) &&
			(args[0].Static == "" || strings.EqualFold(args[0].Static, "String")) {
			object.exceptionFlags |= exceptionMessageConstructor
		} else {
			object.exceptionFlags &^= exceptionMessageConstructor
		}
		return true, nil
	case 2:
		if strings.EqualFold(exceptionTypeName(object.Type), "InvalidParameterValueException") &&
			args[0].Kind == ValueString && args[1].Kind == ValueString {
			setExceptionMessage(object, args[0])
			return true, nil
		}
		setExceptionMessage(object, args[0])
		if args[1].Kind != ValueNull && (args[1].Kind != ValueObject || !isExceptionType(args[1].Type)) {
			return false, fmt.Errorf("%s constructor expects Exception cause", object.Type)
		}
		object.Fields["__causeInitialized"] = Bool(true)
		object.Fields["__cause"] = args[1]
		return true, nil
	default:
		return false, nil
	}
}

func exceptionConstructorArgsCanApply(typeName string, args []Value) bool {
	switch len(args) {
	case 0, 1:
		return true
	case 2:
		if strings.EqualFold(exceptionTypeName(typeName), "InvalidParameterValueException") &&
			args[0].Kind == ValueString && args[1].Kind == ValueString {
			return true
		}
		return args[1].Kind == ValueNull || (args[1].Kind == ValueObject && isExceptionType(args[1].Type))
	default:
		return false
	}
}

func isEventBusExceptionType(typeName string) bool {
	return strings.EqualFold(exceptionTypeName(typeName), "eventbus.InvalidReplayIdException") ||
		strings.EqualFold(exceptionTypeName(typeName), "eventbus.RetryableException")
}

func setExceptionMessage(object *Value, value Value) {
	// A typed String null stays raw null.
	if isEventBusExceptionType(object.Type) && value.Kind == ValueNull {
		object.Fields["message"] = Null
		return
	}
	if value.Kind == ValueString {
		if strings.EqualFold(exceptionTypeName(object.Type), "TouchHandledException") {
			object.Fields["message"] = String("Script-thrown exception")
			return
		}
		object.Fields["message"] = value
	} else if value.Kind != ValueNull {
		object.Fields["message"] = String(value.String())
	}
}

func constructAuthUserData(args []Value, namedArgs map[string]Value) (Value, error) {
	fields := []string{"identifier", "firstName", "lastName", "fullName", "email", "link", "username", "locale", "provider", "siteLoginUrl", "attributeMap", "idToken", "userInfoJSONString", "idTokenJSONString"}
	if len(namedArgs) != 0 || (len(args) != 11 && len(args) != 13) {
		return Null, fmt.Errorf("Auth.UserData constructor expects 11 or 13 arguments")
	}
	data := Object("Auth.UserData")
	for _, field := range fields {
		data.Fields[field] = Null
	}
	for index := range args {
		field := fields[index]
		data.Fields[field] = args[index]
	}
	return data, nil
}

func constructAuthVerificationResult(args []Value, namedArgs map[string]Value) (Value, error) {
	if len(namedArgs) != 0 || len(args) != 3 {
		return Null, fmt.Errorf("Auth.VerificationResult constructor expects redirect, success, message")
	}
	return newAuthVerificationResult(args[0], args[1], args[2]), nil
}

func (vm *VM) constructArrayValue(typeName string, size Value) (Value, error) {
	if size.Kind != ValueInt {
		return Null, fmt.Errorf("array size must be Integer")
	}
	count := size.Int
	if count < 0 {
		return Null, fmt.Errorf("array size cannot be negative")
	}
	if count > 1000000 {
		return Null, fmt.Errorf("array size too large")
	}
	values := make([]Value, int(count))
	for i := range values {
		values[i] = Null
	}
	list := List(values...)
	list.Type = typeName
	return vm.coerceAssignable(typeName, list)
}

func allMapEntryValues(values []Value) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		if value.Kind != ValueObject || value.Type != "__mapEntry" {
			return false
		}
	}
	return true
}

func validateURLConstructorValue(raw string) error {
	parsed, err := parseURLValue(raw)
	if err != nil {
		return fmt.Errorf("URL constructor invalid URL: %w", err)
	}
	if parsed.Scheme == "" {
		return newExceptionError("StringException", "no protocol: "+raw)
	}
	if parsed.Host == "" && strings.HasSuffix(raw, "://") {
		return newExceptionError("System.StringException", fmt.Sprintf("Expected authority at index %d: %s", len(raw), raw))
	}
	return nil
}

// URL exposes URI components at the supported API floors. A registry-style
// authority may contain a nonnumeric port: its authority survives, while the
// server host is empty and its port is -1 (D183, C030-C037).
func parseURLValue(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil && strings.Contains(err.Error(), "invalid port") {
		if start := strings.Index(raw, "://"); start >= 0 {
			start += 3
			end := len(raw)
			if offset := strings.IndexAny(raw[start:], "/?#"); offset >= 0 {
				end = start + offset
			}
			authority := raw[start:end]
			if colon := strings.LastIndexByte(authority, ':'); colon > strings.LastIndexByte(authority, ']') && colon > strings.LastIndexByte(authority, '@') {
				parsed, err = url.Parse(raw[:start] + authority[:colon] + raw[end:])
				if err == nil {
					parsed.Host = authority[strings.LastIndexByte(authority, '@')+1:]
				}
			}
		}
	}
	if err != nil {
		return nil, err
	}
	// net/url normalizes the scheme; Apex preserves its source spelling (D064).
	if parsed.Scheme != "" {
		parsed.Scheme = raw[:strings.IndexByte(raw, ':')]
	}
	return parsed, nil
}

func urlHostValue(parsed *url.URL) string {
	host := parsed.Host
	if colon := strings.LastIndexByte(host, ':'); colon > strings.LastIndexByte(host, ']') {
		if port := host[colon+1:]; port != "" {
			if _, err := strconv.ParseInt(port, 10, 64); err != nil {
				return ""
			}
		}
		return host[:colon]
	}
	return host
}

func (class Class) usesLegacyHierarchyOrgDefaults() bool {
	return apexversion.Before(savedSourceAPIVersion(class.SavedAPIVersion, class.APIVersion), 22)
}

// laterInitializers names the constructor call of ctor, this or super.
// Salesforce evaluates its arguments first and initializes the fields of the
// class that the call reaches afterwards. Only the call knows the constructor
// it reaches, so it runs these initializers for every argument. Those of an
// exception run at once.
// NATIVE apextest/testdata/conformance/static-superclass-order/org.tsv StoFormsTest.makeText makeThis isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) laterInitializers(class Class, ctor Method) string {
	callee := explicitConstructorChain(ctor)
	if callee == "" ||
		mixedSourceCopies(class.Constructors) || isExceptionType(runtimeClassName(class)) {
		return ""
	}
	return callee
}

// implicitSuperConstructor returns the constructor that a superclass runs when
// the subclass passes no arguments.
func implicitSuperConstructor(class Class) Method {
	for _, ctor := range class.Constructors {
		if len(ctor.Params) == 0 {
			return ctor
		}
	}
	return Method{}
}

// Without a written constructor the base constructor finishes before the
// fields of this class run. A written constructor starts with its own fields.
// NATIVE internal/apextest/testdata/conformance/inherited_receiver_initialization/org.tsv:2-5
func implicitInitializerOrder(class Class) bool {
	return len(class.Constructors) == 0 && class.SuperClass != "" && !class.PlatformType && !class.Dependency && !isExceptionType(class.runtimeName())
}

func (vm *VM) runInstanceInitializers(class Class, ctor Method, object Value, result *Result, legacyCaller bool) error {
	if vm.coverage != nil {
		vm.coverage.CoverClassInit(class.runtimeName(), false)
	}
	implicit := implicitInitializerOrder(class)
	if implicit {
		if err := vm.runSuperInitializers(class, Method{}, object, result); err != nil {
			return err
		}
		if err := vm.callDefaultParentConstructor(class, object, result); err != nil {
			return err
		}
	}
	// As with method selection, prefer the caller's source unit among
	// same-origin definitions. Dependency/project overlay order is retained.
	unit := ""
	if vm.currentMethod.SourceUnit != "" {
		for _, initializer := range class.InstanceInitializers {
			if initializer.Dependency == vm.currentMethod.Dependency && initializer.SourceUnit == vm.currentMethod.SourceUnit {
				unit = vm.currentMethod.SourceUnit
				break
			}
		}
	}
	type literalInitializer struct {
		name  string
		field Field
	}
	var literals map[int][]literalInitializer
	for _, name := range orderedFieldNames(class.Fields, class.FieldOrder) {
		field := class.Fields[name]
		if field.InitializerLine == 0 {
			continue
		}
		if literals == nil {
			literals = make(map[int][]literalInitializer)
		}
		index := literalInitializerIndex(class.InstanceInitializers, field)
		literals[index] = append(literals[index], literalInitializer{name: name, field: field})
	}
	for i := 0; i <= len(class.InstanceInitializers); i++ {
		for _, literal := range literals[i] {
			field := literal.field
			field.StorageName = literal.name
			storageName := vm.objectFieldSlot(object, class.runtimeName(), field)
			if storageName == literal.name && vm.preserveSOQLBindShadowLiteral(class, object, literal.name, field) {
				continue
			}
			value := defaultValue(field.Type, field.InitialValue)
			if methodHasModifier(field.Modifiers, "final") {
				if err := vm.finalFieldWrite(field, class.runtimeName(), object, object.Fields[storageName], value, true); err != nil {
					return err
				}
			}
			// An initializer body before this one can have shown the object to
			// a statement check.
			vm.heapBoundField(object, storageName, value)
			object.Fields[storageName] = value
		}
		if i == len(class.InstanceInitializers) {
			break
		}
		initializer := class.InstanceInitializers[i]
		if unit != "" && initializer.Dependency == vm.currentMethod.Dependency && initializer.SourceUnit != "" && initializer.SourceUnit != unit {
			continue
		}
		if initializer.Name == "" {
			initializer.Name = class.Name + ".<init_block>"
		}
		if owner := class.runtimeName(); owner != "" {
			initializer.ClassName = owner
		}
		// Through API 24 an initializer resolves the missing-row lookup in
		// its constructing frame. From API 25 it always gets a placeholder.
		initializer.isInstanceInitializer = true
		initializer.instanceInitializerLegacyOrgDefaults = legacyCaller &&
			apexversion.Before(savedSourceAPIVersion(initializer.SavedAPIVersion, initializer.APIVersion), 25)
		if _, err := vm.callMethodWithReceiver(initializer, object, nil, result); err != nil {
			return err
		}
	}
	if implicit || vm.laterInitializers(class, ctor) == "super" {
		return nil
	}
	return vm.runSuperInitializers(class, Method{}, object, result)
}

// runSuperInitializers goes on with the superclass of class. A Method without a
// name stands for its constructor without arguments.
func (vm *VM) runSuperInitializers(class Class, superCtor Method, object Value, result *Result) error {
	superName := vm.resolvedSuperClassName(class)
	if superName == "" {
		return nil
	}
	superClass, ok := vm.lookupClass(superName)
	if !ok {
		return nil
	}
	if err := vm.ensureClassInitialized(superName); err != nil {
		return err
	}
	if superCtor.Name == "" {
		superCtor = implicitSuperConstructor(superClass)
	}
	if vm.laterInitializers(superClass, superCtor) == "this" {
		return nil
	}
	// The derived class is the constructing frame for its base class.
	return vm.runInstanceInitializers(superClass, superCtor, object, result, class.usesLegacyHierarchyOrgDefaults())
}

// Folded literals do not add executable bodies. Match their source provenance
// and position against the existing bodies, whose order and API stamps stay
// unchanged. This also preserves dependency-before-project ordering on merges.
func literalInitializerIndex(initializers []Method, field Field) int {
	index := len(initializers)
	sameSource := false
	for i, initializer := range initializers {
		if initializer.Dependency != field.Dependency || !sameMethodFile(initializer.File, field.File) {
			continue
		}
		sameSource = true
		if field.InitializerLine < initializer.Line ||
			(field.InitializerLine == initializer.Line && field.InitializerColumn <= initializer.Column) {
			return i
		}
		index = i + 1
	}
	if !sameSource && field.Dependency {
		for i, initializer := range initializers {
			if !initializer.Dependency {
				return i
			}
		}
	}
	return index
}

func isExceptionType(typeName string) bool {
	typeName = exceptionTypeName(typeName)
	return isBuiltinExceptionType(typeName) || hasSuffixFold(typeName, "Exception")
}

// Aura constructor text is the Lightning error payload. Apex sees the default
// exception message until setMessage supplies an explicit message.
func auraHandledExceptionUsesDefaultMessage(value Value) bool {
	if value.Kind != ValueObject || (value.classInstance && value.exceptionFlags&exceptionPlatformClass == 0) {
		return false
	}
	if !strings.EqualFold(value.Type, "AuraHandledException") && !strings.EqualFold(value.Type, "System.AuraHandledException") {
		return false
	}
	explicit, ok := value.Fields["__messageSet"]
	return !ok || explicit.Kind != ValueBool || !explicit.Bool
}

func isCustomExceptionWithoutExplicitMessage(value Value) bool {
	if value.Kind != ValueObject || !isExceptionType(value.Type) || isBuiltinExceptionType(value.Type) {
		return false
	}
	explicit, ok := value.Fields["__messageSet"]
	return !ok || explicit.Kind != ValueBool || !explicit.Bool
}

func (vm *VM) typeNewInstanceAllowsDottedBuiltin(typeName string) bool {
	return isExceptionType(typeName) ||
		connectAPIObjectType(typeName) ||
		strings.HasPrefix(typeName, "Schema.") ||
		typeName == "ApexPages.Message" ||
		(strings.EqualFold(typeName, "commercepayments.SaleResponse") && vm.paymentFlowCapturedInterface(typeName) != "") ||
		typeNewInstanceAllowsDottedCollection(typeName)
}

func typeNewInstanceAllowsDottedCollection(typeName string) bool {
	base := collectionBase(typeName)
	return base == "List" || base == "Set" || isMapType(typeName)
}

func typeNewInstanceUnsupportedBuiltin(typeName string) (string, bool) {
	canonical := strings.TrimPrefix(typeName, "System.")
	switch canonical {
	case "Object", "String", "Boolean", "Integer", "Long", "Decimal", "Double",
		"Date", "Datetime", "Time", "TimeZone", "Blob", "Id", "Type", "URL",
		"LoggingLevel", "RestContext":
		return canonical, true
	default:
		return "", false
	}
}

func (vm *VM) initializeFields(object *Value, typeName string) {
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return
	}
	object.classInstance = true
	if !class.Dependency {
		object.projectClass = true // Resolved source ownership, not a type-name or field-shape guess.
	}
	if superName := vm.resolvedSuperClassName(class); superName != "" {
		vm.initializeFields(object, superName)
	}
	for _, name := range orderedFieldNames(class.Fields, class.FieldOrder) {
		field := class.Fields[name]
		initialValue := field.InitialValue
		if field.InitializerLine != 0 {
			initialValue = Value{}
		}
		value := defaultValue(field.Type, initialValue)
		if value.Kind == ValueObject && !strings.EqualFold(value.Type, field.Type) &&
			(vm.typeAssignableTo(value.Type, field.Type) || vm.typeMatches(value.Type, field.Type, nil)) {
			if value.Runtime == "" {
				value.Runtime = value.Type
			}
			value.Static = field.Type
		}
		field.StorageName = name
		storageName := vm.objectFieldSlot(*object, class.runtimeName(), field)
		object.Fields[storageName] = value
	}
}

func (vm *VM) initializeSObjectSchemaDefaults(object *Value, typeName string) {
	vm.initializeSObjectSchemaDefaultsFor(object, typeName, false)
}

// initializeConstructedSObjectSchemaDefaults seeds a record built by an Apex
// constructor. A true standard checkbox default belongs to persistence there:
// new User() reads IsActive false dotted and null dynamically (
// standard_checkbox_new_sobject_get).
func (vm *VM) initializeConstructedSObjectSchemaDefaults(object *Value, typeName string) {
	vm.initializeSObjectSchemaDefaultsFor(object, typeName, true)
}

func (vm *VM) initializeSObjectSchemaDefaultsFor(object *Value, typeName string, constructed bool) {
	if vm.Org == nil || object == nil {
		return
	}
	_, definition, ok := vm.sObjectDefinitionForRead(typeName)
	if !ok {
		return
	}
	// Fresh metadata records retain unset fields until persistence.
	if storage.IsCustomMetadataDefinition(definition) {
		return
	}
	for name, field := range definition.Fields {
		// IsDeleted defaults on persisted records, not on a fresh Apex receiver.
		if field.Type != storage.FieldBoolean || strings.EqualFold(name, "IsDeleted") {
			continue
		}
		defaultValue, ok := storage.DefaultValueForField(field)
		if !ok {
			continue
		}
		// Ordinary custom objects retain false-default provenance for security
		// stripping. A true schema default still belongs to persistence, as the
		// constructed-object native rows show (dot=false, get=null). Custom
		// settings behave the same way (C11 capture, APIs 62 and 67).
		if hasSuffixFold(definition.APIName, "__c") && defaultValue.Boolean {
			continue
		}
		if constructed && defaultValue.Boolean && !hasSuffixFold(definition.APIName, "__c") && !storage.IsCustomSettingDefinition(definition) {
			continue
		}
		if current, exists := object.Fields[name]; exists && current.Kind != ValueNull {
			continue
		}
		object.Fields[name] = vmValueFromStorage(defaultValue)
		markDefaultedSObjectField(object, name)
	}
}

func (vm *VM) initializePassiveCollectionFields(object *Value, typeName string) {
	// Reports collection getters synthesize empties over nullable DTO fields.
	// R153-R182 and K007/K011-K014 preserve the raw JSON field values.
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return
	}
	if reportsPassiveRuntimeClass(class) {
		return
	}
	if superName := vm.resolvedSuperClassName(class); superName != "" {
		vm.initializePassiveCollectionFields(object, superName)
	}
	for _, name := range orderedFieldNames(class.Fields, class.FieldOrder) {
		field := class.Fields[name]
		value := object.Fields[name]
		if value.Kind != ValueNull {
			continue
		}
		// Approval R002/R023: fresh requests retain a null approver list;
		// explicit lists supplied by setters are preserved (R017/R036).
		if strings.EqualFold(name, "nextApproverIds") &&
			(strings.EqualFold(object.Type, "Approval.ProcessSubmitRequest") || strings.EqualFold(object.Type, "Approval.ProcessWorkitemRequest")) {
			continue
		}
		switch {
		case collectionBase(field.Type) == "List":
			list := List()
			list.Type = field.Type
			object.Fields[name] = list
		case collectionBase(field.Type) == "Set":
			set := Set()
			set.Type = field.Type
			object.Fields[name] = set
		case isMapType(field.Type):
			m := Map()
			m.Type = field.Type
			object.Fields[name] = m
		}
	}
}

func (vm *VM) matchConstructor(class Class, args []Value) (Method, bool, bool) {
	if target, ok := vm.declaredConstructor(class, args); ok {
		return target, true, false
	}
	return vm.matchMethodByArgs(class.Constructors, args)
}

func (vm *VM) declaredConstructor(class Class, args []Value) (Method, bool) {
	if len(class.Constructors) < 2 || len(args) == 0 {
		return Method{}, false
	}
	name := runtimeClassName(class)
	// A package class of the same name has constructors of its own.
	if found, ok := vm.lookupClass(name); !ok || found.Dependency != class.Dependency || found.SourceUnit != class.SourceUnit {
		return Method{}, false
	}
	choice := vm.declaredChoice(overloadCall{Kind: overload.Constructor, Type: name}, args)
	if choice == nil {
		return Method{}, false
	}
	return *choice.Method, true
}

func (vm *VM) matchConstructorWithNamedArgs(class Class, args []Value, namedArgs map[string]Value) (Method, []Value, bool, bool) {
	type candidateMatch struct {
		method Method
		args   []Value
		score  int
	}
	matches := make([]candidateMatch, 0, len(class.Constructors))
	seen := make(map[string]int, len(class.Constructors))
	for _, candidate := range class.Constructors {
		orderedArgs, ok := vm.constructorArgsWithNamed(candidate, args, namedArgs)
		if !ok {
			orderedArgs, ok = vm.passiveConstructorArgsWithNamedFields(class, candidate, args, namedArgs)
		}
		if !ok {
			continue
		}
		score := 0
		applicable := true
		for i, param := range candidate.Params {
			paramType := vm.resolveTypeNameInClass(candidate.ClassName, param.Type)
			paramScore := vm.conversionScore(paramType, orderedArgs[i])
			if paramScore < 0 {
				applicable = false
				break
			}
			score += paramScore
		}
		if !applicable {
			continue
		}
		signature := methodSignature(candidate)
		if index, exists := seen[signature]; exists {
			if matches[index].method.Dependency && !candidate.Dependency {
				matches[index] = candidateMatch{method: candidate, args: orderedArgs, score: score}
			}
			continue
		}
		seen[signature] = len(matches)
		matches = append(matches, candidateMatch{method: candidate, args: orderedArgs, score: score})
	}
	if len(matches) == 0 {
		return Method{}, nil, false, false
	}
	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].score > matches[j].score
	})
	if len(matches) > 1 && matches[0].score == matches[1].score {
		return Method{}, nil, false, true
	}
	return matches[0].method, matches[0].args, true, false
}

func (vm *VM) passiveConstructorArgsWithNamedFields(class Class, ctor Method, args []Value, namedArgs map[string]Value) ([]Value, bool) {
	if len(ctor.Params) != len(args)+len(namedArgs) {
		return nil, false
	}
	orderedArgs := make([]Value, len(ctor.Params))
	copy(orderedArgs, args)
	openParams := make([]int, 0, len(ctor.Params)-len(args))
	for i := len(args); i < len(ctor.Params); i++ {
		if !passiveGeneratedPlaceholderParam(ctor.Params[i].Name) {
			return nil, false
		}
		openParams = append(openParams, i)
	}
	usedParams := make(map[int]bool, len(openParams))
	for name, value := range namedArgs {
		if strings.TrimSpace(name) == "" {
			return nil, false
		}
		field, _, ok := vm.lookupField(class.Name, name)
		if !ok {
			return nil, false
		}
		fieldType := vm.resolveTypeNameInClass(class.Name, field.Type)
		if vm.conversionScore(fieldType, value) < 0 {
			return nil, false
		}
		matchedParam := -1
		matchedScore := -1
		for _, paramIndex := range openParams {
			if usedParams[paramIndex] {
				continue
			}
			paramType := vm.resolveTypeNameInClass(class.Name, ctor.Params[paramIndex].Type)
			score := vm.conversionScore(paramType, value)
			if score < 0 {
				continue
			}
			if score > matchedScore {
				matchedParam = paramIndex
				matchedScore = score
			}
		}
		if matchedParam < 0 {
			return nil, false
		}
		orderedArgs[matchedParam] = value
		usedParams[matchedParam] = true
	}
	return orderedArgs, len(usedParams) == len(namedArgs) && len(usedParams) == len(openParams)
}

func (vm *VM) constructorArgsWithNamed(ctor Method, args []Value, namedArgs map[string]Value) ([]Value, bool) {
	if len(ctor.Params) != len(args)+len(namedArgs) {
		return nil, false
	}
	orderedArgs := make([]Value, len(ctor.Params))
	copy(orderedArgs, args)
	valuesByName := make(map[string]Value, len(namedArgs))
	for name, value := range namedArgs {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" {
			return nil, false
		}
		if _, exists := valuesByName[key]; exists {
			return nil, false
		}
		valuesByName[key] = value
	}
	for i := len(args); i < len(ctor.Params); i++ {
		key := strings.ToLower(strings.TrimSpace(ctor.Params[i].Name))
		value, ok := valuesByName[key]
		if !ok {
			return nil, false
		}
		orderedArgs[i] = value
		delete(valuesByName, key)
	}
	return orderedArgs, len(valuesByName) == 0
}

func (vm *VM) bindPassiveNamedConstructorFields(object *Value, namedArgs map[string]Value) {
	if object == nil || object.Kind != ValueObject {
		return
	}
	for field, value := range namedArgs {
		object.Fields[vm.passiveConstructorFieldName(object.Type, *object, field)] = value
	}
}

func (vm *VM) passiveConstructorFieldName(typeName string, object Value, field string) string {
	if def, _, ok := vm.lookupField(typeName, field); ok && def.Name != "" {
		return def.Name
	}
	return passiveAccessorFieldName(object, field)
}

func passiveGeneratedPlaceholderParam(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if strings.HasPrefix(name, "arg") {
		return passiveGeneratedPlaceholderSuffix(name[len("arg"):])
	}
	if strings.HasPrefix(name, "param") {
		return passiveGeneratedPlaceholderSuffix(name[len("param"):])
	}
	return false
}

func passiveGeneratedPlaceholderSuffix(suffix string) bool {
	if suffix == "" {
		return false
	}
	for _, r := range suffix {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func constructProcessPluginDescribeResultParameter(typeName string, args []Value, namedArgs map[string]Value) (Value, bool, error) {
	input := strings.EqualFold(typeName, "Process.PluginDescribeResult.InputParameter")
	output := strings.EqualFold(typeName, "Process.PluginDescribeResult.OutputParameter")
	if !input && !output {
		return Null, false, nil
	}
	if len(namedArgs) != 0 {
		return Null, true, fmt.Errorf("%s constructor does not accept named arguments", typeName)
	}
	object := Object(typeName)
	if input {
		switch len(args) {
		case 3:
			object.Fields["name"] = args[0]
			object.Fields["parameterType"] = args[1]
			object.Fields["required"] = args[2]
			return object, true, nil
		case 4:
			object.Fields["name"] = args[0]
			object.Fields["description"] = args[1]
			object.Fields["parameterType"] = args[2]
			object.Fields["required"] = args[3]
			return object, true, nil
		}
		return Null, true, fmt.Errorf("%s constructor expects 3 or 4 arguments", typeName)
	}
	if output {
		switch len(args) {
		case 2:
			object.Fields["name"] = args[0]
			object.Fields["parameterType"] = args[1]
			return object, true, nil
		case 3:
			object.Fields["name"] = args[0]
			object.Fields["description"] = args[1]
			object.Fields["parameterType"] = args[2]
			return object, true, nil
		}
		return Null, true, fmt.Errorf("%s constructor expects 2 or 3 arguments", typeName)
	}
	return Null, false, nil
}

func (vm *VM) callImplicitSuperConstructor(class Class, ctor Method, object Value, result *Result) error {
	if implicitInitializerOrder(class) || explicitConstructorChain(ctor) != "" {
		return nil
	}
	return vm.callDefaultParentConstructor(class, object, result)
}

func (vm *VM) callDefaultParentConstructor(class Class, object Value, result *Result) error {
	superName := vm.resolvedSuperClassName(class)
	if superName == "" {
		return nil
	}
	superClass, ok := vm.lookupClass(superName)
	if !ok {
		return nil
	}
	superCtor, found, ambiguous := vm.matchConstructor(superClass, nil)
	if ambiguous {
		return fmt.Errorf("ambiguous %s constructor with 0 argument(s)", superClass.Name)
	}
	if !found {
		return vm.callImplicitSuperConstructor(superClass, Method{}, object, result)
	}
	if vm.heapMaySample && len(class.Constructors) == 0 && !superClass.PlatformType && !superClass.Dependency {
		if size := vm.implicitSuperFrame(&class); size != 0 {
			vm.heapSampleFrames += size
			defer func() { vm.heapSampleFrames -= size }()
		}
	}
	if err := vm.callImplicitSuperConstructor(superClass, superCtor, object, result); err != nil {
		return err
	}
	_, err := vm.callMethodWithReceiver(superCtor, object, nil, result)
	return err
}

// An explicit constructor invocation is the first statement of the constructor.
func explicitConstructorChain(ctor Method) string {
	if len(ctor.Program.Instructions) == 0 {
		return ""
	}
	first := ctor.Program.Instructions[0]
	if first.Op == ir.OpExpr && first.Expr.Kind == ir.ExprCall {
		switch first.Expr.Callee {
		case "this", "super":
			return first.Expr.Callee
		}
	}
	return ""
}

func (vm *VM) callChainedConstructor(callee string, args []Value, result *Result) (Value, error) {
	receiver, ok := vm.Globals["this"]
	if !ok || receiver.Kind != ValueObject {
		return Null, fmt.Errorf("%s constructor call requires instance receiver", callee)
	}
	className := vm.currentMethod.ClassName
	if className == "" {
		className = receiver.Type
	}
	class, ok := vm.lookupClass(className)
	if !ok {
		return Null, fmt.Errorf("%s constructor call requires registered class %q", callee, className)
	}
	targetClass := class
	if callee == "super" {
		superName := vm.resolvedSuperClassName(class)
		if superName == "" {
			if len(args) == 0 {
				return Null, nil
			}
			return Null, fmt.Errorf("%s has no superclass constructor", receiver.Type)
		}
		var found bool
		targetClass, found = vm.lookupClass(superName)
		if !found {
			if looksManagedQualifiedType(superName) {
				return Null, nil
			}
			return Null, fmt.Errorf("unknown superclass %q", superName)
		}
		if err := pluginBatchableSuperConstructorError(superName, args); err != nil {
			return Null, err
		}
	}
	matchArgs := preferStaticArgumentTypes(args)
	target, found := vm.declaredConstructor(targetClass, args)
	ambiguous := false
	if !found {
		target, found, ambiguous = vm.matchConstructor(targetClass, matchArgs)
	}
	if ambiguous {
		return Null, fmt.Errorf("ambiguous %s constructor with %d argument(s)", targetClass.Name, len(args))
	}
	if !found {
		if len(args) == 0 {
			if callee == "super" {
				if vm.laterInitializers(class, vm.currentMethod) == callee {
					if err := vm.runSuperInitializers(class, Method{}, receiver, result); err != nil {
						return Null, err
					}
				}
				if err := vm.callImplicitSuperConstructor(targetClass, Method{}, receiver, result); err != nil {
					return Null, err
				}
			}
			return Null, nil
		}
		if isExceptionType(targetClass.Name) {
			handled, err := applyExceptionConstructorArgs(&receiver, args)
			if err != nil {
				return Null, err
			}
			if handled {
				vm.Globals["this"] = receiver
				return Null, nil
			}
		}
		return Null, fmt.Errorf("%s constructor expects 0 arguments", targetClass.Name)
	}
	if callee == "this" && sameConstructorSignature(vm.currentMethod, target) {
		return Null, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001"}
	}
	if vm.activeConstructors[constructorCallKey(target, receiver)] > 0 {
		return Null, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001"}
	}
	if vm.laterInitializers(class, vm.currentMethod) == callee {
		if callee == "super" {
			if err := vm.runSuperInitializers(class, target, receiver, result); err != nil {
				return Null, err
			}
		} else if vm.laterInitializers(class, target) != "this" {
			if err := vm.runInstanceInitializers(class, target, receiver, result, vm.currentMethod.usesLegacyHierarchyOrgDefaults()); err != nil {
				return Null, err
			}
		}
	}
	if err := vm.callImplicitSuperConstructor(targetClass, target, receiver, result); err != nil {
		return Null, err
	}
	_, err := vm.callConstructorWithReceiver(targetClass, target, receiver, args, result)
	if err == nil && callee == "super" && targetClass.PlatformType && cartExtensionMockBackedRuntimeType(targetClass.Name) {
		// A project subclass hands its mock executor or service to the platform
		// base class, which is what later delegation reads.
		bindPassiveConstructorArgs(&receiver, target, args)
	}
	return Null, err
}

func preferStaticArgumentTypes(args []Value) []Value {
	out := make([]Value, len(args))
	copy(out, args)
	for i := range out {
		if out[i].Static == "" {
			continue
		}
		if strings.EqualFold(out[i].Static, "Object") && (collectionBase(out[i].Type) != "" || isMapType(out[i].Type)) {
			continue
		}
		out[i].Type = out[i].Static
		out[i].Runtime = ""
	}
	return out
}

func (vm *VM) callConstructorWithReceiver(class Class, target Method, receiver Value, args []Value, result *Result) (Value, error) {
	constructors := vm.sameSignatureConstructors(class, target, args)
	if len(constructors) == 0 {
		constructors = []Method{target}
	}
	current := receiver
	for _, ctor := range constructors {
		if owner := class.runtimeName(); owner != "" {
			ctor.ClassName = owner
		}
		constructed, err := vm.callMethodWithReceiver(ctor, current, args, result)
		if err != nil {
			return Null, err
		}
		if constructed.Kind == ValueObject {
			current = constructed
		}
	}
	return current, nil
}

func (vm *VM) sameSignatureConstructors(class Class, target Method, args []Value) []Method {
	out := make([]Method, 0, len(class.Constructors))
	projectAdded := false
	for _, candidate := range class.Constructors {
		if !sameConstructorSignature(candidate, target) || !vm.methodApplicable(&candidate, args) {
			continue
		}
		if !candidate.Dependency {
			// Multiple source copies still describe one project constructor.
			// Keep dependency overlay bodies, but invoke the selected project
			// body only once rather than repeating its side effects.
			if projectAdded {
				continue
			}
			projectAdded = true
			if !target.Dependency {
				candidate = target
			}
		}
		out = append(out, candidate)
	}
	return out
}

func constructorCallKey(method Method, receiver Value) string {
	parts := make([]string, 0, len(method.Params)+3)
	parts = append(parts, method.ClassName, method.Name)
	for _, param := range method.Params {
		parts = append(parts, param.Type)
	}
	// Chaining cycles belong to one object. A constructor can legitimately
	// create a fresh object that delegates through the same signature.
	if receiver.Ref != 0 {
		parts = append(parts, "ref:"+strconv.FormatUint(receiver.Ref, 10))
	}
	return strings.Join(parts, "\x00")
}

func sameConstructorSignature(left, right Method) bool {
	if !strings.EqualFold(left.Name, right.Name) || len(left.Params) != len(right.Params) {
		return false
	}
	for i := range left.Params {
		if !strings.EqualFold(left.Params[i].Type, right.Params[i].Type) {
			return false
		}
	}
	return true
}

func (vm *VM) resolveInstanceMethod(typeName, method string) (Method, bool) {
	return vm.resolveInstanceMethodSeen(typeName, method, make(map[string]bool))
}

func (vm *VM) resolveInstanceMethodSeen(typeName, method string, seen map[string]bool) (Method, bool) {
	var interfaces []string
	for typeName != "" {
		if seen[typeName] {
			return Method{}, false
		}
		seen[typeName] = true
		if target, ok := vm.registeredMethod(typeName + "." + method); ok {
			return target, true
		}
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		interfaces = append(interfaces, vm.resolvedInterfaceNames(class)...)
		typeName = vm.resolvedSuperClassName(class)
	}
	for _, iface := range interfaces {
		if target, ok := vm.resolveInterfaceMethodSeen(iface, method, seen); ok {
			return target, true
		}
	}
	return Method{}, false
}

func (vm *VM) resolveInstanceMethodForArgs(typeName, method string, args []Value) (Method, bool, bool) {
	if choice := vm.declaredChoice(overloadCall{Kind: overload.Instance, Type: typeName, Name: method}, args); choice != nil {
		return *choice.Method, true, false
	}
	typeName = vm.resolveRuntimeTypeName(typeName)
	var keyStorage [128]byte
	cacheKey := vm.appendMethodResolveCacheKey(keyStorage[:0], 'i', []string{typeName}, method, args)
	if cached, ok := vm.methodResolveCache[string(cacheKey)]; ok {
		return cached.Method, cached.OK, false
	}
	if class, ok := vm.lookupClass(typeName); ok && class.IsInterface {
		// overload_dispatch R005-R007: inherited interface declarations
		// participate, while the receiver's parent view stays restricted.
		candidates := vm.interfaceMethodCandidates(typeName, method, make(map[string]bool))
		target, ok, ambiguous := vm.matchMethodByArgs(candidates, args)
		if !ambiguous {
			if vm.methodResolveCache == nil {
				vm.methodResolveCache = make(map[string]methodResolution)
			}
			vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: ok}
		}
		return target, ok, ambiguous
	}
	// A project caller invoking an unqualified instance method on a local class
	// resolves against the local (non-dependency) class chain first, so a managed
	// dependency class of the same bare name cannot shadow a locally redefined
	// class. This mirrors shouldReplaceShortClassAlias at the method level.
	// It falls back to the full walk (including dependency candidates) when the
	// local chain has no match, so dependency-only methods still resolve.
	// Dependency callers keep binding their own package's classes via the
	// existing preferMethodCandidate ranking.
	if !vm.currentMethod.Dependency && vm.typeNameIsLocalClass(typeName) {
		if target, ok, ambiguous := vm.resolveLocalInstanceMethodForArgs(typeName, method, args); ok || ambiguous {
			if !ambiguous {
				if vm.methodResolveCache == nil {
					vm.methodResolveCache = make(map[string]methodResolution)
				}
				vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: ok}
			}
			return target, ok, ambiguous
		}
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgsSeen(typeName, method, args, make(map[string]bool))
	if !ambiguous {
		if vm.methodResolveCache == nil {
			vm.methodResolveCache = make(map[string]methodResolution)
		}
		vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: ok}
	}
	return target, ok, ambiguous
}

// resolveLocalInstanceMethodForArgs walks only the local (non-dependency) class
// chain rooted at typeName, considering only local method candidates. It lets a
// project caller bind a locally redefined class's method (its own or one
// inherited from a local superclass) instead of a managed-dependency class
// registered under the same bare name. It returns not-found when the local chain
// provides no match, so the caller falls back to the full resolution that may
// reach dependency-only methods.
func (vm *VM) resolveLocalInstanceMethodForArgs(typeName, method string, args []Value) (Method, bool, bool) {
	seen := make(map[string]bool)
	for typeName != "" {
		if seen[typeName] {
			break
		}
		seen[typeName] = true
		class, ok := vm.lookupClass(typeName)
		if !ok || class.Dependency {
			break
		}
		if target, found, ambiguous := vm.matchLocalInstanceMethodAtType(typeName, method, args); found || ambiguous {
			return target, found, ambiguous
		}
		typeName = vm.resolvedSuperClassName(class)
	}
	return Method{}, false, false
}

// matchLocalInstanceMethodAtType matches typeName.method against only the local
// (non-dependency, non-static) registered candidates at this single level.
func (vm *VM) matchLocalInstanceMethodAtType(typeName, method string, args []Value) (Method, bool, bool) {
	candidates := vm.registeredMethodCandidates(typeName + "." + method)
	if len(candidates) == 0 {
		return Method{}, false, false
	}
	local := make([]Method, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Dependency || candidate.IsStatic {
			continue
		}
		local = append(local, candidate)
	}
	if len(local) == 0 {
		return Method{}, false, false
	}
	// Linking a project shadow can retain generated Builder methods
	// with the same dependency flag. The project's bodies must win; a builder
	// with only generated methods keeps the existing platform fallback.
	if len(local) > 1 && strings.EqualFold(typeName, "QueueableDuplicateSignature.Builder") {
		sourceMethods := make([]Method, 0, len(local))
		for _, candidate := range local {
			if !passiveGeneratedMethod(candidate) {
				sourceMethods = append(sourceMethods, candidate)
			}
		}
		if len(sourceMethods) > 0 {
			local = sourceMethods
		}
	}
	return vm.matchMethodByArgs(local, args)
}

func (vm *VM) resolveInstanceMethodByArity(typeName, method string, arity int) (Method, bool, bool) {
	typeName = vm.resolveRuntimeTypeName(typeName)
	return vm.resolveInstanceMethodByAritySeen(typeName, method, arity, make(map[string]bool))
}

func (vm *VM) resolveInstanceMethodByAritySeen(typeName, method string, arity int, seen map[string]bool) (Method, bool, bool) {
	var interfaces []string
	for typeName != "" {
		if seen[typeName] {
			return Method{}, false, false
		}
		seen[typeName] = true
		if target, ok, ambiguous := vm.matchRegisteredInstanceMethodByArity(typeName+"."+method, arity); ok || ambiguous {
			return target, ok, ambiguous
		}
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		interfaces = append(interfaces, vm.resolvedInterfaceNames(class)...)
		typeName = vm.resolvedSuperClassName(class)
	}
	for _, iface := range interfaces {
		if target, ok, ambiguous := vm.resolveInstanceMethodByAritySeen(iface, method, arity, seen); ok || ambiguous {
			return target, ok, ambiguous
		}
	}
	return Method{}, false, false
}

func (vm *VM) matchRegisteredMethodByArity(name string, arity int) (Method, bool, bool) {
	candidates := vm.registeredMethodCandidates(name)
	if len(candidates) == 0 {
		if method, ok := vm.registeredMethod(name); ok && len(method.Params) == arity {
			return method, true, false
		}
		return Method{}, false, false
	}
	var found Method
	count := 0
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		if len(candidate.Params) != arity {
			continue
		}
		signature := methodSignature(candidate)
		if seen[signature] {
			continue
		}
		seen[signature] = true
		if count == 0 {
			found = candidate
		}
		count++
	}
	switch count {
	case 0:
		return Method{}, false, false
	case 1:
		return found, true, false
	default:
		return found, false, true
	}
}

func (vm *VM) matchRegisteredInstanceMethodByArity(name string, arity int) (Method, bool, bool) {
	candidates := vm.registeredMethodCandidates(name)
	if len(candidates) == 0 {
		if method, ok := vm.registeredMethod(name); ok && !method.IsStatic && len(method.Params) == arity {
			return method, true, false
		}
		return Method{}, false, false
	}
	var found Method
	count := 0
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		if candidate.IsStatic || len(candidate.Params) != arity {
			continue
		}
		signature := methodSignature(candidate)
		if seen[signature] {
			continue
		}
		seen[signature] = true
		if count == 0 {
			found = candidate
		}
		count++
	}
	switch count {
	case 0:
		return Method{}, false, false
	case 1:
		return found, true, false
	default:
		return found, false, true
	}
}

func (vm *VM) firstRegisteredMethodByArity(typeName, method string, args []Value) (Method, bool) {
	return vm.firstRegisteredMethodByAritySeen(typeName, method, args, make(map[string]bool))
}

func (vm *VM) firstRegisteredMethodByAritySeen(typeName, method string, args []Value, seen map[string]bool) (Method, bool) {
	var interfaces []string
	for typeName != "" {
		if seen[typeName] {
			return Method{}, false
		}
		seen[typeName] = true
		if target, ok := vm.firstApplicableInstanceMethodByArity(typeName+"."+method, args); ok {
			return target, true
		}
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		interfaces = append(interfaces, vm.resolvedInterfaceNames(class)...)
		typeName = vm.resolvedSuperClassName(class)
	}
	for _, iface := range interfaces {
		if target, ok := vm.firstRegisteredMethodByAritySeen(iface, method, args, seen); ok {
			return target, true
		}
	}
	return Method{}, false
}

func (vm *VM) firstMethodByArity(name string, arity int) (Method, bool) {
	candidates := vm.registeredMethodCandidates(name)
	for _, candidate := range candidates {
		if len(candidate.Params) == arity {
			return candidate, true
		}
	}
	if method, ok := vm.registeredMethod(name); ok && len(method.Params) == arity {
		return method, true
	}
	return Method{}, false
}

func (vm *VM) firstInstanceMethodByArity(name string, arity int) (Method, bool) {
	candidates := vm.registeredMethodCandidates(name)
	for _, candidate := range candidates {
		if !candidate.IsStatic && len(candidate.Params) == arity {
			return candidate, true
		}
	}
	if method, ok := vm.registeredMethod(name); ok && !method.IsStatic && len(method.Params) == arity {
		return method, true
	}
	return Method{}, false
}

func (vm *VM) firstApplicableInstanceMethodByArity(name string, args []Value) (Method, bool) {
	candidates := vm.registeredMethodCandidates(name)
	for _, candidate := range candidates {
		if candidate.IsStatic || len(candidate.Params) != len(args) || !vm.methodApplicable(&candidate, args) {
			continue
		}
		return candidate, true
	}
	if method, ok := vm.registeredMethod(name); ok && !method.IsStatic && len(method.Params) == len(args) && vm.methodApplicable(&method, args) {
		return method, true
	}
	return Method{}, false
}

func (vm *VM) dispatchAccessMethod(staticType string, target Method, method string, args []Value) Method {
	staticType = vm.resolveTypeNameInClass(vm.currentClass, staticType)
	if staticType == "" {
		return target
	}
	surface, ok, ambiguous := vm.resolveInstanceMethodForArgs(staticType, method, args)
	if !ok || ambiguous {
		return target
	}
	if strings.EqualFold(surface.ClassName, target.ClassName) || vm.isSubclass(target.ClassName, surface.ClassName) {
		return surface
	}
	return target
}

func (vm *VM) interfaceMethodCandidates(typeName, method string, seen map[string]bool) []Method {
	key := strings.ToLower(typeName)
	if typeName == "" || seen[key] {
		return nil
	}
	seen[key] = true
	var candidates []Method
	for _, candidate := range vm.registeredMethodCandidates(typeName + "." + method) {
		if !candidate.IsStatic {
			candidates = append(candidates, candidate)
		}
	}
	if class, ok := vm.lookupClass(typeName); ok {
		for _, parent := range vm.resolvedInterfaceNames(class) {
			candidates = append(candidates, vm.interfaceMethodCandidates(parent, method, seen)...)
		}
	}
	return candidates
}

func (vm *VM) resolveValueInstanceMethodForArgs(receiverName string, receiver Value, method string, args []Value) (Method, bool, bool) {
	runtimeType := runtimeObjectType(receiver)
	staticType := vm.declaredReceiverType(receiverName)
	if staticType == "" {
		staticType = receiver.Static
	}
	staticType = vm.resolveTypeNameInClass(vm.currentClass, staticType)
	if len(args) == 1 && strings.EqualFold(method, "equals") && strings.EqualFold(canonicalRuntimePlatformType(staticType), "Object") {
		return vm.equalityMethod(receiver, args[0])
	}
	if bound, found := vm.genericInterfaceComparatorBoundMethod(staticType, receiver, method, args); found {
		return bound, true, false
	}
	class, known := vm.lookupClass(staticType)
	if !known {
		return vm.resolveInstanceMethodForArgs(runtimeType, method, args)
	}
	// R001/R007/R008 select a signature from the declared receiver surface,
	// then dispatch that signature's implementation. A narrower overload on
	// the concrete class cannot replace the selected interface/base signature.
	surface, ok, ambiguous := vm.resolveInstanceMethodForArgs(staticType, method, args)
	if ambiguous {
		return surface, ok, ambiguous
	}
	if !ok {
		// R030/C030 establish only the canonical one-argument equals(Object)
		// surface for an interface. Do not synthesize other Object signatures;
		// their existing runtime/default-member path remains responsible.
		if !class.IsInterface || canonicalObjectMemberMethod(method) != "equals" {
			if canonicalObjectMemberMethod(method) != "" {
				return vm.resolveInstanceMethodForArgs(runtimeType, method, args)
			}
			return Method{}, false, false
		}
		if len(args) != 1 {
			return Method{}, false, false
		}
		surface = Method{ClassName: "System.Object", Params: []Param{{Type: "Object"}}}
	}
	// R010/R013 retain override and inherited-body dispatch for the selected
	// signature. Do not re-run overload applicability on the runtime surface.
	if target, found := vm.implementationOf(surface, method, runtimeType, func(candidate Method) bool {
		return class.IsInterface && vm.observedStaticInterfaceImplementation(receiver, surface, candidate)
	}); found {
		return target, true, false
	}
	if class.IsInterface && methodHasModifier(surface.Modifiers, "abstract") {
		if target, found, ambiguous := vm.abstractRecordListImplementation(receiver, surface, method, args); found || ambiguous {
			return target, found, ambiguous
		}
	}
	return surface, ok, false
}

// implementationOf finds the body of a chosen declaration for an object of
// class runtimeType: the nearest class with the same signature, up to the class
// of the declaration. acceptStatic admits a static that stands in for an
// interface method.
func (vm *VM) implementationOf(surface Method, method, runtimeType string, acceptStatic func(Method) bool) (Method, bool) {
	seen := make(map[string]bool)
	for runtimeType != "" && !seen[strings.ToLower(runtimeType)] {
		seen[strings.ToLower(runtimeType)] = true
		// At the selected declaration's owner, retain the resolved body. A raw
		// registry scan can replace it with a generated alias of the same
		// signature. Only subclasses need an implementation lookup.
		if strings.EqualFold(runtimeType, surface.ClassName) && !methodHasModifier(surface.Modifiers, "abstract") {
			return surface, true
		}
		var target Method
		found := false
		runtimeClass, knownRuntimeClass := vm.lookupClass(runtimeType)
		for _, candidate := range vm.registeredMethodCandidates(runtimeType + "." + method) {
			if knownRuntimeClass && vm.receiverDependencyOverrideAlias(runtimeClass, candidate, surface) {
				continue
			}
			if candidate.IsStatic && (acceptStatic == nil || !acceptStatic(candidate)) || methodHasModifier(candidate.Modifiers, "abstract") || !vm.sameResolvedMethodParams(candidate, surface) {
				continue
			}
			if !found || vm.preferMethodCandidate(candidate, target) {
				target, found = candidate, true
			}
		}
		if found {
			return target, true
		}
		if !knownRuntimeClass {
			break
		}
		runtimeType = vm.resolvedSuperClassName(runtimeClass)
	}
	return Method{}, false
}

func (vm *VM) sameResolvedMethodParams(left, right Method) bool {
	if len(left.Params) != len(right.Params) {
		return false
	}
	for i := range left.Params {
		leftType := vm.methodParamSignatureType(left, left.Params[i].Type)
		rightType := vm.methodParamSignatureType(right, right.Params[i].Type)
		if !strings.EqualFold(canonicalRuntimePlatformType(leftType), canonicalRuntimePlatformType(rightType)) &&
			!vm.classNamesReferToSameRuntimeType(leftType, rightType) {
			return false
		}
	}
	return true
}

func (vm *VM) methodParamSignatureType(method Method, typeName string) string {
	typeName = vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(&method), typeName)
	// Owned iterator_enum_native.json API62/67/68 observations identify these
	// two spellings in interface and concrete signatures. A project enum with the short name retains its
	// declared identity; only the unshadowed platform enum gains its namespace.
	if strings.EqualFold(typeName, "LoggingLevel") {
		if class, ok := vm.lookupClass(typeName); !ok || class.PlatformType {
			return "System.LoggingLevel"
		}
	}
	return typeName
}

func (vm *VM) staticConcreteOverrideForAbstract(baseType, className, method string, args []Value) (Method, bool) {
	baseClass, ok := vm.lookupClass(baseType)
	if !ok || (!baseClass.IsInterface && !baseClass.IsAbstract) {
		return Method{}, false
	}
	target, ok, ambiguous := vm.resolveStaticMethodForArgs(className, method, args)
	if !ok || ambiguous || methodHasModifier(target.Modifiers, "abstract") {
		return Method{}, false
	}
	return target, true
}

func sameTypeQualifier(baseType, className string) bool {
	baseDot := strings.IndexByte(baseType, '.')
	classDot := strings.IndexByte(className, '.')
	if baseDot < 0 {
		return classDot < 0
	}
	if classDot < 0 {
		return false
	}
	return strings.EqualFold(baseType[:baseDot], className[:classDot])
}

func classExtendsType(class Class, baseType string) bool {
	return strings.EqualFold(class.SuperClass, baseType) || strings.EqualFold(shortTypeName(class.SuperClass), shortTypeName(baseType))
}

func receiverHasClassField(receiver Value, class Class) bool {
	for name := range class.Fields {
		if _, _, ok := objectFieldValue(receiver, name); ok {
			return true
		}
	}
	return false
}

func (vm *VM) concreteOverrideByReceiverFields(receiver Value, baseType, method string, args []Value) (Method, bool) {
	var found Method
	count := 0
	for className, class := range vm.ClassEntries() {
		if strings.EqualFold(className, baseType) || vm.classIsTestScoped(className) || !receiverHasClassField(receiver, class) {
			continue
		}
		target, ok, ambiguous := vm.resolveInstanceMethodForArgs(className, method, args)
		if !ok || ambiguous || methodHasModifier(target.Modifiers, "abstract") {
			continue
		}
		count++
		if count > 1 {
			return Method{}, false
		}
		found = target
	}
	return found, count == 1
}

func (vm *VM) classIsTestScoped(className string) bool {
	if class, ok := vm.classEntry(className); ok && class.IsTest {
		return true
	}
	top, nested := lexicalTopLevel(className)
	if !nested {
		return strings.Contains(top, "Test")
	}
	class, ok := vm.classEntry(top)
	return (ok && class.IsTest) || strings.Contains(top, "Test")
}

func (vm *VM) resolveInstanceMethodForArgsSeen(typeName, method string, args []Value, seen map[string]bool) (Method, bool, bool) {
	var interfaces []string
	for typeName != "" {
		if seen[typeName] {
			return Method{}, false, false
		}
		seen[typeName] = true
		if target, ok, ambiguous := vm.matchRegisteredInstanceMethod(typeName+"."+method, args); ok || ambiguous {
			return target, ok, ambiguous
		}
		class, ok := vm.lookupClass(typeName)
		if !ok {
			break
		}
		interfaces = append(interfaces, vm.resolvedInterfaceNames(class)...)
		typeName = vm.resolvedSuperClassName(class)
	}
	for _, iface := range interfaces {
		if target, ok, ambiguous := vm.resolveInterfaceMethodForArgsSeen(iface, method, args, seen); ok || ambiguous {
			return target, ok, ambiguous
		}
	}
	return Method{}, false, false
}

func (vm *VM) resolveInterfaceMethodSeen(typeName, method string, seen map[string]bool) (Method, bool) {
	if typeName == "" || seen[typeName] {
		return Method{}, false
	}
	seen[typeName] = true
	if target, ok := vm.registeredMethod(typeName + "." + method); ok && !target.IsStatic {
		return target, true
	}
	class, ok := vm.classEntry(typeName)
	if !ok {
		return Method{}, false
	}
	for _, iface := range vm.resolvedInterfaceNames(class) {
		if target, ok := vm.resolveInterfaceMethodSeen(iface, method, seen); ok {
			return target, true
		}
	}
	return Method{}, false
}

func (vm *VM) resolveInterfaceMethodForArgsSeen(typeName, method string, args []Value, seen map[string]bool) (Method, bool, bool) {
	if typeName == "" || seen[typeName] {
		return Method{}, false, false
	}
	seen[typeName] = true
	if target, ok, ambiguous := vm.matchRegisteredInstanceMethod(typeName+"."+method, args); ok || ambiguous {
		return target, ok, ambiguous
	}
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return Method{}, false, false
	}
	for _, iface := range vm.resolvedInterfaceNames(class) {
		if target, ok, ambiguous := vm.resolveInterfaceMethodForArgsSeen(iface, method, args, seen); ok || ambiguous {
			return target, ok, ambiguous
		}
	}
	return Method{}, false, false
}

func (vm *VM) resolveStaticMethodForArgs(typeName, method string, args []Value) (Method, bool, bool) {
	target, ok, ambiguous, _ := vm.resolveStaticMethodForArgsWithOrigin(typeName, method, args)
	return target, ok, ambiguous
}

// resolveStaticMethodForArgsWithOrigin records whether resolution used the lexical enclosing-class fallback.
func (vm *VM) resolveStaticMethodForArgsWithOrigin(typeName, method string, args []Value) (Method, bool, bool, bool) {
	if choice := vm.declaredChoice(overloadCall{Kind: overload.Static, Type: typeName, Name: method}, args); choice != nil {
		return *choice.Method, true, false, choice.Enclosing
	}
	candidates := vm.staticTypeNameCandidates(typeName)
	var keyStorage [128]byte
	cacheKey := vm.appendMethodResolveCacheKey(keyStorage[:0], 's', candidates, method, args)
	if cached, ok := vm.methodResolveCache[string(cacheKey)]; ok {
		return cached.Method, cached.OK, false, cached.Enclosing
	}
	// A project caller resolves an unqualified static call against the local
	// (non-dependency) class chain first, so a managed dependency class of the
	// same bare name cannot shadow a locally redefined class (the nc fork
	// pattern, e.g. a local SObjectDomain.triggerHandler shadowed by the pkg
	// package). Mirrors the instance-method local-preference. Falls back to the
	// full walk when the local chain has no match; dependency callers keep
	// binding their own package via preferMethodCandidate.
	if !vm.currentMethod.Dependency {
		if target, ok, ambiguous := vm.resolveLocalStaticMethodForArgs(candidates, method, args); ok || ambiguous {
			if !ambiguous {
				if vm.methodResolveCache == nil {
					vm.methodResolveCache = make(map[string]methodResolution)
				}
				vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: ok}
			}
			return target, ok, ambiguous, false
		}
	}
	for _, candidateType := range candidates {
		for searchType := candidateType; searchType != ""; {
			target, ok, ambiguous := vm.matchRegisteredStaticMethod(searchType+"."+method, args)
			if ambiguous {
				return Method{}, false, true, false
			}
			if ok {
				if vm.methodResolveCache == nil {
					vm.methodResolveCache = make(map[string]methodResolution)
				}
				vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: true}
				return target, true, false, false
			}
			class, ok := vm.lookupClass(searchType)
			if !ok {
				break
			}
			searchType = vm.resolvedSuperClassName(class)
		}
	}
	// Only a registered nested class has a lexical enclosing class. A dot in
	// a namespace-qualified top-level name does not create one.
	for _, candidateType := range candidates {
		class, ok := vm.lookupClass(candidateType)
		if !ok || !class.Nested {
			continue
		}
		qualified := class.runtimeName()
		dot := strings.LastIndexByte(qualified, '.')
		if dot <= 0 {
			continue
		}
		for owner := qualified[:dot]; owner != ""; {
			target, ok, ambiguous := vm.matchRegisteredStaticMethod(owner+"."+method, args)
			if ambiguous {
				return Method{}, false, true, true
			}
			if ok {
				if vm.methodResolveCache == nil {
					vm.methodResolveCache = make(map[string]methodResolution)
				}
				vm.methodResolveCache[string(cacheKey)] = methodResolution{Method: target, OK: true, Enclosing: true}
				return target, true, false, true
			}
			ownerClass, ok := vm.lookupClass(owner)
			if !ok {
				break
			}
			owner = vm.resolvedSuperClassName(ownerClass)
		}
	}
	if vm.methodResolveCache == nil {
		vm.methodResolveCache = make(map[string]methodResolution)
	}
	vm.methodResolveCache[string(cacheKey)] = methodResolution{}
	return Method{}, false, false, false
}

// resolveLocalStaticMethodForArgs walks only the local (non-dependency) class
// chain for each static type-name candidate, considering only local static
// method candidates. It lets a project caller bind a locally redefined class's
// static method instead of a managed-dependency class registered under the same
// bare name. It returns not-found when no local chain provides a match, so the
// caller falls back to the full resolution that may reach dependency-only
// methods.
func (vm *VM) resolveLocalStaticMethodForArgs(candidates []string, method string, args []Value) (Method, bool, bool) {
	for _, candidateType := range candidates {
		seen := make(map[string]bool)
		for searchType := candidateType; searchType != ""; {
			if seen[searchType] {
				break
			}
			seen[searchType] = true
			class, ok := vm.lookupClass(searchType)
			if !ok || class.Dependency {
				break
			}
			if target, found, ambiguous := vm.matchLocalStaticMethodAtType(searchType, method, args); found || ambiguous {
				return target, found, ambiguous
			}
			searchType = vm.resolvedSuperClassName(class)
		}
	}
	return Method{}, false, false
}

// matchLocalStaticMethodAtType matches searchType.method against only the local
// (non-dependency, static) registered candidates at this single level.
func (vm *VM) matchLocalStaticMethodAtType(searchType, method string, args []Value) (Method, bool, bool) {
	candidates := vm.registeredMethodCandidates(searchType + "." + method)
	if len(candidates) == 0 {
		return Method{}, false, false
	}
	local := make([]Method, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.Dependency || !candidate.IsStatic {
			continue
		}
		local = append(local, candidate)
	}
	if len(local) == 0 {
		return Method{}, false, false
	}
	return vm.matchMethodByArgs(local, args)
}

func (vm *VM) currentExecutionNamespace() string {
	if vm == nil {
		return ""
	}
	if strings.TrimSpace(vm.currentNamespace) != "" {
		return strings.TrimSpace(vm.currentNamespace)
	}
	if strings.TrimSpace(vm.currentClass) == "" {
		return ""
	}
	// An empty trigger namespace is also a complete answer.
	if vm.currentMethod.ClassName == vm.currentClass && (vm.currentMethod.isTrigger || vm.currentMethod.isTriggerLocal()) {
		return strings.TrimSpace(vm.currentMethod.Namespace)
	}
	if memo := &vm.execNamespaceMemo; memo.valid && memo.generation == vm.classLookupGeneration && memo.class == vm.currentClass {
		return memo.namespace
	}
	// The namespace sits on the lazy shell, so the unbuilt entry is enough.
	if class, ok := vm.classEntryRaw(vm.currentClass); ok {
		namespace := strings.TrimSpace(class.Namespace)
		vm.execNamespaceMemo = execNamespaceMemo{class: vm.currentClass, generation: vm.classLookupGeneration, namespace: namespace, valid: true}
		return namespace
	}
	return vm.triggerNamespaceByName(vm.currentClass)
}

func (vm *VM) matchRegisteredStaticMethod(name string, args []Value) (Method, bool, bool) {
	filterStatic := func(candidates []Method) []Method {
		static := make([]Method, 0, len(candidates))
		for _, candidate := range candidates {
			if candidate.IsStatic {
				static = append(static, candidate)
			}
		}
		return static
	}
	if candidates := filterStatic(vm.registeredMethodCandidates(name)); len(candidates) > 0 {
		return vm.matchMethodByArgs(candidates, args)
	}
	method, ok := vm.registeredMethod(name)
	if !ok || !method.IsStatic || len(method.Params) != len(args) {
		return Method{}, false, false
	}
	resolutionClass := vm.methodTypeResolutionClass(&method)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		if paramType == "" {
			paramType = param.Type
		}
		if err := vm.ensureAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i])); err != nil {
			return Method{}, false, false
		}
	}
	return method, true, false
}

func (vm *VM) matchRegisteredMethod(name string, args []Value) (Method, bool, bool) {
	if strings.Contains(name, ".") && vm.currentClass != "" {
		if callerNS := vm.classNamespace(vm.currentClass); callerNS != "" && !hasPrefixFold(name, strings.ToLower(callerNS)+".") {
			if method, ok, ambiguous := vm.matchRegisteredMethodInNamespace(callerNS, name, args); ok || ambiguous {
				return method, ok, ambiguous
			}
		}
	}
	if candidates := vm.registeredMethodCandidates(name); len(candidates) > 0 {
		return vm.matchMethodByArgs(candidates, args)
	}
	method, ok := vm.registeredMethod(name)
	if !ok {
		return Method{}, false, false
	}
	if len(method.Params) != len(args) {
		return Method{}, false, false
	}
	resolutionClass := vm.methodTypeResolutionClass(&method)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		if err := vm.ensureAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i])); err != nil {
			return Method{}, false, false
		}
	}
	return method, true, false
}

func (vm *VM) matchRegisteredMethodInNamespace(namespace, name string, args []Value) (Method, bool, bool) {
	namespace = strings.TrimSpace(namespace)
	name = strings.TrimSpace(name)
	if namespace == "" || name == "" {
		return Method{}, false, false
	}
	qualified := namespace + "." + name
	if candidates := vm.registeredMethodCandidates(qualified); len(candidates) > 0 {
		return vm.matchMethodByArgs(candidates, args)
	}
	method, ok := vm.registeredMethod(qualified)
	if !ok {
		return Method{}, false, false
	}
	if len(method.Params) != len(args) {
		return Method{}, false, false
	}
	resolutionClass := vm.methodTypeResolutionClass(&method)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		if err := vm.ensureAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i])); err != nil {
			return Method{}, false, false
		}
	}
	return method, true, false
}

// typeNameIsLocalClass reports whether typeName resolves to a registered local
// (non-dependency) class. Used to decide when managed-dependency method
// candidates must not shadow a local class of the same bare name.
func (vm *VM) typeNameIsLocalClass(typeName string) bool {
	class, ok := vm.lookupClass(typeName)
	return ok && !class.Dependency
}

func (vm *VM) matchRegisteredInstanceMethod(name string, args []Value) (Method, bool, bool) {
	if candidates := vm.registeredMethodCandidates(name); len(candidates) > 0 {
		instance := make([]Method, 0, len(candidates))
		for _, candidate := range candidates {
			if !candidate.IsStatic {
				instance = append(instance, candidate)
			}
		}
		return vm.matchMethodByArgs(instance, args)
	}
	method, ok := vm.registeredMethod(name)
	if !ok || method.IsStatic {
		return Method{}, false, false
	}
	if len(method.Params) != len(args) {
		return Method{}, false, false
	}
	resolutionClass := vm.methodTypeResolutionClass(&method)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		if err := vm.ensureAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i])); err != nil {
			return Method{}, false, false
		}
	}
	return method, true, false
}

func (vm *VM) registeredMethodCandidates(name string) []Method {
	if vm.methodCandidates != nil {
		if candidates, ok := vm.methodCandidates[name]; ok {
			return candidates
		}
	} else {
		vm.methodCandidates = make(map[string][]Method)
	}
	exact := vm.registeredOverloads(name)
	folded := vm.registeredFolded(strings.ToLower(name))
	if len(exact) == 0 {
		vm.methodCandidates[name] = folded
		return folded
	}
	if len(folded) == 0 {
		vm.methodCandidates[name] = exact
		return exact
	}
	out := make([]Method, 0, len(exact)+len(folded))
	seen := make(map[string]bool, len(exact)+len(folded))
	appendUnique := func(method Method) {
		key := registeredMethodCandidateKey(method)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, method)
	}
	for _, method := range exact {
		appendUnique(method)
	}
	for _, method := range folded {
		appendUnique(method)
	}
	vm.methodCandidates[name] = out
	return out
}

// Keep the lookup key in caller-provided storage. A cache hit uses Go's
// allocation-free byte slice to string conversion for map lookups.
func (vm *VM) appendMethodResolveCacheKey(key []byte, kind byte, types []string, method string, args []Value) []byte {
	key = append(key, kind)
	if vm.currentMethod.Dependency {
		key = append(key, ":dependency|"...)
	} else {
		key = append(key, ":project|"...)
		key = append(key, vm.currentMethod.SourceUnit...)
		key = append(key, '|')
	}
	if entry := vm.testSourceEntry(); entry != nil {
		key = append(key, "test-entry|"...)
		key = append(key, entry.className...)
		key = append(key, '|')
		key = append(key, entry.file...)
		key = append(key, '|')
	} else if entry := vm.testSourceCaller(); entry != nil {
		key = append(key, "test-source|"...)
		key = append(key, entry.className...)
		key = append(key, '|')
		key = append(key, entry.file...)
		key = append(key, '|')
	}
	for i, typeName := range types {
		if i > 0 {
			key = append(key, '|')
		}
		key = appendLower(key, typeName)
	}
	key = append(key, '|')
	key = appendLower(key, method)
	// Keep the argument encoding consistent with valueShape.
	for i := range args {
		arg := &args[i]
		key = append(key, '|')
		key = append(key, string(arg.Kind)...)
		if arg.Type != "" {
			key = append(key, ':')
			key = append(key, arg.Type...)
		}
		if arg.Static != "" {
			key = append(key, ":static="...)
			key = append(key, arg.Static...)
		}
		if arg.Runtime != "" {
			key = append(key, ":runtime="...)
			key = append(key, arg.Runtime...)
		}
	}
	return key
}

func (vm *VM) testSourceEntry() *testExecutionEntry {
	if entry := vm.testExecutionEntry; entry != nil && entry.file != "" && len(vm.callStack)+1 == entry.depth {
		return entry
	}
	return nil
}

// A source-bound setup and any helpers declared in that occurrence resolve
// methods of their own class from the same file.
func (vm *VM) testSourceCaller() *testExecutionEntry {
	entry := vm.testExecutionEntry
	if entry != nil && entry.file != "" &&
		strings.EqualFold(vm.currentMethod.ClassName, entry.className) &&
		sameMethodFile(vm.currentMethod.File, entry.file) {
		return entry
	}
	return nil
}

func (vm *VM) matchMethodByArgs(candidates []Method, args []Value) (Method, bool, bool) {
	if entry := vm.testSourceEntry(); entry != nil {
		for _, method := range candidates {
			if strings.EqualFold(method.ClassName, entry.className) && sameMethodFile(method.File, entry.file) && vm.methodApplicable(&method, args) {
				vm.lastAmbiguous = nil
				return method, true, false
			}
		}
	} else if entry := vm.testSourceCaller(); entry != nil {
		candidates = slices.DeleteFunc(slices.Clone(candidates), func(method Method) bool {
			return strings.EqualFold(method.ClassName, entry.className) && !sameMethodFile(method.File, entry.file)
		})
	}
	if vm.capturedUserClassSetOverloadRejection(candidates, args) {
		vm.lastAmbiguous = nil
		return Method{}, false, false
	}
	if target, captured := vm.equalsUserObjectArgumentOverload(candidates, args); captured {
		vm.lastAmbiguous = nil
		return target, true, false
	}
	// Most calls have one applicable candidate, and it is the target.
	first := -1
	var applicable []Method
	// seen maps a source alias key to its slot in applicable. Keys only
	// matter once a second candidate applies.
	var seen map[string]int
	for i := range candidates {
		if vm.methodApplicable(&candidates[i], args) {
			if first < 0 {
				first = i
				continue
			}
			candidate := candidates[i]
			if seen == nil {
				applicable = append(make([]Method, 0, len(candidates)-i+1), candidates[first])
				seen = make(map[string]int, len(candidates))
				seen[registeredMethodSourceAliasKey(applicable[0])] = 0
			}
			signature := registeredMethodSourceAliasKey(candidate)
			if index, exists := seen[signature]; exists {
				if vm.preferMethodCandidate(candidate, applicable[index]) {
					applicable[index] = candidate
				}
				continue
			}
			seen[signature] = len(applicable)
			applicable = append(applicable, candidate)
		}
	}
	if seen == nil {
		vm.lastAmbiguous = nil
		if first < 0 {
			return Method{}, false, false
		}
		return candidates[first], true, false
	}
	vm.sortMethodCandidatesForCaller(applicable)
	target, ok, ambiguous := vm.bestMethodBySpecificity(applicable, args)
	if ambiguous {
		vm.lastAmbiguous = &overloadDiagnostic{
			Args:       append([]Value(nil), args...),
			Candidates: append([]Method(nil), applicable...),
		}
	} else {
		vm.lastAmbiguous = nil
	}
	return target, ok, ambiguous
}

func (vm *VM) preferMethodCandidate(candidate, existing Method) bool {
	if !vm.currentMethod.Dependency && !candidate.Dependency && !existing.Dependency && vm.currentMethod.SourceUnit != "" {
		left := candidate.SourceUnit == vm.currentMethod.SourceUnit
		right := existing.SourceUnit == vm.currentMethod.SourceUnit
		if left != right {
			return left
		}
	}
	if vm.currentMethod.Dependency {
		return methodOrigin(candidate) == symbolOriginDependency && methodOrigin(existing) != symbolOriginDependency
	}
	return methodOrigin(candidate) == symbolOriginProject && methodOrigin(existing) != symbolOriginProject
}

func (vm *VM) sortMethodCandidatesForCaller(methods []Method) {
	sort.SliceStable(methods, func(i, j int) bool {
		left := vm.methodCandidateRank(methods[i])
		right := vm.methodCandidateRank(methods[j])
		if left != right {
			return left < right
		}
		if methods[i].ClassName != methods[j].ClassName {
			return methods[i].ClassName < methods[j].ClassName
		}
		if methods[i].Name != methods[j].Name {
			return methods[i].Name < methods[j].Name
		}
		return methods[i].File < methods[j].File
	})
}

func (vm *VM) methodCandidateRank(method Method) int {
	rank := 2 * dependencyPreferenceRank(methodOrigin(method), vm.currentMethod.Dependency)
	if !vm.currentMethod.Dependency && !method.Dependency && vm.currentMethod.SourceUnit != "" && method.SourceUnit != vm.currentMethod.SourceUnit {
		rank++
	}
	return rank
}

func (vm *VM) methodApplicable(candidate *Method, args []Value) bool {
	if len(candidate.Params) != len(args) {
		return false
	}
	resolutionClass := ""
	for i, param := range candidate.Params {
		if i == 0 {
			resolutionClass = vm.methodTypeResolutionClass(candidate)
		}
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		value := vm.valueWithTypesResolvedInClass(resolutionClass, args[i])
		// Method applicability follows the declared class/interface type.
		// A runtime subtype cannot authorize a downcast-only candidate.
		declaredType := value.Static
		if declaredType == "" && value.Kind == ValueNull {
			declaredType = value.Type
		}
		if slot := numericSlotType(value); slot != "" {
			value = numericSlotStandIn(slot)
		}
		if !candidate.IsConstructor && declaredType != "" && !strings.EqualFold(canonicalRuntimePlatformType(declaredType), "Object") {
			if _, known := vm.lookupClass(declaredType); known && !vm.typeAssignableTo(declaredType, paramType) && !vm.siteArgumentFits(args, i, paramType) {
				return false
			}
		}
		if vm.conversionScore(paramType, value) < 0 {
			return false
		}
	}
	return true
}

func (vm *VM) methodTypeResolutionClass(method *Method) string {
	className := strings.TrimSpace(method.ClassName)
	if className == "" {
		return classNameFromMethod(method.Name)
	}
	if resolved, ok := vm.resolveClassName(className); ok {
		return resolved
	}
	return className
}

func (vm *VM) valueWithTypesResolvedInClass(className string, value Value) Value {
	// Record and query identities already refer to schema types. Resolving them
	// lexically could replace a standard object with a same-named local class.
	if (value.Kind == ValueObject && !value.classInstance && vm.isSObjectLikeType(runtimeObjectType(value))) || inlineSOQLQueryText(value) != "" {
		return value
	}
	resolve := func(typeName string) string {
		if strings.TrimSpace(typeName) == "" || strings.EqualFold(typeName, "Type") {
			return typeName
		}
		return vm.resolveTypeNameInClass(className, typeName)
	}
	resolveValueRuntimeType := func(typeName string) string {
		if vm.platformQualifiedStaticTypeMatches(value.Static, typeName) {
			return typeName
		}
		return resolve(typeName)
	}
	value.Static = resolve(value.Static)
	value.Runtime = resolveValueRuntimeType(value.Runtime)
	if value.Kind == ValueObject && !strings.EqualFold(value.Type, "Type") {
		value.Type = resolveValueRuntimeType(value.Type)
	}
	return value
}

func (vm *VM) ambiguousOverloadError(callee string, args []Value) error {
	message := fmt.Sprintf("ambiguous overload for call %q", callee)
	diag := vm.lastAmbiguous
	if diag == nil || len(diag.Candidates) == 0 {
		diag = &overloadDiagnostic{Args: append([]Value(nil), args...)}
	}
	argTypes := runtimeArgTypes(diag.Args)
	if len(argTypes) == 0 && len(args) > 0 {
		argTypes = runtimeArgTypes(args)
	}
	if len(argTypes) > 0 {
		message += "; argument types: " + strings.Join(argTypes, ", ")
	}
	if len(diag.Candidates) > 0 {
		signatures := make([]string, 0, len(diag.Candidates))
		for _, candidate := range diag.Candidates {
			signatures = append(signatures, methodSignature(candidate))
		}
		sort.Strings(signatures)
		message += "; candidates: " + strings.Join(signatures, "; ")
	}
	return fmt.Errorf("%s", message)
}

func runtimeArgTypes(args []Value) []string {
	if len(args) == 0 {
		return nil
	}
	out := make([]string, 0, len(args))
	for i, arg := range args {
		out = append(out, fmt.Sprintf("%d:%s", i+1, valueTypeName(arg)))
	}
	return out
}

func methodSignature(method Method) string {
	name := method.Name
	if name == "" && method.ClassName != "" {
		name = method.ClassName
	}
	return name + methodParamSignature(method)
}

func methodParamSignature(method Method) string {
	params := make([]string, 0, len(method.Params))
	for _, param := range method.Params {
		paramType := strings.TrimSpace(param.Type)
		if paramType == "" {
			paramType = "Object"
		}
		if param.Name != "" {
			params = append(params, param.Name+" "+paramType)
		} else {
			params = append(params, paramType)
		}
	}
	return "(" + strings.Join(params, ", ") + ")"
}

func (vm *VM) bestMethodBySpecificity(applicable []Method, args []Value) (Method, bool, bool) {
	if len(applicable) == 0 {
		return Method{}, false, false
	}
	if vm.ambiguousUntypedNullMethods(applicable, args) {
		return Method{}, false, true
	}
	bestIndex := -1
	for i, candidate := range applicable {
		moreSpecificThanAll := true
		for j, other := range applicable {
			if i == j {
				continue
			}
			switch vm.compareMethodSpecificityForArgs(candidate, other, args) {
			case -1, 2:
				moreSpecificThanAll = false
			}
			if !moreSpecificThanAll {
				break
			}
		}
		if moreSpecificThanAll {
			if bestIndex >= 0 && vm.compareMethodSpecificityForArgs(candidate, applicable[bestIndex], args) == 0 {
				continue
			}
			if bestIndex >= 0 {
				return Method{}, false, true
			}
			bestIndex = i
		}
	}
	if bestIndex < 0 {
		if scored, ok := vm.bestMethodByConversionScore(applicable, args); ok {
			return scored, true, false
		}
		return Method{}, false, true
	}
	return applicable[bestIndex], true, false
}

func (vm *VM) ambiguousUntypedNullMethods(applicable []Method, args []Value) bool {
	if len(applicable) < 2 || len(args) == 0 {
		return false
	}
	for _, arg := range args {
		if arg.Kind != ValueNull || arg.Type != "" || arg.Static != "" {
			return false
		}
	}
	// Type-system R167-R171/C010 reject distinct user overloads for all-untyped-null
	// calls. Platform methods and constructors have separate contracts.
	for _, method := range applicable {
		if method.IsConstructor || methodHasModifier(method.Modifiers, "passive-generated") || len(method.Params) != len(args) {
			return false
		}
	}
	first := applicable[0]
	for i, param := range first.Params {
		firstType := nullOverloadParameterIdentity(vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(&first), param.Type))
		for _, method := range applicable[1:] {
			otherType := nullOverloadParameterIdentity(vm.resolveTypeNameInClass(vm.methodTypeResolutionClass(&method), method.Params[i].Type))
			if firstType != otherType {
				return true
			}
		}
	}
	return false
}

func nullOverloadParameterIdentity(typeName string) string {
	typeName = canonicalRuntimePlatformType(typeName)
	if key, value, ok := mapTypeArgs(typeName); ok {
		return "map<" + nullOverloadParameterIdentity(key) + "," + nullOverloadParameterIdentity(value) + ">"
	}
	if base := collectionBase(typeName); base != "" {
		if element, ok := collectionElementType(typeName); ok {
			return strings.ToLower(base) + "<" + nullOverloadParameterIdentity(element) + ">"
		}
	}
	if short, ok := stripLeadingSystemNamespace(typeName); ok {
		if canonical, known := canonicalSystemNamespaceType(short); known {
			typeName = canonical
		}
	}
	return strings.ToLower(typeName)
}

func (vm *VM) compareMethodSpecificityForArgs(left, right Method, args []Value) int {
	if len(args) != len(left.Params) || len(args) != len(right.Params) {
		return vm.compareMethodSpecificity(left, right)
	}
	leftBetter := false
	rightBetter := false
	bareNullLeftBetter := false
	bareNullRightBetter := false
	for i, arg := range args {
		leftResolutionClass := vm.methodTypeResolutionClass(&left)
		rightResolutionClass := vm.methodTypeResolutionClass(&right)
		leftType := vm.resolveTypeNameInClass(leftResolutionClass, left.Params[i].Type)
		rightType := vm.resolveTypeNameInClass(rightResolutionClass, right.Params[i].Type)
		leftScore := vm.conversionScore(leftType, vm.valueWithTypesResolvedInClass(leftResolutionClass, arg))
		rightScore := vm.conversionScore(rightType, vm.valueWithTypesResolvedInClass(rightResolutionClass, arg))
		if arg.Kind == ValueNull && arg.Type == "" && arg.Static == "" {
			bareNullLeftBetter = bareNullLeftBetter || leftScore > rightScore
			bareNullRightBetter = bareNullRightBetter || rightScore > leftScore
			continue
		}
		switch {
		case leftScore > rightScore:
			leftBetter = true
		case rightScore > leftScore:
			rightBetter = true
		}
		if leftBetter && rightBetter {
			return 2
		}
	}
	// An untyped null must not overturn a preference established by typed
	// arguments. Keep existing tie behavior when typed arguments do not decide.
	if !leftBetter && !rightBetter {
		leftBetter, rightBetter = bareNullLeftBetter, bareNullRightBetter
	}
	if leftBetter && rightBetter {
		return 2
	}
	switch {
	case leftBetter:
		return 1
	case rightBetter:
		return -1
	default:
		return vm.compareMethodSpecificity(left, right)
	}
}

func (vm *VM) compareMethodSpecificity(left, right Method) int {
	leftBetter := false
	rightBetter := false
	for i := range left.Params {
		leftType := vm.resolveTypeNameInClass(left.ClassName, left.Params[i].Type)
		rightType := vm.resolveTypeNameInClass(right.ClassName, right.Params[i].Type)
		switch vm.compareTypeSpecificity(leftType, rightType) {
		case 1:
			leftBetter = true
		case -1:
			rightBetter = true
		case 2:
			return 2
		}
		if leftBetter && rightBetter {
			return 2
		}
	}
	switch {
	case leftBetter:
		return 1
	case rightBetter:
		return -1
	default:
		return 0
	}
}

func (vm *VM) resolveExactNestedTypeInClassHierarchy(className, typeName string) (string, bool) {
	for owner := className; owner != ""; {
		var ownerBuf [2]string
		ownerN := fillLexicalOwnerCandidates(owner, &ownerBuf)
		for oi := 0; oi < ownerN; oi++ {
			ownerCandidate := ownerBuf[oi]
			candidate := ownerCandidate + "." + typeName
			if class, ok := vm.classEntry(candidate); ok && strings.Contains(class.Name, ".") {
				return class.runtimeName(), true
			}
		}
		seenSupers := map[string]bool{}
		for super := vm.superClassName(owner); super != ""; super = vm.superClassName(super) {
			key := strings.ToLower(super)
			if seenSupers[key] {
				break
			}
			seenSupers[key] = true
			var ownerBuf [2]string
			ownerN := fillLexicalOwnerCandidates(super, &ownerBuf)
			for oi := 0; oi < ownerN; oi++ {
				ownerCandidate := ownerBuf[oi]
				candidate := ownerCandidate + "." + typeName
				if class, ok := vm.classEntry(candidate); ok && strings.Contains(class.Name, ".") {
					return class.runtimeName(), true
				}
			}
		}
		dot := strings.LastIndex(owner, ".")
		if dot < 0 {
			break
		}
		owner = owner[:dot]
	}
	return "", false
}

func isNamespaceClassAlias(candidate string, class Class) bool {
	return class.Namespace != "" &&
		!strings.Contains(class.Name, ".") &&
		strings.EqualFold(candidate, class.Namespace+"."+class.Name)
}

func namespacedRuntimeClassMatch(candidate string, class Class) bool {
	return class.Namespace != "" && strings.EqualFold(candidate, class.runtimeName())
}

func fillLexicalOwnerCandidates(owner string, buf *[2]string) int {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return 0
	}
	n := 0
	buf[n] = owner
	n++
	if short := shortTypeName(owner); short != "" && !strings.EqualFold(short, owner) {
		buf[n] = short
		n++
	}
	return n
}

func (vm *VM) superClassName(className string) string {
	class, ok := vm.lookupClassRaw(className)
	if !ok {
		return ""
	}
	return vm.resolvedSuperClassName(class)
}

func (vm *VM) superClassNameDuringResolution(className string, resolving map[string]bool) string {
	class, ok := vm.lookupClass(className)
	if !ok {
		return ""
	}
	return vm.resolveSuperClass(class, resolving)
}

type superCycleEntry struct {
	generation uint64
	cyclic     bool
}

func superCycleKey(class Class) string {
	return strings.ToLower(class.Namespace + "|" + class.Name)
}

func (vm *VM) resolveSuperClass(class Class, resolving map[string]bool) string {
	if strings.TrimSpace(class.SuperClass) == "" {
		return ""
	}
	key := superCycleKey(class)
	if resolving[key] {
		// Inherited inner-type lookup can seek a superclass whose
		// resolution already depends on this lookup.
		return ""
	}
	outermost := resolving == nil
	if outermost {
		resolving = make(map[string]bool)
	}
	resolving[key] = true
	defer delete(resolving, key)

	name := vm.resolvedSuperClassNameUnchecked(class, resolving)
	if name == "" {
		return ""
	}
	if entry, ok := vm.superCycleCache[key]; outermost && ok && entry.generation == vm.classLookupGeneration {
		if entry.cyclic {
			return ""
		}
		return name
	}

	cyclic := vm.superClassChainCyclic(key, name, resolving)
	// A nested check may have skipped an active superclass lookup. Its
	// verdict is valid only in this resolution, so leave the cache alone.
	if outermost {
		if vm.superCycleCache == nil {
			vm.superCycleCache = make(map[string]superCycleEntry)
		}
		vm.superCycleCache[key] = superCycleEntry{generation: vm.classLookupGeneration, cyclic: cyclic}
	}
	if cyclic {
		return ""
	}
	return name
}

func (vm *VM) superClassChainCyclic(key, name string, resolving map[string]bool) bool {
	seen := map[string]bool{key: true}
	for name != "" {
		superClass, ok := vm.lookupClass(name)
		if !ok {
			break
		}
		nextKey := superCycleKey(superClass)
		if seen[nextKey] {
			return true
		}
		seen[nextKey] = true
		name = vm.resolvedSuperClassNameUnchecked(superClass, resolving)
	}
	return false
}

func (vm *VM) resolvedSuperClassNameUnchecked(class Class, resolving map[string]bool) string {
	superName := strings.TrimSpace(class.SuperClass)
	if superName == "" {
		return ""
	}
	if namespace := strings.TrimSpace(class.Namespace); namespace != "" && strings.Contains(superName, ".") && !hasPrefixFold(superName, strings.ToLower(namespace)+".") {
		if superClass, ok := vm.lookupClass(namespace + "." + superName); ok {
			return superClass.runtimeName()
		}
	}
	if strings.Contains(superName, ".") {
		if resolved, ok := vm.resolveClassName(superName); ok {
			return resolved
		}
		return superName
	}
	if resolved, ok := vm.resolveLexicalNestedTypeName(class.Name, superName); ok {
		return resolved
	}
	if namespace := strings.TrimSpace(class.Namespace); namespace != "" {
		if superClass, ok := vm.lookupClassInNamespace(namespace, superName); ok {
			return superClass.runtimeName()
		}
	}
	// An inner class may extend a type inherited by its enclosing class.
	for enclosing := class.Name; strings.Contains(enclosing, "."); {
		enclosing = enclosing[:strings.LastIndexByte(enclosing, '.')]
		seen := make(map[string]bool)
		for super := vm.superClassNameDuringResolution(enclosing, resolving); super != ""; super = vm.superClassNameDuringResolution(super, resolving) {
			key := strings.ToLower(super)
			if seen[key] {
				break
			}
			seen[key] = true
			if resolved, ok := vm.resolveLexicalNestedTypeName(super, superName); ok {
				return resolved
			}
		}
	}
	return superName
}

func (vm *VM) resolvedInterfaceName(class Class, interfaceName string) string {
	interfaceName = strings.TrimSpace(interfaceName)
	if interfaceName == "" {
		return ""
	}
	if namespace := strings.TrimSpace(class.Namespace); namespace != "" && strings.Contains(interfaceName, ".") && !hasPrefixFold(interfaceName, strings.ToLower(namespace)+".") {
		if iface, ok := vm.lookupClass(namespace + "." + interfaceName); ok {
			return iface.runtimeName()
		}
	}
	if strings.Contains(interfaceName, ".") {
		if resolved, ok := vm.resolveClassName(interfaceName); ok {
			return resolved
		}
		return interfaceName
	}
	if resolved, ok := vm.resolveLexicalNestedTypeName(class.Name, interfaceName); ok {
		return resolved
	}
	if namespace := strings.TrimSpace(class.Namespace); namespace != "" {
		if iface, ok := vm.lookupClassInNamespace(namespace, interfaceName); ok {
			return iface.runtimeName()
		}
	}
	return interfaceName
}

func (vm *VM) resolvedInterfaceNames(class Class) []string {
	if len(class.Interfaces) == 0 {
		return nil
	}
	out := make([]string, 0, len(class.Interfaces))
	for _, interfaceName := range class.Interfaces {
		if resolved := vm.resolvedInterfaceName(class, interfaceName); resolved != "" {
			out = append(out, resolved)
		}
	}
	return out
}

func (vm *VM) compareTypeSpecificity(left, right string) int {
	if strings.EqualFold(left, right) {
		return 0
	}
	leftToRight := vm.typeAssignableTo(left, right)
	rightToLeft := vm.typeAssignableTo(right, left)
	switch {
	case leftToRight && !rightToLeft:
		return 1
	case rightToLeft && !leftToRight:
		return -1
	case !leftToRight && !rightToLeft:
		return 2
	default:
		return 0
	}
}

func (vm *VM) typeHasShortAncestor(typeName, target string, seen map[string]bool) bool {
	typeName = strings.TrimSpace(systemInterfaceAlias(typeName))
	target = strings.TrimSpace(systemInterfaceAlias(target))
	if typeName == "" || target == "" || seen[typeName] {
		return false
	}
	if resolved, ok := vm.resolveClassName(typeName); ok {
		typeName = resolved
	}
	if vm.assignableShortTypeMatch(typeName, target) {
		return true
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	seen[typeName] = true
	class, ok := vm.lookupClass(typeName)
	if !ok {
		return false
	}
	if superName := vm.resolvedSuperClassName(class); superName != "" && vm.typeHasShortAncestor(superName, target, seen) {
		return true
	}
	for _, iface := range class.Interfaces {
		if vm.typeHasShortAncestor(vm.resolvedInterfaceName(class, iface), target, seen) {
			return true
		}
	}
	return false
}

func namespaceQualifiedTypeEquivalent(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}
	// Apex treats the System namespace as an alias for its built-in types.
	// Keep this explicit so ordinary top-level package namespaces do not
	// collapse into one another during value equality.
	if hasLowerPrefix(left, "system.") {
		left = left[len("System."):]
	}
	if hasLowerPrefix(right, "system.") {
		right = right[len("System."):]
	}
	return strings.EqualFold(stripLeadingTypeNamespace(left), right) ||
		strings.EqualFold(left, stripLeadingTypeNamespace(right))
}

func (vm *VM) namespaceAliasEquivalent(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" || (strings.Contains(left, ".") == strings.Contains(right, ".")) {
		return false
	}
	qualified, short := left, right
	if !strings.Contains(qualified, ".") {
		qualified, short = right, left
	}
	namespace, name, ok := strings.Cut(qualified, ".")
	if !ok || strings.Contains(name, ".") || !strings.EqualFold(name, short) {
		return false
	}
	if callerNS := vm.currentCallerNamespace(); callerNS != "" && strings.EqualFold(namespace, callerNS) {
		return true
	}
	if vm.Org != nil && strings.EqualFold(namespace, strings.TrimSpace(vm.Org.Namespace)) {
		return true
	}
	return false
}

func (vm *VM) namespaceTopLevelMemberAliasEquivalent(left, right string) bool {
	return vm.namespaceTopLevelMemberAliasOneWay(left, right) || vm.namespaceTopLevelMemberAliasOneWay(right, left)
}

func (vm *VM) namespaceTopLevelMemberAliasOneWay(source, target string) bool {
	sourceClass, ok := vm.lookupClass(source)
	if !ok || strings.TrimSpace(sourceClass.Namespace) == "" || !strings.Contains(target, ".") {
		return false
	}
	owner, member, ok := strings.Cut(target, ".")
	if !ok || strings.EqualFold(owner, sourceClass.Namespace) {
		return false
	}
	topLevel, ok := vm.lookupClassInNamespace(sourceClass.Namespace, member)
	if !ok || strings.Contains(topLevel.Name, ".") {
		return false
	}
	return strings.EqualFold(vm.classTypeToken(sourceClass), vm.classTypeToken(topLevel))
}

func stripSObjectNamespacePrefix(typeName string) string {
	if strings.Contains(typeName, ".") {
		typeName = shortTypeName(typeName)
	}
	if !strings.Contains(typeName, "__") {
		return typeName
	}
	if hasSuffixFold(typeName, "__c") ||
		hasSuffixFold(typeName, "__mdt") ||
		hasSuffixFold(typeName, "__e") ||
		hasSuffixFold(typeName, "__x") ||
		hasSuffixFold(typeName, "__share") {
		parts := strings.SplitN(typeName, "__", 2)
		if len(parts) == 2 && strings.Contains(parts[1], "__") {
			return parts[1]
		}
	}
	return typeName
}

func collectionBase(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if strings.HasSuffix(typeName, "[]") && strings.TrimSpace(strings.TrimSuffix(typeName, "[]")) != "" {
		return "List"
	}
	base, ok := genericBaseName(typeName)
	if !ok {
		return ""
	}
	switch {
	case strings.EqualFold(base, "List"):
		return "List"
	case strings.EqualFold(base, "Set"):
		return "Set"
	case strings.EqualFold(base, "Iterator"):
		return "Iterator"
	case strings.EqualFold(base, "Iterable"):
		return "Iterable"
	default:
		return ""
	}
}

func isMapType(typeName string) bool {
	if isRawMapType(typeName) {
		return true
	}
	base, ok := genericBaseName(typeName)
	return ok && strings.EqualFold(base, "Map")
}

func isRawMapType(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	return strings.EqualFold(typeName, "Map")
}

func genericBaseName(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	open := strings.IndexByte(typeName, '<')
	if open < 0 || !strings.HasSuffix(typeName, ">") {
		return "", false
	}
	base := strings.TrimSpace(typeName[:open])
	if rest, ok := stripLeadingSystemNamespace(base); ok {
		base = rest
	}
	return base, true
}

func newExceptionError(typeName, message string) error {
	value := Object(typeName)
	value.Fields["message"] = String(message)
	return &apexThrowError{value: value}
}

func newExceptionErrorWithContext(typeName, message, context string) error {
	value := Object(typeName)
	value.Fields["message"] = String(message)
	if strings.TrimSpace(context) != "" {
		value.Fields["__diagnosticContext"] = String(context)
	}
	return &apexThrowError{value: value}
}

func newNullDereferenceError(context string) error {
	return newExceptionErrorWithContext("NullPointerException", "Attempt to de-reference a null object", context)
}

func listIndexException(index int) error {
	return newExceptionError("System.ListException", fmt.Sprintf("List index out of bounds: %d", index))
}

// Only faults originating in a retained trigger type lose the enqueuer.
// NATIVE types_in_trigger_more/org.tsv queue
func (vm *VM) exceptionFrames(stack []callFrame) []callFrame {
	if vm.currentAsyncKind == "Queueable" && vm.asyncEntryDepth > 0 && vm.asyncEntryDepth < len(stack) && stack[len(stack)-1].triggerType {
		return stack[vm.asyncEntryDepth:]
	}
	return stack
}

func annotateException(value Value, stack []callFrame) Value {
	if value.Kind != ValueObject || !isExceptionType(value.Type) {
		return value
	}
	value.Fields["__thrown"] = Bool(true)
	return annotateExceptionContext(value, stack)
}

func annotateConstructedException(value Value, stack []callFrame) Value {
	if value.Kind != ValueObject || !isExceptionType(value.Type) {
		return value
	}
	return annotateExceptionContext(value, stack)
}

func annotateExceptionContext(value Value, stack []callFrame) Value {
	if len(stack) == 0 {
		return value
	}
	if _, ok := value.Fields["__stackTrace"]; ok {
		return value
	}
	value.Fields["__lineNumber"] = Int(int64(stack[len(stack)-1].Line - stack[len(stack)-1].trimmedLines))
	value.Fields["__stackTrace"] = String(stackTraceString(stack))
	// An exception raised below an anonymous caller carries that caller's
	// line. How many AnonymousBlock frames follow depends on the type.
	if len(stack) >= 2 && stack[len(stack)-1].statement && stack[0].anonymousCallerLine > 0 {
		triggerBoundary := false
		for _, frame := range stack {
			if !frame.triggerType && hasSuffixFold(frame.File, ".trigger") {
				triggerBoundary = true
				break
			}
		}
		if !triggerBoundary {
			caller := stack[0]
			// Matching source APIs 50–68 retain the caller in caught
			// exception traces. The trace formatter selects the frame count.
			value.exceptionAnonymousCallerLine = int32(caller.anonymousCallerLine)
			if exceptionTypeName(value.Type) == "IllegalArgumentException" && !caller.hasAnonymousFaultCapture() {
				// The source-boundary captures observed this exception's
				// own stack separately from its appearances as a cause.
				value.exceptionFlags |= exceptionOwnTraceCaller
			}
		}
	}
	return value
}

func stackTraceString(stack []callFrame) string {
	// Captured top-level null calls and EventBus.publish failures have one
	// anonymous frame. Instruction labels belong only to local diagnostics.
	if len(stack) == 1 && stack[0].statement && (stack[0].Symbol == "expr" || stack[0].Symbol == "declare") {
		stack = append([]callFrame(nil), stack...)
		stack[0].Symbol = "AnonymousBlock"
	}
	return apexStackTraceString(stackFrames(dropActiveEntryFrame(stack)))
}

// dropActiveEntryFrame removes the active method's entry frame when the
// current statement already locates that method. The entry frame is
// bookkeeping, not another invocation. Recursive caller frames stay.
// Owned hierarchy_exception_native rows retain the named helper/caller frames.
func dropActiveEntryFrame(stack []callFrame) []callFrame {
	if n := len(stack); n >= 2 && stack[n-1].statement &&
		stack[n-1].Symbol == stack[n-2].Symbol && stack[n-1].File == stack[n-2].File {
		projected := append([]callFrame(nil), stack[:n-2]...)
		return append(projected, stack[n-1])
	}
	return stack
}

func apexStackTraceString(frames []StackFrame) string {
	lines := make([]string, 0, len(frames))
	for _, frame := range frames {
		// A nested class keeps its own frame above the enclosing trigger.
		// NATIVE clsStack trigger-methods/org.tsv istest
		trigger := !frame.triggerType && hasSuffixFold(frame.File, ".trigger")
		if trigger && !hasPrefixFold(frame.Symbol, "Trigger.") {
			frame.Symbol = "Trigger." + frame.Symbol
		}
		// Owned exception/event rows: the unnamed statement frame of an anonymous null
		// dereference is exposed as AnonymousBlock, not its internal opcode.
		// Keep the structured frame and its diagnostic positions unchanged.
		if frame.File == "" && (frame.Symbol == string(ir.OpExpr) || frame.Symbol == string(ir.OpDeclare)) {
			frame.Symbol = "AnonymousBlock"
		}
		if frame.Line > 0 {
			line := apexStackFrameSymbol(frame.Symbol) + ": line " + strconv.Itoa(frame.Line-frame.trimmedLines)
			line += ", column 1"
			lines = append(lines, line)
			if trigger && !frame.triggerMethod {
				break
			}
			continue
		}
		lines = append(lines, apexStackFrameSymbol(frame.Symbol))
	}
	return strings.Join(lines, "\n")
}

func apexStackFrameSymbol(symbol string) string {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return "AnonymousBlock"
	}
	lower := strings.ToLower(symbol)
	if strings.HasPrefix(lower, "class.") || strings.HasPrefix(lower, "trigger.") || symbol == "AnonymousBlock" {
		return symbol
	}
	if strings.Contains(symbol, ".") {
		return "Class." + symbol
	}
	return symbol
}

func catchTypes(inst ir.Instruction) []string {
	if len(inst.CatchTypes) > 0 {
		return inst.CatchTypes
	}
	return []string{inst.Type}
}

func vmCatchClauses(inst ir.Instruction) []ir.CatchClause {
	if len(inst.Catches) > 0 {
		return inst.Catches
	}
	if len(inst.Catch) == 0 {
		return nil
	}
	return []ir.CatchClause{{Types: catchTypes(inst), Name: inst.Name, Body: inst.Catch, Pos: inst.Pos}}
}

func (vm *VM) exceptionMatchesAny(catchTypes []string, thrown Value) bool {
	for _, catchType := range catchTypes {
		if vm.exceptionMatches(catchType, thrown) {
			return true
		}
	}
	return false
}

func (vm *VM) exceptionMatches(catchType string, thrown Value) bool {
	typeName := exceptionTypeName(thrown.Type)
	if strings.EqualFold(typeName, "AssertException") || strings.EqualFold(typeName, "EventObjectException") ||
		strings.EqualFold(typeName, "FinalException") || strings.EqualFold(typeName, "LimitException") ||
		strings.EqualFold(typeName, "ProcedureException") ||
		(strings.EqualFold(typeName, "UnexpectedException") && thrown.exceptionFlags&exceptionCatchableUnexpected == 0) {
		if class, source := vm.lookupClass(thrown.Type); !source || class.PlatformType {
			return false
		}
	}
	if catchType == "" || strings.EqualFold(exceptionTypeName(catchType), "Exception") || strings.EqualFold(catchType, "Object") {
		return true
	}
	if thrown.Kind == ValueObject {
		// A catch type that resolves to a user-declared class (for example an
		// inner class named like a System exception) is that class alone. A
		// System exception with the same short name must not satisfy it.
		if resolved, ok := vm.catchSourceClass(catchType); ok {
			return vm.sourceCatchMatches(thrown.Type, resolved)
		}
		if vm.typeMatches(thrown.Type, catchType, nil) {
			return true
		}
		return strings.EqualFold(lastTypeSegment(exceptionTypeName(thrown.Type)), lastTypeSegment(exceptionTypeName(catchType)))
	}
	return false
}

func lastTypeSegment(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if i := strings.LastIndex(typeName, "."); i >= 0 {
		return typeName[i+1:]
	}
	return typeName
}

// catchSourceClass resolves a catch type in the current class scope and
// reports its runtime name when it is a user-declared class whose short name
// collides with a System exception type.
func (vm *VM) catchSourceClass(catchType string) (string, bool) {
	if !isBuiltinExceptionType(shortTypeName(catchType)) {
		return "", false
	}
	resolved := vm.resolveTypeNameInClass(vm.currentClass, catchType)
	class, ok := vm.lookupClass(resolved)
	if !ok || class.PlatformType {
		return "", false
	}
	return resolved, true
}

// sourceClassShadowsException reports whether an unqualified exception name
// resolves, from the current class, to a user-declared class.
func (vm *VM) sourceClassShadowsException(name string) bool {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(name)), "system.") {
		return false
	}
	_, ok := vm.catchSourceClass(name)
	return ok
}

func (vm *VM) sourceCatchMatches(thrownType, resolved string) bool {
	// A runtime-generated System exception is never a user-declared class,
	// even when a source class in scope shares its short name.
	if isBuiltinExceptionType(thrownType) && !strings.Contains(strings.TrimPrefix(thrownType, "System."), ".") {
		if class, ok := vm.lookupClass(thrownType); !ok || class.PlatformType {
			return false
		}
	}
	if strings.Contains(resolved, ".") {
		return vm.typeMatches(thrownType, resolved, nil)
	}
	seen := make(map[string]bool)
	for current := thrownType; current != "" && !seen[current]; {
		seen[current] = true
		if strings.EqualFold(current, resolved) {
			return true
		}
		class, ok := vm.lookupClass(current)
		if !ok || class.PlatformType {
			return false
		}
		current = vm.resolvedSuperClassName(class)
	}
	return false
}

func (vm *VM) classNamesReferToSameRuntimeType(left, right string) bool {
	if strings.TrimSpace(left) == "" || strings.TrimSpace(right) == "" {
		return false
	}
	if !strings.EqualFold(shortTypeName(left), shortTypeName(right)) {
		return false
	}
	leftClass, leftOK := vm.lookupClass(left)
	rightClass, rightOK := vm.lookupClass(right)
	if leftOK && rightOK {
		return strings.EqualFold(vm.classTypeToken(leftClass), vm.classTypeToken(rightClass))
	}
	if leftOK {
		return strings.EqualFold(vm.classTypeToken(leftClass), right)
	}
	if rightOK {
		return strings.EqualFold(left, vm.classTypeToken(rightClass))
	}
	return false
}

func platformShortTypeAlias(typeName string) (string, bool) {
	switch strings.TrimSpace(typeName) {
	case "SObjectType":
		return "Schema.SObjectType", true
	case "SObjectField":
		return "Schema.SObjectField", true
	case "FieldSet":
		return "Schema.FieldSet", true
	case "FieldSetMember":
		return "Schema.FieldSetMember", true
	case "DescribeFieldResult":
		return "Schema.DescribeFieldResult", true
	case "DescribeSObjectResult":
		return "Schema.DescribeSObjectResult", true
	case "PicklistEntry":
		return "Schema.PicklistEntry", true
	default:
		return "", false
	}
}

func platformTokenTypeAlias(typeName, target string) bool {
	switch {
	case strings.EqualFold(typeName, "Schema.SObjectType") && strings.EqualFold(target, "SObjectType"):
		return true
	case strings.EqualFold(typeName, "SObjectType") && strings.EqualFold(target, "Schema.SObjectType"):
		return true
	case strings.EqualFold(typeName, "Schema.SObjectField") && strings.EqualFold(target, "SObjectField"):
		return true
	case strings.EqualFold(typeName, "SObjectField") && strings.EqualFold(target, "Schema.SObjectField"):
		return true
	case strings.EqualFold(typeName, "Schema.FieldSet") && strings.EqualFold(target, "FieldSet"):
		return true
	case strings.EqualFold(typeName, "FieldSet") && strings.EqualFold(target, "Schema.FieldSet"):
		return true
	case strings.EqualFold(typeName, "Schema.FieldSetMember") && strings.EqualFold(target, "FieldSetMember"):
		return true
	case strings.EqualFold(typeName, "FieldSetMember") && strings.EqualFold(target, "Schema.FieldSetMember"):
		return true
	case strings.EqualFold(typeName, "Schema.DescribeFieldResult") && strings.EqualFold(target, "DescribeFieldResult"):
		return true
	case strings.EqualFold(typeName, "DescribeFieldResult") && strings.EqualFold(target, "Schema.DescribeFieldResult"):
		return true
	case strings.EqualFold(typeName, "Schema.DescribeSObjectResult") && strings.EqualFold(target, "DescribeSObjectResult"):
		return true
	case strings.EqualFold(typeName, "DescribeSObjectResult") && strings.EqualFold(target, "Schema.DescribeSObjectResult"):
		return true
	case strings.EqualFold(typeName, "Schema.PicklistEntry") && strings.EqualFold(target, "PicklistEntry"):
		return true
	case strings.EqualFold(typeName, "PicklistEntry") && strings.EqualFold(target, "Schema.PicklistEntry"):
		return true
	case strings.EqualFold(typeName, "PageReference") && strings.EqualFold(target, "ApexPages.PageReference"):
		return true
	case strings.EqualFold(typeName, "ApexPages.PageReference") && strings.EqualFold(target, "PageReference"):
		return true
	case platformVersionTypeName(typeName) && platformVersionTypeName(target):
		return true
	default:
		return false
	}
}

func systemInterfaceAlias(typeName string) string {
	switch strings.TrimSpace(typeName) {
	case "System.Callable":
		return "Callable"
	case "System.StubProvider":
		return "StubProvider"
	default:
		return typeName
	}
}

// Id/String List compatibility validates String values without converting them.
func (vm *VM) evalInstanceOfChecked(value Value, target string) (Value, error) {
	// A boxed record list passes the type test even when the cast fails.
	if value.Kind == ValueList {
		record := canonicalRuntimePlatformType(strings.TrimSpace(target))
		if vm.isSObjectLikeType(record) && !strings.EqualFold(record, "AggregateResult") {
			for _, candidate := range instanceOfCollectionTypeCandidates(value) {
				if collectionBase(candidate) != "List" {
					continue
				}
				element, ok := collectionElementType(candidate)
				element = canonicalRuntimePlatformType(element)
				if ok && !strings.EqualFold(element, "AggregateResult") && vm.isSObjectLikeType(element) &&
					(strings.EqualFold(record, "SObject") || strings.EqualFold(element, "SObject") || sObjectTypeNamespaceEquivalent(element, record)) {
					return Bool(true), nil
				}
			}
		}
	}
	if value.Kind == ValueList && collectionBase(target) == "List" {
		to, _ := collectionElementType(target)
		to = canonicalRuntimePlatformType(to)
		// R129: a populated SObject list can be tested against its concrete
		// record type, without narrowing ordinary List<Object> generics.
		if vm.isSObjectLikeType(to) && !strings.EqualFold(to, "SObject") {
			for _, candidate := range instanceOfCollectionTypeCandidates(value) {
				from, _ := collectionElementType(candidate)
				if collectionBase(candidate) == "List" && strings.EqualFold(from, "SObject") && vm.collectionElementsAssignable(target, value) {
					return Bool(true), nil
				}
			}
		}
		if strings.EqualFold(to, "Id") || strings.EqualFold(to, "String") {
			for _, candidate := range instanceOfCollectionTypeCandidates(value) {
				if collectionBase(candidate) != "List" {
					continue
				}
				from, _ := collectionElementType(candidate)
				from = canonicalRuntimePlatformType(from)
				if !strings.EqualFold(from, "Id") && !strings.EqualFold(from, "String") {
					break
				}
				if strings.EqualFold(from, "String") && strings.EqualFold(to, "Id") {
					for _, item := range value.Coll.GetList() {
						if item.Kind == ValueNull {
							continue
						}
						if err := validateApexIDShape(item.Text); err != nil {
							return Null, newExceptionError("System.StringException", "Invalid id: "+item.Text)
						}
					}
				}
				return Bool(true), nil
			}
		}
	}
	return vm.evalInstanceOf(value, target), nil
}

func (vm *VM) evalInstanceOf(value Value, target string) Value {
	target = strings.TrimSpace(target)
	if target == "" {
		return Bool(false)
	}
	if value.Kind == ValueNull {
		if vm.currentMethodUsesLegacyNullInstanceOf() {
			return Bool(true)
		}
		return Bool(false)
	}
	// instanceof_iterable_erasure/org.tsv: the platform Iterable's type
	// argument is erased when lists, sets and implementations are tested
	// through Object. Their stored element types remain unchanged.
	if strings.EqualFold(value.Static, "Object") && (apexversion.Range{Since: 60, Until: 69}).Allows(vm.currentMethod.APIVersion) {
		if base, _, ok := vm.genericInterfaceCastParts(target); ok && base == "iterable" {
			if value.Kind == ValueList || value.Kind == ValueSet {
				return Bool(true)
			}
			if _, found := vm.genericInterfaceClass(value, base, ""); found {
				return Bool(true)
			}
		}
	}
	if strings.EqualFold(target, "Id") && value.Kind == ValueString {
		return Bool(validateApexIDShape(value.Text) == nil)
	}
	if strings.EqualFold(target, "String") && value.Kind == ValueString && strings.EqualFold(value.Type, "Id") {
		return Bool(true)
	}
	if strings.EqualFold(target, "String") && value.Kind == ValueObject && strings.EqualFold(value.Type, "Id") {
		return Bool(true)
	}
	if strings.EqualFold(target, "Datetime") && value.Kind == ValueObject && strings.EqualFold(value.Type, "Date") {
		return Bool(true)
	}
	if value.Kind == ValueObject {
		// The Name behind a lookup with several targets is none of them.
		// NATIVE lookup_parent_types/org.tsv RtTypeTest.ownerQueue, RtOwner.otherUser istest 50.0-68.0
		if value.Fields[jsonSObjectQueryProjectionField].Runtime == "Name" && vm.newRefusals() {
			if _, known := vm.resolveObjectName(target); known && !strings.EqualFold(target, "Name") {
				return Bool(false)
			}
		}
		if matched, handled := vm.schemaRecordValueMatches(value, target); handled {
			return Bool(matched)
		}
		if !value.classInstance && vm.isSObjectLikeType(runtimeObjectType(value)) {
			if class, ok := vm.lookupClass(target); ok && !class.Dependency && sObjectTypeNamespaceEquivalent(runtimeObjectType(value), class.Name) {
				return Bool(false)
			}
		}
		if vm.genericInterfaceInstanceOf(value, target) {
			return Bool(true)
		}
		concreteType := runtimeObjectType(value)
		return Bool(vm.paymentGatewayInterfaceInstanceOf(concreteType, target) ||
			vm.typeMatches(concreteType, target, nil))
	}
	if vm.source37RecordListScalarInstance(value, target) {
		return Bool(true)
	}
	if vm.genericRecordListObservedInstance(value, target) {
		return Bool(true)
	}
	if collectionBase(target) != "" || isMapType(target) {
		// Collection elements do not narrow an erased runtime generic type.
		for _, valueType := range instanceOfCollectionTypeCandidates(value) {
			if matched, handled := vm.collectionDeclaredInstanceOf(valueType, target); handled {
				if matched {
					return Bool(true)
				}
				continue
			}
			if isMapType(target) && isMapType(valueType) {
				if vm.typeAssignableTo(valueType, target) {
					return Bool(true)
				}
				continue
			}
			if vm.typeAssignableTo(valueType, target) {
				return Bool(true)
			}
		}
		return Bool(false)
	}
	if strings.EqualFold(target, "Object") {
		return Bool(true)
	}
	valueType := valueTypeName(value)
	// Double and Decimal P17-P32: boxed numeric arithmetic has both Decimal and Double
	// membership. Preserve the numeric value-kind view here; overload and
	// stub metadata naming can retain the separate Double identity.
	if value.Kind == ValueDecimal {
		valueType = "Decimal"
	}
	if strings.EqualFold(valueType, target) {
		return Bool(true)
	}
	return Bool(numericConversionScore(target, valueType) >= 0)
}

func instanceOfCollectionTypeCandidates(value Value) []string {
	out := make([]string, 0, 4)
	seen := make(map[string]bool)
	for _, candidate := range []string{value.Runtime, value.Static, value.Type, valueTypeName(value)} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		key := strings.ToLower(candidate)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, candidate)
	}
	return out
}

func (vm *VM) collectionDeclaredInstanceOf(valueType, target string) (bool, bool) {
	if isMapType(valueType) || isMapType(target) {
		return vm.mapDeclaredInstanceOf(valueType, target)
	}
	fromBase := collectionBase(valueType)
	toBase := collectionBase(target)
	if fromBase == "" || toBase == "" {
		return false, false
	}
	// Set implements Iterable from API 58 in saved Apex.
	if fromBase == "Set" && toBase == "Iterable" && vm.currentMethod.ClassName != "" && !vm.currentMethod.isTrigger &&
		(apexversion.Range{Since: 50, Until: 58}).Allows(vm.currentMethod.APIVersion) {
		return false, true
	}
	if !strings.EqualFold(fromBase, toBase) &&
		!(strings.EqualFold(toBase, "Iterable") && (strings.EqualFold(fromBase, "List") || strings.EqualFold(fromBase, "Set"))) {
		return false, true
	}
	fromElement, fromOK := collectionElementType(valueType)
	toElement, toOK := collectionElementType(target)
	if !fromOK || !toOK {
		return false, false
	}
	if strings.EqualFold(fromBase, "Set") && strings.EqualFold(toBase, "Set") {
		fromElement = canonicalRuntimePlatformType(fromElement)
		toElement = canonicalRuntimePlatformType(toElement)
		return strings.EqualFold(fromElement, toElement) || platformTokenTypeAlias(fromElement, toElement), true
	}
	if strings.EqualFold(fromBase, "List") && strings.EqualFold(toBase, "List") &&
		strings.EqualFold(canonicalRuntimePlatformType(fromElement), "Decimal") &&
		strings.EqualFold(canonicalRuntimePlatformType(toElement), "Double") {
		return true, true
	}
	return vm.collectionElementInstanceOf(fromElement, toElement), true
}

func (vm *VM) mapDeclaredInstanceOf(valueType, target string) (bool, bool) {
	if !isMapType(valueType) || !isMapType(target) {
		return false, isMapType(valueType) || isMapType(target)
	}
	fromKey, fromValue, fromOK := mapTypeArgs(valueType)
	toKey, toValue, toOK := mapTypeArgs(target)
	if !fromOK || !toOK {
		return false, false
	}
	// A Map whose keys no cast brings together is no instance of the other type.
	if vm.refusedCollection(fromKey, toKey, overload.Key) {
		return false, true
	}
	// NATIVE internal/apextest/testdata/conformance/collection_after_a_cast/org.tsv CstTypesT.run istest 50.0, 62.0, 67.0, 68.0
	wider := canonicalApexScalarType(fromValue) == "Integer" && canonicalApexScalarType(toValue) == "Long"
	return vm.collectionElementInstanceOf(fromKey, toKey) && (wider || vm.collectionElementInstanceOf(fromValue, toValue)), true
}

func (vm *VM) collectionElementInstanceOf(from, to string) bool {
	if matched, handled := vm.schemaRecordTypesMatch(from, to); handled {
		return matched
	}
	from = canonicalRuntimePlatformType(from)
	to = canonicalRuntimePlatformType(to)
	if strings.EqualFold(to, "Object") || strings.EqualFold(from, to) {
		return true
	}
	if strings.EqualFold(to, "SObject") && vm.isSObjectLikeType(from) {
		return true
	}
	if vm.isSObjectLikeType(from) && vm.isSObjectLikeType(to) && sObjectTypeNamespaceEquivalent(from, to) {
		return true
	}
	return vm.typeMatches(from, to, nil)
}

func (vm *VM) currentMethodUsesLegacyNullInstanceOf() bool {
	if vm == nil {
		return false
	}
	return apexversion.Before(vm.currentMethod.APIVersion, 32)
}

func builtinExceptionParent(typeName string) string {
	typeName = exceptionTypeName(typeName)
	if parent, ok := builtinExceptionParents[typeName]; ok {
		return parent
	}
	if strings.HasSuffix(typeName, "Exception") {
		return "Exception"
	}
	return ""
}

func isBuiltinExceptionType(typeName string) bool {
	typeName = exceptionTypeName(typeName)
	if len(typeName) <= len(asciiLowerBuffer{}) && isASCII(typeName) {
		// Every known name is ASCII, so EqualFold reduces to ASCII case folding.
		// The map index on a converted stack buffer does not allocate.
		var buf asciiLowerBuffer
		return builtinExceptionLowerNames[string(asciiLowerInto(buf[:0], typeName))]
	}
	for known := range builtinExceptionParents {
		if strings.EqualFold(typeName, known) {
			return true
		}
	}
	return false
}

var builtinExceptionLowerNames = func() map[string]bool {
	names := make(map[string]bool, len(builtinExceptionParents))
	for known := range builtinExceptionParents {
		names[asciiLower(known)] = true
	}
	return names
}()

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

type asciiLowerBuffer [96]byte

// asciiLowerInto appends s with ASCII letters lowercased; callers check isASCII.
func asciiLowerInto(dst []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

func asciiLower(s string) string {
	return string(asciiLowerInto(make([]byte, 0, len(s)), s))
}

var builtinExceptionParents = func() map[string]string {
	parents := typesys.StandardExceptionParents()
	// Preserve legacy runtime error identities independently of the System
	// declarations accepted by source analysis.
	parents["IllegalStateException"] = "Exception"
	parents["PatternSyntaxException"] = "IllegalArgumentException"
	return parents
}()

func exceptionQualifiedTypeName(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if !strings.Contains(typeName, ".") && isBuiltinExceptionType(typeName) {
		return "System." + typeName
	}
	return triggerDisplayName(typeName)
}

func (vm *VM) exceptionTypeDisplayName(typeName string) string {
	if class, ok := vm.lookupClass(typeName); ok && !class.PlatformType {
		return triggerDisplayName(vm.classTypeToken(class))
	}
	return vm.exceptionQualifiedTypeName(typeName)
}

func (vm *VM) exceptionQualifiedTypeName(typeName string) string {
	qualified := exceptionQualifiedTypeName(typeName)
	if class, ok := vm.lookupClass(typeName); ok && strings.TrimSpace(class.Namespace) != "" {
		prefix := class.Namespace + "."
		if !hasPrefixFold(qualified, prefix) {
			return prefix + qualified
		}
	}
	return qualified
}

func (vm *VM) exceptionToString(value Value) string {
	text := exceptionToString(value)
	if class, ok := vm.lookupClass(value.Type); ok && !class.PlatformType && class.Namespace == "" {
		if at := strings.LastIndex(class.Name, "."); at >= 0 && strings.HasPrefix(text, class.Name+":") {
			return class.Name[at+1:] + text[len(class.Name):]
		}
	}
	return text
}

func exceptionToString(value Value) string {
	typeName := exceptionTypeName(value.Type)
	if typeName == "" {
		typeName = "Exception"
	}
	// E-F01-3/4/5: an unthrown IllegalArgumentException(String) has the
	// empty-field display in direct, scalar and list conversions. Other
	// constructors, thrown faults and builtin exception types are uncaptured.
	if typeName == "IllegalArgumentException" && value.exceptionFlags&exceptionMessageConstructor != 0 &&
		!value.Fields["__thrown"].Bool && !value.Fields["__messageSet"].Bool {
		if message := value.Fields["message"]; message.Kind == ValueString && message.Text != "" {
			return typeName + ":[]: " + message.Text
		}
	}
	// R204/X001-X006/X014-X015: custom exceptions expose declared fields
	// and the effective message, without a synthetic System namespace.
	if !isBuiltinExceptionType(typeName) && !generatedPlatformTypeName(typeName) {
		message := "Script-thrown exception"
		if raw, ok := value.Fields["message"]; ok {
			message = raw.String()
		}
		fields := make([]string, 0, len(value.Fields))
		for name := range value.Fields {
			if name != "message" && !strings.HasPrefix(name, "__") {
				fields = append(fields, name)
			}
		}
		// A declared field named message is kept apart from the exception's text.
		// The field of the class itself comes before that of a parent.
		var own, ownName string
		for slot := range value.Fields {
			if !isInheritedInstanceFieldStorage(slot) {
				continue
			}
			name := slot[strings.LastIndexByte(slot, ':')+1:]
			if !strings.EqualFold(name, "message") {
				continue
			}
			if slot == ownFieldSlot(value.Type, name) {
				own, ownName = slot, name
				break
			}
			if own == "" || slot < own {
				own, ownName = slot, name
			}
		}
		if own != "" {
			fields = append(fields, ownName)
		}
		sort.Strings(fields)
		parts := make([]string, 0, len(fields))
		for _, name := range fields {
			slot := name
			if own != "" && name == ownName {
				slot = own
			}
			parts = append(parts, name+"="+valueStringWithSeen(value.Fields[slot], map[uint64]bool{value.Ref: true}))
		}
		return triggerDisplayName(typeName) + ":[" + strings.Join(parts, ", ") + "]: " + message
	}
	message := ""
	if raw, ok := value.Fields["message"]; ok && raw.Kind == ValueString && !auraHandledExceptionUsesDefaultMessage(value) {
		message = raw.Text
	}
	if message == "" && isBuiltinExceptionType(typeName) {
		message = "Script-thrown exception"
	}
	prefix := "System." + typeName
	if message == "" {
		return prefix
	}
	return prefix + ": " + message
}

func typeValueName(value Value) string {
	if raw, ok := value.Fields["value"]; ok && raw.Kind == ValueString {
		return raw.Text
	}
	return value.Text
}

func generatedPlatformConstructorUnsupported(typeName string) bool {
	if !generatedPlatformTypeName(typeName) {
		return false
	}
	typeName = strings.TrimSpace(typeName)
	for _, candidate := range generatedPlatformUnsupportedConstructors {
		if strings.EqualFold(typeName, candidate) {
			return true
		}
	}
	return false
}

var generatedPlatformUnsupportedConstructors = []string{
	"FeatureManagement",
	"System.FeatureManagement",
	"ChildRelationship",
	"Schema.ChildRelationship",
	"DescribeColorResult",
	"Schema.DescribeColorResult",
	"DescribeDataCategoryGroupResult",
	"Schema.DescribeDataCategoryGroupResult",
	"DescribeDataCategoryGroupStructureResult",
	"Schema.DescribeDataCategoryGroupStructureResult",
	"DescribeFieldResult",
	"Schema.DescribeFieldResult",
	"DescribeIconResult",
	"Schema.DescribeIconResult",
	"DescribeSObjectResult",
	"Schema.DescribeSObjectResult",
	"DescribeTabResult",
	"Schema.DescribeTabResult",
	"DescribeTabSetResult",
	"Schema.DescribeTabSetResult",
	"FieldSet",
	"Schema.FieldSet",
	"FieldSetMember",
	"Schema.FieldSetMember",
	"FilteredLookupInfo",
	"Schema.FilteredLookupInfo",
	"PicklistEntry",
	"Schema.PicklistEntry",
	"RecordTypeInfo",
	"Schema.RecordTypeInfo",
	"SObjectField",
	"Schema.SObjectField",
	"SObjectType",
	"Schema.SObjectType",
}

var apexPagesSeverityNames = []string{"FATAL", "ERROR", "WARNING", "INFO", "CONFIRM"}

var metadataDeployStatusNames = []string{"Pending", "InProgress", "Succeeded", "SucceededPartial", "Failed", "Canceling", "Canceled"}

// Declaration order determines both values() and ordinal().
var metadataMetadataTypeNames = []string{"OmniInteractionAccessConfig", "CustomMetadata", "Layout"}

func isLoggingLevelName(level string) bool {
	_, ok := canonicalLoggingLevelName(level)
	return ok
}

func canonicalLoggingLevelName(level string) (string, bool) {
	for _, name := range loggingLevelNames {
		if strings.EqualFold(level, name) {
			return name, true
		}
	}
	return "", false
}

func isLoggingLevelValue(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	typeName := value.Type
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	if !strings.EqualFold(typeName, "LoggingLevel") {
		return false
	}
	return isLoggingLevelName(value.Text)
}
