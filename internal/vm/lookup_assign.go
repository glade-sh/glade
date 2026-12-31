package vm

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

func (vm *VM) lookup(name string) (Value, error) {
	return vm.lookupName(name, false)
}

// In instance code, a dotted method receiver can start at an inherited
// field even when the same path as a plain read starts at a type.
func (vm *VM) lookupName(name string, call bool) (Value, error) {
	if vm.missingTriggerFrame(name) {
		return Null, newNullDereferenceError("while reading " + name)
	}
	if vm.activeTrigger != nil {
		if vm.currentMethod.isTrigger && vm.dynamicSOQLBindRoute == "" {
			if strings.EqualFold(name, "this") {
				return vm.triggerReceiver(), nil
			}
			if field, ok := vm.qualifiedTriggerVariable(name); ok {
				for hidden, value := range vm.triggerHidden.values {
					if strings.EqualFold(field, hidden) {
						value.Static = vm.triggerHidden.types[hidden]
						return value, nil
					}
				}
				name = field
			}
		}
		if v, ok, err := vm.triggerAccessor(name, "get", nil); ok {
			return v, err
		}
	}
	if strings.EqualFold(name, "this") {
		if value, ok := vm.Globals["this"]; ok {
			return vm.thisReceiver(value), nil
		}
	}
	if value, ok := vm.Globals[name]; ok {
		// Alias updates can carry another reference's declared view. The
		// local binding remains authoritative for overload applicability.
		if declaredType := vm.VarTypes[name]; declaredType != "" {
			value.Static = vm.resolveTypeNameInClass(vm.currentClass, declaredType)
		}
		if value.Kind == ValueNull && value.Type == "" {
			value.Type = vm.VarTypes[name]
		}
		return value, nil
	}
	if value, ok := vm.lookupTriggerGlobal(name); ok {
		return value, nil
	}
	if actual, ok := vm.lookupGlobalName(name); ok {
		value := vm.Globals[actual]
		if declaredType := vm.VarTypes[actual]; declaredType != "" {
			value.Static = vm.resolveTypeNameInClass(vm.currentClass, declaredType)
		}
		if value.Kind == ValueNull && value.Type == "" {
			value.Type = vm.VarTypes[actual]
		}
		return value, nil
	}
	if frame, types, actual, ok := vm.outerLocal(name); ok {
		value := frame[actual]
		if declaredType := types[actual]; declaredType != "" {
			value.Static = declaredType
		}
		return value, nil
	}
	if value, ok, err := vm.lookupRestContextField(name); ok || err != nil {
		return value, err
	}
	if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
		if value, ok := builtinEnumStaticValue(className, memberName); ok {
			// NATIVE async_callback_heap/org.tsv:893-894,904-908.
			if vm.heapMaySample && isAccessLevelValue(value) && vm.samplesAccessLevelConstants() {
				if !vm.testExecutionEntry.heapLibraries["accesslevel"] {
					vm.sampleLoad("accesslevel")
					vm.testExecutionEntry.heapSampleAccess = true
				}
			}
			vm.noteEnumConstant(value)
			return value, nil
		}
	}
	if value, ok := metadataDeployStatusStaticValue(name); ok {
		return value, nil
	}
	if value, ok := metadataMetadataTypeStaticValue(name); ok {
		return value, nil
	}
	if value, ok := schemaSOAPTypeStaticValue(name); ok {
		return value, nil
	}
	if value, ok := schemaDisplayTypeStaticValue(name); ok {
		return value, nil
	}
	if labelName, ok := vm.systemLabelLookupName(name); ok {
		if value, ok := vm.lookupLabel(labelName); ok {
			return value, nil
		}
	}
	if strings.HasPrefix(name, "JSONToken.") {
		tokenName := strings.TrimPrefix(name, "JSONToken.")
		for _, jsonTokenName := range jsonTokenNames {
			if tokenName == jsonTokenName {
				return jsonTokenValue(tokenName), nil
			}
		}
	}
	if value, ok := apexPagesSeverityStaticValue(name); ok {
		return value, nil
	}
	if hasSuffixFold(name, ".class") {
		className := name[:len(name)-len(".class")]
		if exceptionName := exceptionTypeName(className); isBuiltinExceptionType(exceptionName) && !vm.sourceClassShadowsException(className) {
			return vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: "System." + exceptionName}, "System."+exceptionName), nil
		}
		if resolved, ok := vm.resolveClassName(className); ok {
			if class, ok := vm.lookupClass(resolved); ok {
				key := vm.classTypeToken(class)
				token := vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: triggerDisplayName(key)}, key)
				if methodHasModifier(class.Modifiers, TriggerTypeModifier) {
					token.lexicalClassLiteral = true
				}
				return vm.lexicalClassLiteralToken(className, token), nil
			}
			return vm.lexicalClassLiteralToken(className, vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: resolved}, resolved)), nil
		}
		if value, handled, err := vm.enclosingClassLiteral(className); handled || err != nil {
			return value, err
		}
		if strings.EqualFold(className, "UserInfo") {
			return vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: "System.UserInfo"}, "System.UserInfo"), nil
		}
		// Salesforce exposes an unresolved Flow.Interview.<name> class literal
		// as the Flow.Interview base type. This lets callers distinguish a
		// missing flow from a non-flow type through Type.getName().
		if strings.HasPrefix(strings.ToLower(className), "flow.interview.") {
			return vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: "Flow.Interview"}, "Flow.Interview"), nil
		}
		return vm.lexicalClassLiteralToken(className, vm.markReflectionTypeToken(Value{Kind: ValueObject, Type: "Type", Text: className}, className)), nil
	}
	parts := strings.Split(name, ".")
	if root, ok, err := vm.triggerPathRoot(parts); ok {
		if err != nil {
			return Null, err
		}
		return vm.lookupPath(root, parts[2:])
	}
	// A qualified Schema object member is normally a field token, even when a
	// generated platform type exposes a same-named static member for the object
	// segment. SObjectType is the one object-level member and must win before
	// the custom-object field synthesizer can mistake it for a field token.
	if len(parts) == 3 && strings.EqualFold(parts[0], "Schema") {
		if token, ok := vm.sObjectTypeFieldToken(parts); ok {
			return token, nil
		}
		if token, ok := vm.lookupSObjectTypeToken(parts); ok {
			return token, nil
		}
		// A loaded schema field wins over the SObjectType describe shorthand.
		// For example, Schema.Account.Name is a Schema.SObjectField token even
		// though Name is also the describe result's object-name property.
		if token, ok := vm.lookupDeclaredSchemaObjectFieldToken(parts); ok {
			return token, nil
		}
		// `Schema.<Object>.<member>` can address either a field token or a
		// describe property. Resolve it through the object type first so
		// properties such as `label` and `fields` retain their object-level
		// meaning instead of being synthesized as custom fields.
		if objectType, ok := vm.lookupSObjectTypeToken(parts[:2]); ok {
			if value, err := vm.lookupPath(objectType, []string{parts[2]}); err != nil {
				return Null, err
			} else if value.Kind != ValueNull {
				return value, nil
			}
		}
		if token, ok := vm.lookupSObjectFieldToken(parts); ok {
			return token, nil
		}
	}
	if len(parts) > 1 {
		if strings.EqualFold(parts[0], "super") {
			if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
				if value, found, err := vm.readSuperField(this, parts[1]); found {
					if err != nil {
						return Null, err
					}
					return vm.lookupPath(value, parts[2:])
				}
				return vm.lookupPath(this, parts[1:])
			}
		}
		if strings.EqualFold(parts[0], "this") {
			if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
				return vm.lookupThisPath(this, parts[1:])
			}
		}
		if vm.activeTrigger != nil {
			if root, ok, err := vm.triggerAccessor(parts[0], "get", nil); ok {
				if err != nil {
					return Null, err
				}
				return vm.lookupPath(root, parts[1:])
			}
		}
		if root, ok := vm.Globals[parts[0]]; ok {
			return vm.lookupPath(fieldReceiver(root, vm.VarTypes[parts[0]]), parts[1:])
		}
		if actual, ok := vm.lookupGlobalName(parts[0]); ok {
			return vm.lookupPath(fieldReceiver(vm.Globals[actual], vm.VarTypes[actual]), parts[1:])
		}
		if frame, types, actual, ok := vm.outerLocal(parts[0]); ok {
			return vm.lookupPath(fieldReceiver(frame[actual], types[actual]), parts[1:])
		}
		if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
			if class, ok := vm.lookupClass(className); ok && len(class.EnumValues) > 0 {
				for _, enumValue := range class.EnumValues {
					if strings.EqualFold(enumValue, memberName) {
						vm.rememberHeapEnumClass(class)
						return Value{Kind: ValueObject, Type: class.Name, Text: enumValue}, nil
					}
				}
			}
		}
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.hidesInstanceField(vm.currentClass, parts[0]) && !vm.readsClassStatic(this, parts) {
			if root, field, owner, ok := vm.lookupNestedInstanceFieldRoot(this, parts); ok {
				if err := vm.checkFieldAccess(owner, field.Access, field.Name, field.Modifiers); err != nil {
					return Null, err
				}
				if field.Getter != nil {
					value, err := vm.callGetter(owner, field, this)
					if err != nil {
						return Null, err
					}
					root = value
				}
				if len(parts) == 2 {
					return root, nil
				}
				return vm.lookupPath(root, parts[2:])
			}
			if root, field, owner, ok := vm.lookupThisFieldRoot(this, parts[0]); ok {
				if err := vm.checkFieldAccess(owner, field.Access, field.Name, field.Modifiers); err != nil {
					return Null, err
				}
				if field.Getter != nil && !(!field.HasSetter && root.Kind != ValueNull) {
					value, err := vm.callGetter(owner, field, this)
					if err != nil {
						return Null, err
					}
					root = value
				}
				return vm.lookupPath(root, parts[1:])
			}
		}
		if vm.currentClass != "" {
			if field, owner, ok := vm.staticPathRootFor(parts, call); ok {
				if err := vm.checkFieldAccess(owner, field.Access, parts[0], field.Modifiers); err != nil {
					return Null, err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return Null, err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, parts[0], vm.currentMethod.Dependency)
				root := field.Value
				if field.Getter != nil {
					var err error
					root, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return Null, err
					}
				}
				return vm.lookupPath(root, parts[1:])
			}
		}
		// Locals, instance fields, and static fields retain their ordinary
		// precedence over the qualified sharing-reason token surface.
		if token, ok := vm.lookupSObjectSharingReasonToken(parts); ok {
			return token, nil
		}
		if token, ok := vm.sObjectTypeFieldToken(parts); ok {
			return token, nil
		}
		if token, ok := vm.lookupSObjectTypeToken(parts); ok {
			return token, nil
		}
		// A field directly after <Object>.SObjectType is a field token,
		// even when its name is also an object-describe property. Keep the
		// captured SObjectType-field collision and reserved holders intact.
		if len(parts) == 3 && strings.EqualFold(parts[1], "SObjectType") && !strings.EqualFold(parts[2], "fields") && !strings.EqualFold(parts[2], "fieldSets") {
			if _, fieldCollision := vm.sObjectTypeFieldToken(parts[:2]); !fieldCollision {
				if objectName, definition, ok := vm.describeObjectDefinition(parts[0]); ok {
					namespace := ""
					if vm.Org != nil {
						namespace = vm.Org.Namespace
					}
					if field, found := vm.resolveDeclaredSObjectTokenField(objectName, definition, namespace, parts[2]); found {
						return vm.sObjectFieldTokenFromField(objectName, field), nil
					}
				}
			}
		}
		if len(parts) > 2 {
			if token, ok := vm.lookupSObjectTypeToken(parts[:2]); ok {
				return vm.lookupPath(token, parts[2:])
			}
		}
		if len(parts) > 3 {
			if token, ok := vm.lookupSObjectTypeToken(parts[:3]); ok {
				return vm.lookupPath(token, parts[3:])
			}
		}
		if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
			if generatedPlatformTypeName(className) {
				if value, ok := builtinStaticField(className, memberName); ok {
					vm.noteEnumConstant(value)
					return value, nil
				}
			}
			preferDependency := vm.classMemberReferenceUsesExplicitNamespace(name, className)
			if field, owner, ok := vm.lookupStaticFieldForReceiver(className, memberName, preferDependency); ok {
				if err := vm.checkFieldAccess(owner, field.Access, memberName, field.Modifiers); err != nil {
					return Null, err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return Null, err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, memberName, preferDependency)
				if field.Getter != nil {
					return vm.callGetter(owner, field, Null)
				}
				return field.Value, nil
			}
		}
		if token, ok := vm.lookupSObjectFieldToken(parts); ok {
			return token, nil
		}
		if len(parts) == 2 || len(parts) == 3 && strings.EqualFold(parts[0], "System") {
			pageParts := parts
			if len(pageParts) == 3 {
				pageParts = pageParts[1:]
			}
			if strings.EqualFold(pageParts[0], "Page") {
				pageName := pageParts[1]
				if vm.pageReferences != nil {
					// A namespaced package's Apex source refers to its own
					// Visualforce pages without the namespace prefix, while the
					// resulting PageReference URL includes it. Prefer the
					// namespace-qualified registration for that execution context.
					if !strings.Contains(pageName, "__") {
						if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
							if registered, ok := vm.pageReferences[strings.ToLower(namespace+"__"+pageName)]; ok {
								pageName = registered
							}
						}
					}
					registered, ok := vm.pageReferences[strings.ToLower(pageName)]
					if !ok {
						return Null, fmt.Errorf("unknown Visualforce page Page.%s", pageName)
					}
					pageName = registered
					// document loading R004 at API 62/67 observes lowercase URLs for
					// registered, unqualified pages.
					if !strings.Contains(pageName, "__") {
						pageName = strings.ToLower(pageName)
					}
				} else if !strings.Contains(pageName, "__") {
					// No registry means the project declares no page sources to
					// validate, not that native would keep the spelling: a page
					// token's URL is lowercase for every unqualified page
					// (qualified_page_reference, case159_community_page).
					pageName = strings.ToLower(pageName)
				}
				return vm.rememberHeapPageReference(newPageTokenReference("/apex/" + pageName)), nil
			}
		}
		if len(parts) == 2 {
			if value, ok := builtinStaticField(parts[0], parts[1]); ok {
				if isDatabaseAccessLevelValue(value) {
					vm.loadHeapLibrary("accesslevel")
				}
				vm.noteEnumConstant(value)
				return value, nil
			}
		}
		// System.AccessLevel.X is the same object as AccessLevel.X (org capture
		// queueable_accesslevel_identity), not a default platform value.
		if len(parts) == 3 && strings.EqualFold(parts[0], "System") && strings.EqualFold(parts[1], "AccessLevel") {
			if value, ok := builtinEnumStaticValue(parts[0]+"."+parts[1], parts[2]); ok {
				vm.loadHeapLibrary("accesslevel")
				return value, nil
			}
		}
		if len(parts) > 2 {
			preferDependency := vm.currentMethod.Dependency || vm.classMemberReferenceUsesExplicitNamespace(strings.Join(parts[:2], "."), parts[0])
			if field, owner, ok := vm.lookupStaticFieldForReceiver(parts[0], parts[1], preferDependency); ok {
				if err := vm.checkFieldAccess(owner, field.Access, parts[1], field.Modifiers); err != nil {
					return Null, err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return Null, err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, parts[1], preferDependency)
				root := field.Value
				if field.Getter != nil {
					var err error
					root, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return Null, err
					}
				}
				return vm.lookupPath(root, parts[2:])
			}
		}
		if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
			if value, ok := builtinStaticField(className, memberName); ok {
				vm.noteEnumConstant(value)
				return value, nil
			}
			if value, ok := vm.generatedPlatformStaticFieldValue(className, memberName); ok {
				return value, nil
			}
			if class, ok := vm.lookupClass(className); ok {
				for _, enumValue := range class.EnumValues {
					if strings.EqualFold(enumValue, memberName) {
						vm.rememberHeapEnumClass(class)
						return Value{Kind: ValueObject, Type: class.Name, Text: enumValue}, nil
					}
				}
			}
			if !strings.Contains(className, ".") {
				suffix := "." + className
				for _, key := range vm.enumSuffixClassCandidates(className) {
					class, ok := vm.classEntry(key)
					if !ok || !strings.HasSuffix(class.Name, suffix) || len(class.EnumValues) == 0 {
						continue
					}
					if err := vm.ensureClassInitialized(class.Name); err != nil {
						return Null, err
					}
					for _, enumValue := range class.EnumValues {
						if strings.EqualFold(enumValue, memberName) {
							vm.rememberHeapEnumClass(class)
							return Value{Kind: ValueObject, Type: class.Name, Text: enumValue}, nil
						}
					}
				}
			}
			if dot := strings.IndexByte(memberName, '.'); dot > 0 {
				nestedEnumName := className + "." + memberName[:dot]
				nestedMemberName := memberName[dot+1:]
				nestedCandidates := []string{nestedEnumName, memberName[:dot]}
				for _, candidate := range nestedCandidates {
					if class, ok := vm.lookupClass(candidate); ok {
						if err := vm.ensureClassInitialized(class.Name); err != nil {
							return Null, err
						}
						for _, enumValue := range class.EnumValues {
							if strings.EqualFold(enumValue, nestedMemberName) {
								vm.rememberHeapEnumClass(class)
								return Value{Kind: ValueObject, Type: class.Name, Text: enumValue}, nil
							}
						}
					}
				}
			}
		}
	}
	if len(parts) > 2 {
		for split := len(parts) - 2; split >= 1; split-- {
			className := strings.Join(parts[:split], ".")
			fieldName := parts[split]
			preferDependency := vm.currentMethod.Dependency || vm.classMemberReferenceUsesExplicitNamespace(strings.Join(parts[:split+1], "."), className)
			field, owner, ok := vm.lookupStaticFieldForReceiver(className, fieldName, preferDependency)
			if !ok {
				continue
			}
			if err := vm.checkFieldAccess(owner, field.Access, fieldName, field.Modifiers); err != nil {
				return Null, err
			}
			if err := vm.ensureClassInitialized(owner); err != nil {
				return Null, err
			}
			field, _, _ = vm.lookupStaticFieldForReceiver(owner, fieldName, preferDependency)
			root := field.Value
			if field.Getter != nil {
				var err error
				root, err = vm.callGetter(owner, field, Null)
				if err != nil {
					return Null, err
				}
			}
			return vm.lookupPath(root, parts[split+1:])
		}
	}
	if len(parts) > 1 {
		if value, ok := managedNestedEnumLiteralValue(parts); ok {
			return value, nil
		}
	}
	if len(parts) == 3 {
		if token, ok := vm.lookupSObjectFieldToken(parts); ok {
			return token, nil
		}
	}
	if len(parts) == 3 && apexIdentifierStartsUpper(parts[0]) && apexIdentifierStartsUpper(parts[1]) && apexIdentifierStartsUpper(parts[2]) {
		return Value{Kind: ValueObject, Type: parts[0] + "." + parts[1], Text: parts[2]}, nil
	}
	if value, ok, err := vm.lookupCurrentClassStaticField(name); ok || err != nil {
		return value, err
	}
	if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.bindsToEnclosingStatic(name) {
		if value, ok := selectorBindParamValue(this, name); ok {
			return value, nil
		}
		if key, value, field, owner, ok := vm.lookupDeclaredThisFieldValue(this, name); ok && isLexicalInstanceFieldStorage(key) {
			if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
				return Null, err
			}
			return value, nil
		}
		if actualName, value, ok := objectFieldValue(this, name); ok {
			if field, owner, ok := vm.lookupPathField(vm.thisReceiver(this), actualName); ok {
				if err := vm.checkFieldAccess(owner, field.Access, actualName, field.Modifiers); err != nil {
					return Null, err
				}
				if field.Getter != nil {
					if vm.isCurrentGetter(field.Getter) {
						_, value, _ = objectFieldValue(this, sourcePropertyStorageName(field, actualName))
						return vm.currentGetterStoredValue(owner, field, value), nil
					}
					return vm.callGetter(owner, field, this)
				}
				if storageName := vm.instanceFieldStorageName(runtimeObjectType(this), owner, field); isInheritedInstanceFieldStorage(storageName) || (plainInstanceField(field) && storageName != field.Name) || sourcePropertyStorageName(field, field.Name) != field.Name {
					_, value, _ = vm.instanceFieldValue(this, owner, field)
				}
			}
			return value, nil
		}
		if field, owner, ok := vm.lookupPathField(vm.thisReceiver(this), name); ok {
			if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
				return Null, err
			}
			if field.Getter != nil {
				if vm.isCurrentGetter(field.Getter) {
					_, value, _ := vm.instanceFieldValue(this, owner, field)
					return vm.currentGetterStoredValue(owner, field, value), nil
				}
				return vm.callGetter(owner, field, this)
			}
			if storageName := vm.instanceFieldStorageName(runtimeObjectType(this), owner, field); isInheritedInstanceFieldStorage(storageName) || (plainInstanceField(field) && storageName != field.Name) || sourcePropertyStorageName(field, field.Name) != field.Name {
				_, value, _ := vm.instanceFieldValue(this, owner, field)
				return value, nil
			}
			return defaultValue(field.Type, field.InitialValue), nil
		}
	}
	for _, contextClass := range vm.lookupContextClasses() {
		if field, owner, ok := vm.lookupStaticFieldForReceiver(contextClass, name, vm.currentMethod.Dependency); ok {
			if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
				return Null, err
			}
			if err := vm.ensureClassInitialized(owner); err != nil {
				return Null, err
			}
			field, _, _ = vm.lookupStaticFieldForReceiver(owner, name, vm.currentMethod.Dependency)
			if field.Getter != nil {
				return vm.callGetter(owner, field, Null)
			}
			return field.Value, nil
		}
	}
	return Null, fmt.Errorf("unknown variable %q", name)
}

func (vm *VM) lookupCurrentClassStaticField(name string) (Value, bool, error) {
	if vm.currentClass == "" {
		return Null, false, nil
	}
	class, ok := vm.lookupClass(vm.currentClass)
	if !ok {
		return Null, false, nil
	}
	directField, ok := vm.lookupClassStaticField(&class, name, vm.currentMethod.Dependency)
	if !ok {
		return Null, false, nil
	}
	owner := class.runtimeName()
	if err := vm.checkFieldAccess(owner, directField.Access, name, directField.Modifiers); err != nil {
		return Null, true, err
	}
	if err := vm.ensureClassInitialized(owner); err != nil {
		return Null, true, err
	}
	field, _, found := vm.lookupStaticFieldForReceiver(owner, name, vm.currentMethod.Dependency)
	if !found {
		field = directField
		if field.Value.Kind == "" {
			field.Value = defaultValue(field.Type, field.InitialValue)
		}
	}
	if field.Getter != nil {
		value, err := vm.callGetter(owner, field, Null)
		return value, true, err
	}
	return field.Value, true, nil
}

func managedNestedEnumLiteralValue(parts []string) (Value, bool) {
	if len(parts) < 3 {
		return Null, false
	}
	literal := strings.TrimSpace(parts[len(parts)-1])
	if literal == "" || !apexIdentifierStartsUpper(literal) || strings.ToUpper(literal) != literal {
		return Null, false
	}
	typeName := strings.Join(parts[:len(parts)-1], ".")
	if !looksManagedQualifiedType(strings.Join(parts[:2], ".")) {
		return Null, false
	}
	return Value{Kind: ValueObject, Type: typeName, Text: literal}, true
}

func (vm *VM) lookupContextClasses() []string {
	candidates := make([]string, 0, 6)
	appendUnique := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		for _, existing := range candidates {
			if strings.EqualFold(existing, name) {
				return
			}
		}
		candidates = append(candidates, name)
	}
	appendContext := func(name string) {
		if ns := strings.TrimSpace(vm.currentNamespace); ns != "" && !strings.Contains(name, ".") {
			appendUnique(ns + "." + name)
		}
		appendUnique(name)
	}
	appendContext(vm.currentClass)
	appendContext(vm.currentMethod.ClassName)
	return candidates
}

func (vm *VM) classMemberReferenceUsesExplicitNamespace(name, className string) bool {
	parts := strings.Split(name, ".")
	if len(parts) < 3 {
		return false
	}
	classParts := strings.Split(className, ".")
	if len(classParts) > 1 && strings.EqualFold(parts[0], classParts[0]) {
		return true
	}
	namespace := vm.classNamespace(className)
	return namespace != "" && strings.EqualFold(parts[0], namespace)
}

func systemLabelName(name string) (string, bool) {
	if root, _, _ := strings.Cut(name, "."); !strings.EqualFold(root, "Label") && !strings.EqualFold(root, "System") {
		return "", false
	}
	parts := strings.Split(name, ".")
	if len(parts) == 2 && strings.EqualFold(parts[0], "Label") {
		return "Label." + parts[1], true
	}
	if len(parts) == 3 && strings.EqualFold(parts[0], "Label") {
		return "Label." + parts[1] + "." + parts[2], true
	}
	if len(parts) == 3 && strings.EqualFold(parts[0], "System") && strings.EqualFold(parts[1], "Label") {
		return "Label." + parts[2], true
	}
	if len(parts) == 4 && strings.EqualFold(parts[0], "System") && strings.EqualFold(parts[1], "Label") {
		return "Label." + parts[2] + "." + parts[3], true
	}
	return "", false
}

func (vm *VM) systemLabelLookupName(name string) (string, bool) {
	if labelName, ok := systemLabelName(name); ok {
		return labelName, true
	}
	namespace := strings.TrimSpace(vm.currentNamespace)
	if len(name) > len(namespace)+1 && hasTypePrefixFold(name, namespace) {
		return systemLabelName(name[len(namespace)+1:])
	}
	return "", false
}

func selectorBindParamValue(this Value, name string) (Value, bool) {
	_, params, ok := objectFieldValue(this, "params")
	if !ok || params.Kind != ValueMap {
		return Null, false
	}
	if value, ok := params.Coll.GetMap()[mapKey(String(name))]; ok {
		return value, true
	}
	for _, key := range params.Coll.GetMapKeys() {
		if key.Kind == ValueString && strings.EqualFold(key.Text, name) {
			return params.Coll.GetMap()[mapKey(key)], true
		}
	}
	return Null, false
}

func (vm *VM) lookupThisFieldRoot(this Value, name string) (Value, Field, string, bool) {
	if actualName, root, field, owner, ok := vm.lookupDeclaredThisFieldValue(this, name); ok {
		if field.Name == "" {
			field.Name = actualName
		}
		return root, field, owner, true
	}
	actualName, root, ok := objectFieldValue(this, name)
	if !ok {
		return Null, Field{}, "", false
	}
	field, owner, ok := vm.lookupReceiverField(this.Type, actualName)
	if !ok {
		field = Field{Name: actualName, Type: root.Type}
		owner = this.Type
	}
	if field.Name == "" {
		field.Name = actualName
	}
	return root, field, owner, true
}

func (vm *VM) lookupThisPath(this Value, parts []string) (Value, error) {
	if len(parts) == 0 {
		return this, nil
	}
	actualName, value, field, owner, ok := vm.lookupDeclaredThisFieldValue(this, parts[0])
	if !ok {
		return vm.lookupPath(vm.thisReceiver(this), parts)
	}
	if err := vm.checkFieldAccess(owner, field.Access, actualName, field.Modifiers); err != nil {
		return Null, err
	}
	if field.Getter != nil {
		if field.Getter.Name == vm.currentMethod.Name {
			value = vm.currentGetterStoredValue(owner, field, value)
		} else {
			var err error
			value, err = vm.callGetter(owner, field, this)
			if err != nil {
				return Null, err
			}
		}
	}
	if len(parts) == 1 {
		return value, nil
	}
	return vm.lookupPathFromHop(value, parts[1:], 1)
}

func (vm *VM) lookupDeclaredThisFieldValue(this Value, name string) (string, Value, Field, string, bool) {
	if this.Kind != ValueObject {
		return "", Null, Field{}, "", false
	}
	className := vm.currentMethod.ClassName
	if className == "" {
		className = vm.currentClass
	}
	if className == "" || (!strings.EqualFold(this.Type, className) && !vm.isSubclass(this.Type, className)) {
		return "", Null, Field{}, "", false
	}
	field, owner, ok := vm.lookupField(className, name)
	if !ok {
		return "", Null, Field{}, "", false
	}
	actualName := field.Name
	if actualName == "" {
		actualName = name
	}
	if field.StorageName != "" {
		actualName = field.StorageName
	}
	storageName := vm.objectFieldSlot(this, owner, field)
	if isLexicalInstanceFieldStorage(storageName) {
		actualName = storageName
	}
	if this.Fields != nil {
		if value, ok := this.Fields[storageName]; ok {
			return actualName, value, field, owner, true
		}
	}
	return actualName, defaultValue(field.Type, field.InitialValue), field, owner, true
}

func (vm *VM) lookupNestedInstanceFieldRoot(this Value, parts []string) (Value, Field, string, bool) {
	if len(parts) < 2 || vm.currentClass == "" || !strings.Contains(vm.currentClass, ".") {
		return Null, Field{}, "", false
	}
	outer := vm.currentClass[:strings.IndexByte(vm.currentClass, '.')]
	if !strings.EqualFold(parts[0], outer) {
		return Null, Field{}, "", false
	}
	// An explicitly qualified outer static member must use normal static lookup.
	if class, ok := vm.lookupClass(outer); ok {
		if _, ok := vm.lookupClassStaticField(&class, parts[1], vm.currentMethod.Dependency); ok {
			return Null, Field{}, "", false
		}
	}
	return vm.lookupThisFieldRoot(this, parts[1])
}

func objectFieldValue(object Value, name string) (string, Value, bool) {
	if object.Kind != ValueObject || object.Fields == nil {
		return "", Null, false
	}
	if value, ok := object.Fields[name]; ok {
		value = coerceRawRecordTypeDefaultTokenRuntimeValue(name, value)
		if !isExplicitSObjectField(object, name) {
			if aliasName, aliasValue, aliasOK := explicitAliasObjectFieldValue(object, name); aliasOK {
				return aliasName, aliasValue, true
			}
		}
		if value.Kind == ValueNull {
			if isRelationshipNull(value) {
				return name, value, true
			}
			stripped := storage.StripAnyNamespaceToken(name)
			first := ""
			for candidate := range object.Fields {
				if candidate != name && (first == "" || candidate < first) && mayHaveTail(candidate, stripped) &&
					strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) && object.Fields[candidate].Kind != ValueNull {
					first = candidate
				}
			}
			if first != "" {
				return first, object.Fields[first], true
			}
			if isExplicitSObjectField(object, name) {
				return name, value, true
			}
			for candidate := range object.Fields {
				if candidate != name && (first == "" || candidate < first) && mayHaveTail(candidate, stripped) &&
					strings.EqualFold(candidate, name) && object.Fields[candidate].Kind != ValueNull {
					first = candidate
				}
			}
			if first != "" {
				return first, object.Fields[first], true
			}
		}
		return name, value, true
	}
	// The name in another case wins; if there are several, the first in the
	// order of the names. That order is Glade's: no captured row shows one. Next
	// is the only field that is the name without a namespace.
	stripped := storage.StripAnyNamespaceToken(name)
	otherCase, matchedName, matches := "", "", 0
	for candidate := range object.Fields {
		if !mayHaveTail(candidate, stripped) {
			continue
		}
		if strings.EqualFold(candidate, name) {
			if otherCase == "" || candidate < otherCase {
				otherCase = candidate
			}
			continue
		}
		if matches < 2 && strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped) {
			matchedName = candidate
			matches++
		}
	}
	if otherCase != "" {
		return otherCase, coerceRawRecordTypeDefaultTokenRuntimeValue(otherCase, object.Fields[otherCase]), true
	}
	if matches == 1 {
		return matchedName, coerceRawRecordTypeDefaultTokenRuntimeValue(matchedName, object.Fields[matchedName]), true
	}
	return "", Null, false
}

// mayHaveTail reports false when no end of name can equal tail under
// strings.EqualFold. A name is compared with every field of a record, and
// nearly all of them differ in one of the last letters.
func mayHaveTail(name, tail string) bool {
	for i := 1; i <= 8 && i <= len(name) && i <= len(tail); i++ {
		a, b := name[len(name)-i], tail[len(tail)-i]
		if a >= utf8.RuneSelf || b >= utf8.RuneSelf {
			return true // It can equal a letter of another length.
		}
		if a|0x20 != b|0x20 {
			return false
		}
	}
	return true
}

func (vm *VM) setObjectFieldValue(object *Value, name string, value Value) {
	vm.setObjectFieldValueAfterInsertion(object, name, value, nil)
}

func (vm *VM) setObjectFieldValueAfterInsertion(object *Value, name string, value Value, insertion *scalarInsertionWriteback) {
	if object == nil {
		return
	}
	previous := object.Fields[name]
	if value.Kind != ValueList && insertion.matches(previous, value) {
		delete(vm.localOnlyCollectionRefs, value.Ref)
	} else {
		vm.markCollectionRefsEscapedSince(previous, value)
	}
	vm.setGraphFieldValue(object, name, value)
	vm.rememberPublishedObjectFieldRefs(*object, previous, value)
	if object.Kind != ValueObject || vm.isSObjectLikeType(object.Type) {
		return
	}
	for candidate := range object.Fields {
		if candidate != name && strings.EqualFold(candidate, name) {
			if vm.distinctExactReceiverFields(object.Type, name, candidate) {
				continue
			}
			vm.heapFieldChange(*object, candidate, value)
			object.Fields[candidate] = value
		}
	}
}

func (vm *VM) setGraphFieldValue(object *Value, name string, value Value) {
	if object == nil {
		return
	}
	vm.invalidateFlatObjectAliasIndexesForValue(value)
	vm.advanceAliasContainmentMutation()
	if object.Fields == nil {
		object.Fields = make(map[string]Value)
	}
	object.detachSharedFields()
	vm.heapFieldChange(*object, name, value)
	object.Fields[name] = value
	vm.registerSObjectAliasField(*object, name, value)
}

// Schema Id fields retain their declared identity even when a constructor or
// imported record stored their scalar value as a String.
func coerceReadSchemaFieldIdentity(receiver, value Value, field storage.Field) Value {
	value = coerceReadSObjectFieldRuntimeValue(receiver, value, field)
	if p := receiver.soqlProjection; p != nil && p.heapRoute == heapInlineQuery && heapIDHandle(value) &&
		(field.Type == storage.FieldID || field.Type == storage.FieldReference) && !isExplicitSObjectField(receiver, field.APIName) {
		// Preserve the source on the dotted read only, not on the stored Id.
		value.soqlProjection = p
	}
	if field.Type == storage.FieldID && value.Kind == ValueString && validateApexIDShape(value.Text) == nil {
		value.Type = "Id"
	}
	return value
}

// Registered schema fields and ordinary dotted lookup share the same Boolean
// null view. Preserve raw null for dynamic get and keep metadata's false view
// ahead of its schema default (constructed_metadata_defaults/org.tsv:53,117).
// Commerce's explicit-null dotted reads are captured at API62/67 in
// commerce_extension_shapes/org.tsv:50,61,111,122.
func coerceDottedSObjectBooleanNull(receiver, value Value, name string, definition storage.ObjectDefinition, field storage.Field) Value {
	if value.Kind != ValueNull || field.Type != storage.FieldBoolean {
		return value
	}
	explicit := isExplicitSObjectField(receiver, name)
	_, queried := receiver.Fields[sobjectQueriedFieldsField]
	_, cloned := receiver.Fields[sobjectCloneMarkerField]
	freshCaller := !queried && !cloned && !isTriggerSObject(receiver) && !isParentProjectionSObject(receiver)
	if storage.IsCustomMetadataDefinition(definition) || !storage.IsCustomSettingDefinition(definition) &&
		(!explicit && hasSuffixFold(definition.APIName, "__c") || explicit && freshCaller &&
			(hasSuffixFold(definition.APIName, "__c") || strings.EqualFold(definition.APIName, "Contact")) && observedCustomCheckboxField(field)) {
		return Bool(false)
	}
	if explicit {
		if defaultValue, ok := storage.DefaultValueForField(field); ok {
			return vmValueFromStorage(defaultValue)
		}
		return Bool(false)
	}
	return value
}

// Captured metadata uses custom Checkbox fields with true/false defaults.
// A metadata-loaded checkbox may omit Nillable but retains Boolean display type.
func observedCustomCheckboxField(field storage.Field) bool {
	if field.Type != storage.FieldBoolean || !hasSuffixFold(field.APIName, "__c") || strings.TrimSpace(field.Formula) != "" {
		return false
	}
	if field.Nillable != nil && *field.Nillable {
		return false
	}
	if field.Nillable == nil && !strings.EqualFold(field.DisplayType, "boolean") {
		return false
	}
	defaultValue := strings.TrimSpace(field.DefaultValue)
	return strings.EqualFold(defaultValue, "true") || strings.EqualFold(defaultValue, "false")
}

func (vm *VM) setExplicitSObjectFieldValue(object *Value, name string, value Value) {
	vm.invalidateFlatObjectAliasIndexesForValue(value)
	if object != nil && object.Kind == ValueObject {
		vm.markCollectionRefsEscaped(value)
		vm.registerSObjectAliasField(*object, name, value)
	}
	// Storing a reference-free scalar can only remove containment, never add
	// it, so cached containment misses stay valid. Only the receiver cache is
	// cleared.
	if value.Ref == 0 && (value.Kind == ValueNull || value.Kind == ValueInt || value.Kind == ValueDecimal ||
		value.Kind == ValueBool || value.Kind == ValueString) {
		vm.clearNestedReceiverCache()
	} else {
		vm.advanceAliasContainmentMutation()
	}
	setExplicitSObjectFieldKeeping(object, name, value, vm)
}

// sObjectNamespaceTwinPredicate reports, for a field being set on an sObject
// value, which alias candidates are its namespace twin: a distinct field of
// the object definition with the same base name (managed_set_options_standard
// native rows: Account.Collide__c beside Account.<ns>__Collide__c). Setting
// one half must leave the other half's value alone. It returns nil when the
// object has no definition, so ordinary sets pay nothing.
func (vm *VM) sObjectNamespaceTwinPredicate(object *Value, name string) func(string) bool {
	if vm == nil || vm.Org == nil || object == nil || object.Kind != ValueObject || strings.Count(name, "__") < 1 {
		return nil
	}
	// A sibling can be local or belong to another package.
	namespace, _ := namespaceTokenPrefix(name)
	base := storage.StripAnyNamespaceToken(name)
	possibleTwin := false
	for candidate := range object.Fields {
		if candidate == name || isInternalSObjectField(candidate) {
			continue
		}
		owner, _ := namespaceTokenPrefix(candidate)
		if !strings.EqualFold(namespace, owner) && strings.EqualFold(storage.StripAnyNamespaceToken(candidate), base) {
			possibleTwin = true
			break
		}
	}
	if !possibleTwin {
		return nil
	}
	canonical, ok := vm.resolveObjectName(object.Type)
	if !ok {
		return nil
	}
	definition := vm.Org.Objects[canonical].Definition
	if len(definition.Fields) == 0 {
		return nil
	}
	// A custom relationship key is a twin when its lookup fields are twins.
	lookupField := func(key string) string {
		if hasSuffixFold(key, "__r") {
			return key[:len(key)-len("__r")] + "__c"
		}
		return key
	}
	return func(candidate string) bool {
		left, leftOK := vm.resolveFieldName(definition, lookupField(name))
		right, rightOK := vm.resolveFieldName(definition, lookupField(candidate))
		if !leftOK || !rightOK || strings.EqualFold(left, right) {
			return false
		}
		_, leftExact := definition.Fields[left]
		_, rightExact := definition.Fields[right]
		return leftExact && rightExact
	}
}

// packageTwinFieldName maps an unqualified custom field name used by a
// managed class to its packaged field when the object also holds a
// subscriber-local twin of that name: inside the package the unqualified name
// is the packaged field (managed_set_options_standard native rows: dotted
// read and write from the package probe classes). Everything else, including
// every class of the org's own namespace, is unchanged.
func (vm *VM) packageTwinFieldName(object Value, name string) string {
	if vm != nil && (vm.currentMethod.SourceContextBound && vm.currentMethod.Namespace == "" || !vm.currentMethod.SourceContextBound && vm.currentMethod.ClassName == "") {
		return name
	}
	if vm == nil || vm.Org == nil || object.Kind != ValueObject || object.classInstance ||
		len(name) < 4 || !strings.EqualFold(name[len(name)-3:], "__c") || strings.Count(name, "__") != 1 {
		return name
	}
	ns := vm.queryExecutingClassNamespace()
	if ns == "" || strings.EqualFold(ns, vm.Org.Namespace) {
		return name
	}
	canonical, ok := vm.resolveObjectName(object.Type)
	if !ok {
		return name
	}
	return vm.packageTwinFieldNameIn(vm.Org.Objects[canonical].Definition, name)
}

func (vm *VM) packageTwinFieldNameIn(definition storage.ObjectDefinition, name string) string {
	if vm == nil || vm.Org == nil || len(name) < 4 || !strings.EqualFold(name[len(name)-3:], "__c") || strings.Count(name, "__") != 1 {
		return name
	}
	ns := vm.queryExecutingClassNamespace()
	if ns == "" || strings.EqualFold(ns, vm.Org.Namespace) {
		return name
	}
	qualified := ns + "__" + name
	packaged, ok := vm.resolveFieldName(definition, qualified)
	if !ok || !strings.EqualFold(packaged, qualified) || !storage.HasExactFieldName(definition, name) {
		return name
	}
	return packaged
}

// sObjectTwinAwareFieldValue resolves record fields for dotted access and
// dynamic get and put. The alias fallback must not hand back a sibling slot
// when the requested field has a distinct namespace twin
// (managed_set_options_standard native rows: put on Account.<ns>__Collide__c
// leaves Account.Collide__c alone).
func (vm *VM) sObjectTwinAwareFieldValue(object Value, name string) (string, Value, bool) {
	actual, value, ok := objectFieldValue(object, name)
	if !ok || object.classInstance || strings.EqualFold(actual, name) {
		return actual, value, ok
	}
	if twin := vm.sObjectNamespaceTwinPredicate(&object, name); twin != nil && twin(actual) {
		if exact, present := object.Fields[name]; present {
			return name, exact, true
		}
		return "", Null, false
	}
	return actual, value, ok
}

func (vm *VM) distinctExactReceiverFields(typeName, left, right string) bool {
	leftField, leftOwner, leftOK := vm.lookupExactReceiverField(typeName, left)
	rightField, rightOwner, rightOK := vm.lookupExactReceiverField(typeName, right)
	if !leftOK || !rightOK {
		return false
	}
	leftName := leftField.Name
	if leftName == "" {
		leftName = left
	}
	rightName := rightField.Name
	if rightName == "" {
		rightName = right
	}
	if strings.EqualFold(leftName, rightName) && strings.EqualFold(leftField.Type, rightField.Type) {
		return false
	}
	return leftOwner != rightOwner || leftName != rightName
}

func (vm *VM) lookupExactReceiverField(typeName, fieldName string) (Field, string, bool) {
	for typeName != "" {
		class, ok := vm.lookupClass(typeName)
		if !ok {
			return Field{}, "", false
		}
		for candidate, field := range class.Fields {
			if candidate != fieldName && field.Name != fieldName {
				continue
			}
			if field.Name == "" {
				field.Name = candidate
			}
			field.StorageName = candidate
			return field, class.runtimeName(), true
		}
		typeName = vm.resolvedSuperClassName(class)
	}
	return Field{}, "", false
}

func explicitAliasObjectFieldValue(object Value, name string) (string, Value, bool) {
	selected, ok := object.Fields[sobjectExplicitFieldsField]
	if !ok || selected.Kind != ValueMap || len(selected.Coll.GetMap()) == 0 {
		return "", Null, false
	}
	stripped := storage.StripAnyNamespaceToken(name)
	first := ""
	for candidate := range object.Fields {
		if candidate == name || first != "" && candidate > first || !mayHaveTail(candidate, stripped) {
			continue
		}
		if (strings.EqualFold(candidate, name) || strings.EqualFold(storage.StripAnyNamespaceToken(candidate), stripped)) && isExplicitSObjectField(object, candidate) {
			first = candidate
		}
	}
	if first == "" {
		return "", Null, false
	}
	return first, object.Fields[first], true
}

const (
	safeNavigationNullRuntime      = "__glade_safe_navigation_null"
	relationshipNullRuntime        = "__glade_relationship_null"
	implicitCurrentPageNullRuntime = "__glade_implicit_current_page_null"
)

func safeNavigationNull() Value {
	value := Null
	value.Runtime = safeNavigationNullRuntime
	return value
}

func typedNull(typeName string) Value {
	value := Null
	value.Type = strings.TrimSpace(typeName)
	return value
}

func implicitCurrentPageNull() Value {
	value := typedNull("PageReference")
	value.Runtime = implicitCurrentPageNullRuntime
	return value
}

func safeNavigationNullOfType(typeName string) Value {
	value := safeNavigationNull()
	value.Type = strings.TrimSpace(typeName)
	return value
}

func storageFieldNullValue(field storage.Field) Value {
	if field.Type == storage.FieldReference {
		// A foreign-key reference field (e.g. AccountId) holds an Id value, not
		// the referenced object. The relationship field (e.g. Account) is typed
		// as the parent object through a separate path. Typing the null as Id
		// keeps overloaded calls passing a null FK from becoming ambiguous.
		return typedNull("Id")
	}
	if typeName := storageFieldTypeName(field); typeName != "" {
		return typedNull(typeName)
	}
	return Null
}

func isSafeNavigationNull(value Value) bool {
	return value.Kind == ValueNull && value.Runtime == safeNavigationNullRuntime
}

func isRelationshipNull(value Value) bool {
	return value.Kind == ValueNull && (value.Runtime == relationshipNullRuntime || value.Runtime == sharingHiddenParentNullRuntime)
}

func isImplicitCurrentPageNull(value Value) bool {
	return value.Kind == ValueNull && value.Runtime == implicitCurrentPageNullRuntime
}

func plainNull(value Value) Value {
	if value.Kind == "" {
		return Null
	}
	if isSafeNavigationNull(value) {
		value.Runtime = ""
		return value
	}
	return value
}

func (vm *VM) lookupThisSimpleField(name string) (Value, bool, error) {
	this, ok := vm.Globals["this"]
	if !ok || this.Kind != ValueObject {
		return Null, false, nil
	}
	if actualName, value, field, owner, ok := vm.lookupDeclaredThisFieldValue(this, name); ok {
		if err := vm.checkFieldAccess(owner, field.Access, actualName, field.Modifiers); err != nil {
			return Null, true, err
		}
		if field.Getter != nil {
			if field.Getter.Name == vm.currentMethod.Name {
				return value, true, nil
			}
			value, err := vm.callGetter(owner, field, this)
			return value, true, err
		}
		return value, true, nil
	}
	if actualName, value, ok := objectFieldValue(this, name); ok {
		if relationship, isRelationship := vm.typedParentRelationshipFieldValue(this, name, value); isRelationship {
			return relationship, true, nil
		}
		if field, owner, ok := vm.lookupReceiverField(this.Type, actualName); ok {
			if err := vm.checkFieldAccess(owner, field.Access, actualName, field.Modifiers); err != nil {
				return Null, true, err
			}
			if field.Getter != nil {
				if field.Getter.Name == vm.currentMethod.Name {
					return value, true, nil
				}
				value, err := vm.callGetter(owner, field, this)
				return value, true, err
			}
		}
		return value, true, nil
	}
	field, owner, ok := vm.lookupReceiverField(this.Type, name)
	if !ok {
		return Null, false, nil
	}
	if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
		return Null, true, err
	}
	if field.Getter != nil {
		value, err := vm.callGetter(owner, field, this)
		return value, true, err
	}
	return defaultValue(field.Type, field.InitialValue), true, nil
}

func (vm *VM) callGetter(owner string, field Field, receiver Value) (Value, error) {
	// The Stub API does not intercept property accessors. A property read on a
	// stub runs the declared accessor; non-private methods it calls on the stub
	// still reach the provider through method dispatch.
	if field.Getter == nil {
		if _, value, ok := objectFieldValue(receiver, sourcePropertyStorageName(field, field.Name)); ok {
			return value, nil
		}
		return field.Value, nil
	}
	if vm.boundWatch != nil {
		vm.boundWatch.note(owner, &field, receiver)
	}
	fieldName := field.Name
	if fieldName == "" {
		fieldName = strings.TrimPrefix(field.Getter.Name, owner+".")
		fieldName = strings.TrimSuffix(fieldName, ".get")
	}
	storageName := sourcePropertyStorageName(field, fieldName)
	if strings.EqualFold(fieldName, "rows") {
		if _, validated, ok := objectFieldValue(receiver, "areRowsValidated"); ok && validated.Kind == ValueBool && validated.Bool {
			if _, value, ok := objectFieldValue(receiver, storageName); ok {
				return value, nil
			}
		}
	}
	if value, ok := vm.activeSetterStoredValue(owner, fieldName, field, receiver); ok {
		// Source-backed setters use the property's own storage for a direct
		// read. Unlocated, hand-registered instance accessors retain the VM's
		// earlier explicit-getter behavior.
		if vm.isCurrentGetter(field.Getter) || (vm.isCurrentGetter(field.Setter) && (field.Static || field.Setter.File != "")) {
			return value, nil
		}
	}
	key := getterCallKey(owner, storageName, receiver)
	// Helper-mediated reads re-enter the getter; direct accessor reads
	// continue to use backing storage.
	allowHelperReentry := len(field.Getter.Program.Instructions) > 0 &&
		((receiver.Kind == ValueNull && field.Static && !vm.currentMethod.IsConstructor && !vm.isCurrentGetter(field.Getter) && !vm.isCurrentGetter(field.Setter)) ||
			(receiver.Kind == ValueObject && propertyAccessorMethod(vm.currentMethod) && !vm.isCurrentGetter(field.Getter) && !vm.isCurrentGetter(field.Setter)) ||
			(receiver.Kind == ValueObject && receiver.projectClass && !propertyAccessorMethod(vm.currentMethod) && strings.EqualFold(vm.currentMethod.ClassName, field.Getter.ClassName)))
	if vm.activeGetters[key] > 0 && !allowHelperReentry {
		if _, value, ok := objectFieldValue(receiver, storageName); ok {
			return vm.currentGetterStoredValue(owner, field, value), nil
		}
		return field.Value, nil
	}
	vm.activeGetters[key]++
	defer func() {
		vm.activeGetters[key]--
		if vm.activeGetters[key] == 0 {
			delete(vm.activeGetters, key)
		}
	}()
	vm.accessorRuns++
	value, err := vm.callMethodWithReceiver(*field.Getter, receiver, nil, resultForLookup())
	if err != nil {
		var systemFault *systemMethodFault
		if vm.toolingExecuteAnonymous && errors.As(err, &systemFault) {
			symbol := vm.qualifyStackFrameSymbol(vm.apexMethodFrameSymbol(*field.Getter))
			systemFault.projectGetter(symbol, fieldName)
		}
		var fault *RuntimeError
		if vm.activeGetters[key] > 1 &&
			errors.As(err, &fault) && fault.callStackLimit {
			return Null, &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001", Stack: fault.Stack, callStackLimit: true}
		}
		return value, err
	}
	fieldType := vm.resolveTypeNameInClass(owner, field.Type)
	if value.Kind == ValueNull && vm.isSObjectLikeType(fieldType) {
		value.Type = fieldType
		// A getter is not a relationship hop. The path reader handles
		// bare and qualified access, including a direct read of Id.
		// NATIVE null_record_behind_a_getter/org.tsv.
		value.Runtime = ""
		if receiver.Kind == ValueObject && !vm.newRefusals() {
			value.Runtime = relationshipNullRuntime
		}
	}
	return value, nil
}

func (vm *VM) activeSetterStoredValue(owner, fieldName string, field Field, receiver Value) (Value, bool) {
	actualName := field.Name
	if strings.TrimSpace(actualName) == "" {
		actualName = fieldName
	}
	if strings.TrimSpace(field.StorageName) != "" {
		actualName = field.StorageName
	}
	if receiver.Kind == ValueObject {
		if vm.activeSetters[activeInstanceSetterKey(owner, actualName, receiver)] == 0 {
			return Null, false
		}
		if _, value, ok := objectFieldValue(receiver, actualName); ok {
			return vm.currentGetterStoredValue(owner, field, value), true
		}
		if !strings.EqualFold(actualName, fieldName) {
			if _, value, ok := objectFieldValue(receiver, fieldName); ok {
				return vm.currentGetterStoredValue(owner, field, value), true
			}
		}
		return defaultValue(field.Type, field.InitialValue), true
	}
	if receiver.Kind == ValueNull {
		storageName := staticFieldStorageName(fieldName, field)
		if vm.activeSetters[owner+"."+storageName] == 0 {
			return Null, false
		}
		if field.Value.Kind != "" {
			return vm.currentGetterStoredValue(owner, field, field.Value), true
		}
		return defaultValue(field.Type, field.InitialValue), true
	}
	return Null, false
}

func (vm *VM) staticSetterReentryError(key string, err error) error {
	var fault *RuntimeError
	if vm.activeSetters[key] > 1 && errors.As(err, &fault) && fault.callStackLimit {
		return &RuntimeError{Type: "System.LimitException", Message: "Maximum stack depth reached: 1001", Stack: fault.Stack, callStackLimit: true}
	}
	return err
}

func propertyAccessorMethod(method Method) bool {
	if method.Name == "" || method.ClassName == "" {
		return false
	}
	suffix, ok := propertyAccessorSuffix(method.Name, method.ClassName)
	if !ok {
		return false
	}
	return strings.Contains(suffix, ".") &&
		(hasSuffixFold(suffix, ".get") || hasSuffixFold(suffix, ".set"))
}

func propertyAccessorSuffix(methodName, className string) (string, bool) {
	for _, owner := range []string{className, shortTypeName(className)} {
		if owner == "" {
			continue
		}
		prefix := owner + "."
		if hasPrefixFold(methodName, prefix) {
			return methodName[len(prefix):], true
		}
		qualifiedPrefix := "." + owner + "."
		index := strings.LastIndex(strings.ToLower(methodName), strings.ToLower(qualifiedPrefix))
		if index >= 0 {
			return methodName[index+len(qualifiedPrefix):], true
		}
	}
	return "", false
}

func stubProxyCanInterceptMethod(method Method) bool {
	if propertyAccessorMethod(method) {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(method.Access), "private")
}

func getterCallKey(owner, fieldName string, receiver Value) string {
	key := owner + "." + fieldName
	if receiver.Kind == ValueObject && receiver.Ref != 0 {
		key += fmt.Sprintf("#%d", receiver.Ref)
	}
	return key
}

func (vm *VM) lookupGlobalName(name string) (string, bool) {
	if _, ok := vm.Globals[name]; ok {
		return name, true
	}
	normalized := lowerForFold(name)
	for candidate := range vm.Globals {
		if strings.EqualFold(candidate, normalized) {
			return candidate, true
		}
	}
	return "", false
}

// lookupTriggerGlobal reads a Trigger context property. The same frame holds
// the variables of the trigger, which no called class sees.
func (vm *VM) lookupTriggerGlobal(name string) (Value, bool) {
	if !hasPrefixFold(name, "trigger.") {
		return Null, false
	}
	if value, ok := vm.triggerGlobals[name]; ok {
		return value, true
	}
	normalized := lowerForFold(name)
	for candidate, value := range vm.triggerGlobals {
		if strings.EqualFold(candidate, normalized) {
			return value, true
		}
	}
	if value, ok := defaultTriggerGlobal(name); ok {
		return value, true
	}
	return Null, false
}

func defaultTriggerGlobal(name string) (Value, bool) {
	var buf asciiLowerBuffer
	switch string(buf.lower(name)) {
	case "trigger.new", "trigger.old", "trigger.newmap", "trigger.oldmap":
		return Null, true
	case "trigger.isexecuting":
		return Bool(false), true
	case "trigger.isbefore", "trigger.isafter", "trigger.isinsert", "trigger.isupdate", "trigger.isdelete", "trigger.isundelete", "trigger.size":
		// Only isExecuting is false outside a trigger.
		return Null, true
	case "trigger.operationtype":
		value := Null
		value.Type = "TriggerOperation"
		return value, true
	default:
		return Null, false
	}
}

func (vm *VM) assignmentTargetType(name string) string {
	if actual, ok := vm.lookupGlobalName(name); ok {
		return vm.VarTypes[actual]
	}
	parts := strings.Split(name, ".")
	if len(parts) <= 1 {
		if vm.currentClass != "" {
			if field, _, ok := vm.lookupStaticField(vm.currentClass, name); ok {
				return field.Type
			}
		}
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
			if _, field, _, ok := vm.lookupThisFieldRoot(this, name); ok {
				return field.Type
			}
		}
		return ""
	}
	if rootName, ok := vm.lookupGlobalName(parts[0]); ok {
		return vm.fieldPathTargetType(vm.VarTypes[rootName], parts[1:])
	}
	if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.hidesInstanceField(vm.currentClass, parts[0]) && !vm.readsClassStatic(this, parts) {
		if _, field, _, ok := vm.lookupThisFieldRoot(this, parts[0]); ok {
			return vm.fieldPathTargetType(field.Type, parts[1:])
		}
	}
	if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
		if field, _, ok := vm.lookupStaticField(className, memberName); ok {
			return field.Type
		}
	}
	return ""
}

func (vm *VM) fieldPathTargetType(typeName string, parts []string) string {
	typeName = vm.resolveTypeNameInClass(vm.currentClass, typeName)
	for _, part := range parts {
		if typeName == "" {
			return ""
		}
		if field, owner, ok := vm.instanceFieldDeclaration(typeName, part, false); ok {
			// Native provenance R010/R021, R026 and R027: nested names belong
			// to the declaring field owner, including inherited and shadowed fields.
			typeName = vm.resolveTypeNameInClass(owner, field.Type)
			continue
		}
		// Platform properties also have declared types in the generated public
		// surface, even when a safe-navigation receiver contains no value.
		if class, known := vm.lookupClass(typeName); !known || class.PlatformType {
			if field, owner, ok := vm.generatedPlatformField(typeName, part, false); ok {
				typeName = vm.resolveTypeNameInClass(owner.Name, field.Type)
				continue
			}
		}
		if vm.Org != nil {
			if parentType, ok := vm.parentRelationshipObjectType(typeName, part); ok {
				typeName = parentType
				continue
			}
			if objectName, ok := vm.resolveObjectName(typeName); ok {
				definition := vm.Org.Objects[objectName].Definition
				if fieldName, ok := vm.resolveFieldName(definition, part); ok {
					field := definition.Fields[fieldName]
					typeName = storageFieldTypeName(field)
					continue
				}
			}
		}
		return ""
	}
	return typeName
}

func splitFieldPath(path string) []string {
	raw := strings.Split(path, ".")
	parts := make([]string, 0, len(raw))
	for _, part := range raw {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

func storageFieldTypeName(field storage.Field) string {
	switch field.Type {
	case storage.FieldID:
		return "Id"
	case storage.FieldReference:
		if len(field.ReferenceTo) == 1 {
			return field.ReferenceTo[0]
		}
		return "Id"
	case storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist:
		return "String"
	case storage.FieldBoolean:
		return "Boolean"
	case storage.FieldInteger:
		return "Integer"
	case storage.FieldDecimal:
		return "Decimal"
	case storage.FieldDate:
		return "Date"
	case storage.FieldDateTime:
		return "Datetime"
	case storage.FieldTime:
		return "Time"
	case storage.FieldBlob:
		return "Blob"
	default:
		return ""
	}
}

func sObjectTypedIDAssignmentError(value Value, field storage.Field) error {
	if value.Kind != ValueString || (field.Type != storage.FieldID && field.Type != storage.FieldReference) || fieldReferencesNamedMetadata(field) {
		return nil
	}
	// The cast to Id has already applied the source API's conversion rules.
	// Older APIs can produce an Id that a new String conversion would reject.
	if !strings.EqualFold(value.Type, "Id") {
		if err := validateApexIDShape(value.Text); err != nil {
			return newExceptionError("System.StringException", "Invalid id: "+value.Text)
		}
	}
	return nil
}

// Dynamic put and Object-typed direct writes share Apex's runtime type spelling.
func sObjectIllegalAssignmentError(value Value, target string) error {
	return newExceptionError("SObjectException", "Illegal assignment from "+runtimeValueTypeName(value)+" to "+typeExceptionTargetName(target))
}

func (vm *VM) nonScalarSObjectFieldAssignmentError(receiver Value, fieldName string, value Value) error {
	// Resolved class instances can shadow SObject names. A schema-created record
	// remains subject to validation even with a same-name class loaded in the VM.
	if receiver.classInstance {
		return nil
	}
	switch value.Kind {
	case ValueMap, ValueSet, ValueList:
	case ValueObject:
		// Apex scalars such as Date and Blob have object-backed VM values.
		// Loaded user classes, including names that shadow platform types,
		// remain ordinary objects rather than scalar field values.
		if _, userClass := vm.lookupClass(runtimeObjectType(value)); !userClass {
			switch canonicalJSONScalarType(runtimeObjectType(value)) {
			case "Date", "Datetime", "Time", "Blob", "Id", "String", "Boolean", "Integer", "Long", "Decimal", "Double":
				return nil
			}
		}
	default:
		return nil
	}
	_, field, known := vm.sObjectFieldDefinition(receiver.Type, fieldName)
	if !known {
		return nil
	}
	target := storageFieldTypeName(field)
	if target == "" {
		// Storage has no separate Long/Double kinds. A loaded typed field
		// can still supply its declared Apex scalar type without guessing
		// from describe display types (DOUBLE often means Apex Decimal).
		if declared, _, ok := vm.lookupReceiverField(receiver.Type, fieldName); ok {
			switch canonicalJSONScalarType(declared.Type) {
			case "String", "Boolean", "Integer", "Long", "Decimal", "Double", "Date", "Datetime", "Time", "Id", "Blob":
				target = canonicalJSONScalarType(declared.Type)
			}
		}
	}
	// A lookup column holds an Id; its relationship holds the SObject.
	if field.Type == storage.FieldReference {
		target = "Id"
	}
	if target == "" {
		return nil
	}
	return sObjectIllegalAssignmentError(value, target)
}

func isDecimalRoundingModeName(name string) bool {
	_, ok := canonicalDecimalRoundingModeName(name)
	return ok
}

func canonicalDecimalRoundingModeName(name string) (string, bool) {
	for _, candidate := range roundingModeNames {
		if strings.EqualFold(name, candidate) {
			return candidate, true
		}
	}
	return "", false
}

func (vm *VM) lookupSObjectTypeToken(parts []string) (Value, bool) {
	if len(parts) < 2 {
		return Null, false
	}
	var objectName string
	switch {
	case len(parts) == 2 && strings.EqualFold(parts[0], "Schema"):
		objectName = parts[1]
	case len(parts) == 2 && strings.EqualFold(parts[1], "SObjectType"):
		objectName = parts[0]
	case len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[1], "SObjectType"):
		objectName = parts[2]
	case len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[2], "SObjectType"):
		objectName = parts[1]
	case len(parts) == 2 && strings.EqualFold(parts[0], "SObjectType"):
		objectName = parts[1]
	default:
		return Null, false
	}
	if strings.EqualFold(objectName, "AggregateResult") {
		return sObjectTypeToken("AggregateResult"), true
	}
	if event, ok := standardChangeEventName(objectName); ok {
		return sObjectTypeToken(event), true
	}
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return sObjectTypeToken(canonical), true
		}
	}
	// Direct schema references use the same event inventory as global describe.
	if event, _, listed := vm.listedChangeEventDefinition(objectName); listed {
		if fields, _ := changeEventInventory(event, vm.currentMethod.APIVersion); fields != nil {
			return sObjectTypeToken(event), true
		}
	}
	if canonical, ok := storage.ResolveKnownStandardObjectName(objectName); ok {
		return sObjectTypeToken(canonical), true
	}
	if vm.outboundTemplateStockRowType(objectName) {
		return sObjectTypeToken(storage.OutboundTemplateViewName), true
	}
	if canonical, ok := vm.namedApexReferenceObjectName(objectName); ok {
		if strings.EqualFold(parts[0], "Schema") && vm.namedApexReferenceClassShadow("Schema."+objectName) {
			return Null, false
		}
		class, owned := vm.lookupClass(objectName)
		if strings.EqualFold(parts[0], "Schema") || strings.EqualFold(parts[0], "SObjectType") || !owned || class.PlatformType {
			return sObjectTypeToken(canonical), true
		}
	}
	if isCustomObjectLikeName(objectName) {
		return sObjectTypeToken(objectName), true
	}
	return Null, false
}

// sObjectTypeFieldToken resolves <Object>.SObjectType and
// Schema.<Object>.SObjectType to the object's SobjectType field token, after
// locals and fields named like the object have had their turn. Native at 62.0
// and 67.0, RecordType: an argument (PB05, H1XT5-A), a Schema.SObjectField
// local (PB06, H1XT6-A, lowercase H1XT10-A), an assignment (H1XT15-A), an
// Object (H1XT14-A) and a call receiver (H1XT8-A getDescribe, H1XT9-A
// newSObject rejected); Schema.RecordType.SObjectType (H1XT11-A); and
// ObjectPermissions.SobjectType (H1XT13-A). Contact has no SobjectType field
// and keeps the type token (M1 S16). Other objects with an SobjectType field
// have no row and keep the type token.
func (vm *VM) sObjectTypeFieldToken(parts []string) (Value, bool) {
	objectName := ""
	switch {
	case len(parts) == 2 && strings.EqualFold(parts[1], "SObjectType"):
		objectName = parts[0]
	case len(parts) == 3 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[2], "SObjectType"):
		objectName = parts[1]
	default:
		return Null, false
	}
	if !strings.EqualFold(objectName, "RecordType") && !strings.EqualFold(objectName, "ObjectPermissions") {
		return Null, false
	}
	token, ok := vm.lookupSObjectFieldToken([]string{objectName, "SobjectType"})
	if !ok {
		return Null, false
	}
	if field, found := token.Fields["field"]; !found || field.Kind != ValueString || !strings.EqualFold(field.Text, "SObjectType") {
		return Null, false
	}
	return token, true
}

func (vm *VM) sObjectTypeTokenForName(objectName string) (Value, bool) {
	if rest, ok := strings.CutPrefix(objectName, "Schema."); ok {
		objectName = rest
	}
	if strings.EqualFold(objectName, "SObject") {
		return sObjectTypeToken("SObject"), true
	}
	if strings.EqualFold(objectName, "AggregateResult") {
		return sObjectTypeToken("AggregateResult"), true
	}
	if event, ok := standardChangeEventName(objectName); ok {
		return sObjectTypeToken(event), true
	}
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(objectName); ok {
			return sObjectTypeToken(canonical), true
		}
	}
	if canonical, ok := storage.ResolveKnownStandardObjectName(objectName); ok {
		return sObjectTypeToken(canonical), true
	}
	if vm.outboundTemplateStockRowType(objectName) {
		return sObjectTypeToken(storage.OutboundTemplateViewName), true
	}
	if canonical, ok := vm.namedApexReferenceObjectName(objectName); ok {
		return sObjectTypeToken(canonical), true
	}
	if vm.hasCapturedAnalyticsTaskStatusEvent(objectName) {
		return sObjectTypeToken(analyticsTaskStatusEvent), true
	}
	if isCustomObjectLikeName(objectName) {
		return sObjectTypeToken(objectName), true
	}
	return Null, false
}

func (vm *VM) callSObjectTypeStaticMember(typeName, method string, args []Value) (Value, bool, error) {
	if !strings.EqualFold(method, "getSObjectType") {
		return Null, false, nil
	}
	if len(args) != 0 {
		return Null, true, fmt.Errorf("%s.getSObjectType expects 0 arguments", typeName)
	}
	token, ok := vm.sObjectTypeTokenForName(typeName)
	if !ok {
		return Null, false, nil
	}
	return token, true, nil
}

func (vm *VM) lookupSObjectFieldToken(parts []string) (Value, bool) {
	if len(parts) < 2 {
		return Null, false
	}
	if len(parts) == 3 && !strings.EqualFold(parts[0], "Schema") && !strings.EqualFold(parts[1], "Fields") {
		if token, ok := vm.lookupSObjectRelationshipFieldToken(parts[0], parts[1], parts[2]); ok || !strings.EqualFold(parts[1], "Field") {
			return token, ok
		}
		// Singular Field also qualifies a field token. Keep existing declared
		// relationship traversal ahead of this shorthand.
		parts = []string{parts[0], "Fields", parts[2]}
	}
	objectName := parts[0]
	fieldName := ""
	switch {
	case len(parts) == 4 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[2], "Fields"):
		objectName = parts[1]
		fieldName = parts[3]
	case len(parts) == 2:
		fieldName = parts[1]
	case len(parts) == 3 && strings.EqualFold(parts[0], "Schema"):
		objectName = parts[1]
		fieldName = parts[2]
	case len(parts) == 3 && strings.EqualFold(parts[1], "Fields"):
		fieldName = parts[2]
	case len(parts) == 4 && strings.EqualFold(parts[1], "SObjectType") && strings.EqualFold(parts[2], "Fields"):
		fieldName = parts[3]
	case len(parts) == 5 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[2], "SObjectType") && strings.EqualFold(parts[3], "Fields"):
		objectName = parts[1]
		fieldName = parts[4]
	default:
		return Null, false
	}
	canonicalObject, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return Null, false
	}
	objectName = canonicalObject
	fieldName = vm.packageTwinFieldNameIn(definition, fieldName)
	field := storage.Field{}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	canonical, ok := vm.resolveFieldName(definition, fieldName)
	if !ok && storage.StandardAccountTier(objectName, fieldName) {
		return vm.accountTierToken(objectName), true
	}
	if !ok {
		standardDefinition := definition.Clone()
		storage.EnsureStandardObjectFieldsForFeatures(&standardDefinition, []string{"PersonAccounts"})
		if standardField, standardOK := storage.ResolveFieldName(standardDefinition, namespace, fieldName); standardOK {
			canonical = standardField
			field = standardDefinition.Fields[canonical]
		} else if vm.canSynthesizeSchemaField(objectName) {
			synthetic := syntheticSchemaField(fieldName)
			if synthetic.APIName == "" {
				return Null, false
			}
			canonical = synthetic.APIName
			field = synthetic
		} else if !isSObjectSystemField(fieldName) {
			return Null, false
		} else {
			canonical = fieldName
		}
	}
	if field.APIName == "" {
		field = definition.Fields[canonical]
	}
	if field.APIName == "" {
		field.APIName = canonical
	}
	// Anonymous Apex cannot name a standard field the default administrator has
	// no grant on (native case_standard_field_fls E01, E06-E08: the token does not
	// resolve).
	if vm.anonymousGrantStandardField(objectName, canonical) && vm.anonymousPolicyHiddenField(objectName, canonical) {
		return Null, false
	}
	return vm.sObjectFieldTokenFromField(objectName, field), true
}

// lookupDeclaredSchemaObjectFieldToken resolves only fields backed by the
// loaded object definition. The direct Schema.<Object>.<member> form also has
// a compatibility fallback for an unmodeled custom object's implicit Name
// field; other synthetic fields remain behind the describe-property path.
func (vm *VM) lookupDeclaredSchemaObjectFieldToken(parts []string) (Value, bool) {
	if len(parts) != 3 || !strings.EqualFold(parts[0], "Schema") {
		return Null, false
	}
	objectName := parts[1]
	canonicalObject, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return Null, false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	field, ok := vm.resolveDeclaredSObjectTokenField(canonicalObject, definition, namespace, parts[2])
	if !ok && len(definition.Fields) == 0 && isCustomObjectLikeName(canonicalObject) && strings.EqualFold(parts[2], "Name") {
		field, ok = vm.resolveSObjectTokenFieldWithSynthetic(canonicalObject, definition, namespace, parts[2], true)
	}
	if !ok {
		return Null, false
	}
	return vm.sObjectFieldTokenFromField(canonicalObject, field), true
}

func (vm *VM) resolveDeclaredSObjectTokenField(objectName string, definition storage.ObjectDefinition, namespace, fieldName string) (storage.Field, bool) {
	canonical, field, ok := storage.ResolveFieldDefinition(definition, namespace, fieldName)
	if !ok {
		if _, standardObject := storage.ResolveKnownStandardObjectName(objectName); standardObject {
			standardDefinition := definition.Clone()
			storage.EnsureStandardObjectFieldsForFeatures(&standardDefinition, []string{"PersonAccounts"})
			if standardField, standardFieldValue, standardOK := storage.ResolveFieldDefinition(standardDefinition, namespace, fieldName); standardOK {
				canonical = standardField
				field = standardFieldValue
				ok = true
			}
		}
	}
	if !ok {
		if !isSObjectSystemField(fieldName) {
			return storage.Field{}, false
		}
		canonical = fieldName
	}
	if field.APIName == "" {
		field = definition.Fields[canonical]
	}
	if field.APIName == "" {
		field.APIName = canonical
	}
	return field, true
}

func (vm *VM) lookupSObjectSharingReasonToken(parts []string) (Value, bool) {
	shareName := ""
	reasonName := ""
	switch {
	case len(parts) == 4 && strings.EqualFold(parts[0], "Schema") && strings.EqualFold(parts[2], "RowCause"):
		shareName = parts[1]
		reasonName = parts[3]
	case len(parts) == 3 && strings.EqualFold(parts[1], "RowCause"):
		shareName = parts[0]
		reasonName = parts[2]
	default:
		return Null, false
	}
	if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(shareName)), "share") {
		return Null, false
	}
	_, definition, ok := vm.describeObjectDefinition(shareName)
	if !ok {
		return Null, false
	}
	fieldName, ok := vm.resolveFieldName(definition, "RowCause")
	if !ok {
		return Null, false
	}
	field, ok := definition.Fields[fieldName]
	if !ok {
		return Null, false
	}
	if (field.Type != storage.FieldPicklist && field.Type != storage.FieldMultiPicklist) || len(field.PicklistValues) == 0 {
		// Standard share field stubs expose RowCause as String, or as a
		// picklist without values (restricted-picklist stub typing), even when
		// the describe catalog carries the platform's sharing reason values.
		if storage.CapturedStandardSharingReasonObject(definition.APIName) {
			if reason, found := storage.StandardPicklistValue(definition.APIName, fieldName, reasonName); found {
				return String(reason), true
			}
		}
		return Null, false
	}
	for _, picklistValue := range field.PicklistValues {
		value := strings.TrimSpace(picklistValue.Value)
		if value == "" {
			value = strings.TrimSpace(picklistValue.Label)
		}
		localValue := value
		if vm.Org != nil {
			localValue = storage.StripNamespaceToken(vm.Org.Namespace, localValue)
		}
		if value != "" && (strings.EqualFold(value, reasonName) || strings.EqualFold(localValue, reasonName)) {
			return String(localValue), true
		}
	}
	return Null, false
}

func (vm *VM) lookupSObjectRelationshipFieldToken(objectName, relationshipFieldName, targetFieldName string) (Value, bool) {
	_, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return Null, false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.relationshipNamespace(relationshipFieldName)
	}
	canonicalRelationshipField, ok := vm.resolveFieldName(definition, relationshipFieldName)
	if !ok {
		for name, candidate := range definition.Fields {
			apiName := candidate.APIName
			if apiName == "" {
				apiName = name
			}
			if candidate.Type != storage.FieldReference || len(candidate.ReferenceTo) == 0 {
				continue
			}
			parentRelationship := vm.parentRelationshipNameForReferenceField(definition, candidate)
			if !vmParentRelationshipNameMatches(namespace, apiName, relationshipFieldName) &&
				!vmRelationshipNameMatches(namespace, parentRelationship, relationshipFieldName) {
				continue
			}
			canonicalRelationshipField = apiName
			ok = true
			break
		}
		if !ok {
			return Null, false
		}
	}
	relationshipField := definition.Fields[canonicalRelationshipField]
	if relationshipField.APIName == "" {
		relationshipField.APIName = canonicalRelationshipField
	}
	if relationshipField.Type != storage.FieldReference || len(relationshipField.ReferenceTo) == 0 {
		return Null, false
	}
	for _, targetObjectName := range relationshipField.ReferenceTo {
		canonicalTarget, targetDefinition, targetOK := vm.describeObjectDefinition(targetObjectName)
		if !targetOK {
			continue
		}
		if targetField, ok := vm.resolveSObjectTokenField(canonicalTarget, targetDefinition, namespace, targetFieldName); ok {
			return vm.sObjectFieldTokenFromField(canonicalTarget, targetField), true
		}
	}
	return Null, false
}

func (vm *VM) resolveSObjectTokenField(objectName string, definition storage.ObjectDefinition, namespace, fieldName string) (storage.Field, bool) {
	return vm.resolveSObjectTokenFieldWithSynthetic(objectName, definition, namespace, fieldName, true)
}

func (vm *VM) resolveSObjectTokenFieldWithSynthetic(objectName string, definition storage.ObjectDefinition, namespace, fieldName string, allowSynthetic bool) (storage.Field, bool) {
	canonical, field, ok := storage.ResolveFieldDefinition(definition, namespace, fieldName)
	if !ok {
		standardDefinition := definition.Clone()
		storage.EnsureStandardObjectFieldsForFeatures(&standardDefinition, []string{"PersonAccounts"})
		if standardField, standardFieldValue, standardOK := storage.ResolveFieldDefinition(standardDefinition, namespace, fieldName); standardOK {
			field := standardFieldValue
			if field.APIName == "" {
				field.APIName = standardField
			}
			return field, true
		}
		if allowSynthetic && vm.canSynthesizeSchemaField(objectName) {
			synthetic := syntheticSchemaField(fieldName)
			if synthetic.APIName != "" {
				return synthetic, true
			}
		}
		if !isSObjectSystemField(fieldName) {
			return storage.Field{}, false
		}
		canonical = fieldName
	}
	if field.APIName == "" {
		field = definition.Fields[canonical]
	}
	if field.APIName == "" {
		field.APIName = canonical
	}
	return field, true
}

func (vm *VM) canSynthesizeSchemaField(objectName string) bool {
	if canonical, ok := storage.ResolveKnownStandardObjectName(objectName); ok && strings.EqualFold(canonical, objectName) {
		return false
	}
	if _, ok := storage.ResolveKnownStandardObjectName(objectName); ok {
		return false
	}
	return true
}

func (vm *VM) callSchemaSObjectTypePath(callee string, args []Value, result *Result) (Value, bool, error) {
	parts := strings.Split(callee, ".")
	if len(parts) >= 4 && strings.EqualFold(parts[len(parts)-2], "fields") && strings.EqualFold(parts[len(parts)-1], "getMap") {
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
		}
		tokenParts := parts[:len(parts)-2]
		token, ok := vm.lookupSObjectTypeToken(tokenParts)
		if !ok {
			return Null, false, nil
		}
		describe, updated, mutated, handled, err := vm.callPlatformObjectMember(token, "getDescribe", nil, result)
		if err != nil || !handled {
			return describe, true, err
		}
		_ = updated
		_ = mutated
		fields, ok := describe.Fields["fields"]
		if !ok {
			return Null, true, fmt.Errorf("%s describe fields are not available", callee)
		}
		value, _, _, _, err := vm.callPlatformObjectMember(fields, "getMap", nil, result)
		return value, true, err
	}
	if len(parts) >= 4 && strings.EqualFold(parts[len(parts)-2], "fieldSets") && strings.EqualFold(parts[len(parts)-1], "getMap") {
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
		}
		tokenParts := parts[:len(parts)-2]
		token, ok := vm.lookupSObjectTypeToken(tokenParts)
		if !ok {
			return Null, false, nil
		}
		describe, _, _, handled, err := vm.callPlatformObjectMember(token, "getDescribe", nil, result)
		if err != nil || !handled {
			return describe, true, err
		}
		fieldSets, ok := describe.Fields["fieldSets"]
		if !ok {
			return Null, true, fmt.Errorf("%s describe field sets are not available", callee)
		}
		value, _, _, _, err := vm.callPlatformObjectMember(fieldSets, "getMap", nil, result)
		return value, true, err
	}
	if len(parts) >= 5 && strings.EqualFold(parts[len(parts)-3], "fieldSets") && strings.EqualFold(parts[len(parts)-1], "getFields") {
		if len(args) != 0 {
			return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
		}
		tokenParts := parts[:len(parts)-3]
		token, ok := vm.lookupSObjectTypeToken(tokenParts)
		if !ok {
			return Null, false, nil
		}
		describe, _, _, handled, err := vm.callPlatformObjectMember(token, "getDescribe", nil, result)
		if err != nil || !handled {
			return describe, true, err
		}
		fieldSets, ok := describe.Fields["fieldSets"]
		if !ok {
			return Null, true, fmt.Errorf("%s describe field sets are not available", callee)
		}
		fieldSet, _, _, handled, err := vm.callPlatformObjectMember(fieldSets, "get", []Value{String(parts[len(parts)-2])}, result)
		if err != nil || !handled {
			return fieldSet, true, err
		}
		if fieldSet.Kind == ValueNull {
			return Null, true, newNullDereferenceError("while accessing " + callee)
		}
		value, _, _, _, err := vm.callPlatformObjectMember(fieldSet, "getFields", nil, result)
		return value, true, err
	}
	if len(parts) >= 4 && strings.EqualFold(parts[len(parts)-2], "fields") {
		tokenParts := parts[:len(parts)-2]
		token, ok := vm.lookupSObjectTypeToken(tokenParts)
		if !ok {
			return Null, false, nil
		}
		objectValue, ok := token.Fields["object"]
		if !ok || objectValue.Kind != ValueString {
			return Null, true, fmt.Errorf("%s token missing object", callee)
		}
		fieldToken, ok := vm.lookupSObjectFieldToken([]string{objectValue.Text, parts[len(parts)-1]})
		if !ok {
			return Null, false, nil
		}
		if len(args) == 0 {
			return fieldToken, true, nil
		}
		return Null, true, fmt.Errorf("%s does not accept arguments", callee)
	}
	if len(parts) >= 5 && strings.EqualFold(parts[len(parts)-3], "fields") {
		tokenParts := parts[:len(parts)-3]
		token, ok := vm.lookupSObjectTypeToken(tokenParts)
		if !ok {
			return Null, false, nil
		}
		objectValue, ok := token.Fields["object"]
		if !ok || objectValue.Kind != ValueString {
			return Null, true, fmt.Errorf("%s token missing object", callee)
		}
		fieldToken, ok := vm.lookupSObjectFieldToken([]string{objectValue.Text, parts[len(parts)-2]})
		if !ok {
			return Null, false, nil
		}
		method := parts[len(parts)-1]
		if strings.EqualFold(method, "getDescribe") {
			value, _, _, handled, err := vm.callPlatformObjectMember(fieldToken, method, args, result)
			if err != nil || !handled {
				return value, true, err
			}
			return value, true, nil
		}
		describe, _, _, handled, err := vm.callPlatformObjectMember(fieldToken, "getDescribe", nil, result)
		if err != nil || !handled {
			return describe, true, err
		}
		value, _, _, handled, err := vm.callPlatformObjectMember(describe, method, args, result)
		if err != nil || !handled {
			return value, true, err
		}
		return value, true, nil
	}
	if len(parts) < 3 || !schemaSObjectTypeDescribeForwardMethod(parts[len(parts)-1]) {
		return Null, false, nil
	}
	if len(args) != 0 {
		return Null, true, fmt.Errorf("%s expects 0 arguments", callee)
	}
	tokenParts := parts[:len(parts)-1]
	token, ok := vm.lookupSObjectTypeToken(tokenParts)
	if !ok {
		return Null, false, nil
	}
	describe, updated, mutated, handled, err := vm.callPlatformObjectMember(token, "getDescribe", nil, result)
	if err != nil || !handled {
		return describe, true, err
	}
	_ = updated
	_ = mutated
	value, _, _, _, err := vm.callPlatformObjectMember(describe, parts[len(parts)-1], nil, result)
	return value, true, err
}

func schemaSObjectTypeDescribeForwardMethod(method string) bool {
	for _, candidate := range []string{
		"getName", "getLabel", "getLabelPlural", "getKeyPrefix",
		"getRecordTypeInfos", "getRecordTypeInfosByName", "getRecordTypeInfosByDeveloperName", "getRecordTypeInfosById",
		"getChildRelationships", "getSObjectType",
		"isAccessible", "isCreateable", "isUpdateable", "isDeletable", "isQueryable", "isSearchable", "isCustom",
		"isCustomSetting", "isDeprecatedAndHidden", "isFeedEnabled", "isMergeable", "isMruEnabled", "isUndeletable",
	} {
		if strings.EqualFold(method, candidate) {
			return true
		}
	}
	return false
}

func (vm *VM) callDottedReceiverMember(callee string, args []Value, result *Result) (Value, bool, error) {
	dot := strings.LastIndex(callee, ".")
	if dot <= 0 || dot >= len(callee)-1 {
		return Null, false, nil
	}
	receiverName := callee[:dot]
	method := callee[dot+1:]
	if strings.EqualFold(method, "values") || strings.EqualFold(method, "valueOf") {
		if value, handled, err := vm.callEnumStaticMember(receiverName, method, args); handled || err != nil {
			return value, handled, err
		}
	}
	if typeName, fieldName, ok := splitDottedTypeMember(receiverName); ok {
		if receiver, ok := builtinStaticField(typeName, fieldName); ok {
			vm.noteEnumConstant(receiver)
			return vm.callValueMember(receiverName, receiver, method, args, result)
		}
	}
	// A bare lookup here would reconsider a field already passed over
	// during static call resolution.
	if !strings.Contains(receiverName, ".") && vm.currentClass != "" {
		if field, owner, ok := vm.lookupStaticField(vm.currentClass, receiverName); ok && vm.typeBeforeInheritedCall(receiverName, owner, field, callee) && !vm.hasRuntimeReceiver(receiverName) {
			return Null, false, nil
		}
	}
	accessorRuns := vm.accessorRuns
	receiver, err := vm.lookupName(receiverName, true)
	if vm.failedInApex(err, accessorRuns) {
		return Null, true, err
	}
	if err != nil {
		if !strings.Contains(receiverName, ".") {
			if value, ok, fieldErr := vm.lookupThisSimpleField(receiverName); ok || fieldErr != nil {
				if fieldErr != nil {
					return Null, true, fieldErr
				}
				return vm.callValueMember(receiverName, value, method, args, result)
			}
		}
		return Null, false, nil
	}
	return vm.callValueMember(receiverName, receiver, method, args, result)
}

func (vm *VM) callBuiltinStaticFieldMember(callee string, args []Value, result *Result) (Value, bool, error) {
	dot := strings.LastIndex(callee, ".")
	if dot <= 0 || dot >= len(callee)-1 {
		return Null, false, nil
	}
	receiverName := callee[:dot]
	method := callee[dot+1:]
	typeName, fieldName, ok := splitDottedTypeMember(receiverName)
	if !ok {
		return Null, false, nil
	}
	receiver, ok := builtinStaticField(typeName, fieldName)
	if !ok {
		return Null, false, nil
	}
	vm.noteEnumConstant(receiver)
	return vm.callValueMember(receiverName, receiver, method, args, result)
}

func sObjectTypeToken(objectName string) Value {
	token := Object("Schema.SObjectType")
	token.Fields["object"] = String(objectName)
	return token
}

// sObjectTypeDescribePropertyValue resolves the legacy describe-shorthand
// property access `Schema.SObjectType.<Object>.<Property>` (e.g.
// `SObjectType.Account.Name`, `.Label`, `.KeyPrefix`). In Apex this shorthand
// yields a DescribeSObjectResult, so its scalar properties are readable as
// fields. The describe value stores these under camelCase keys, which is the
// PascalCase Apex property name with a lowercased first letter.
func (vm *VM) sObjectTypeDescribePropertyValue(objectName, property string) (Value, bool) {
	property = strings.TrimSpace(property)
	if property == "" {
		return Null, false
	}
	resolvedName, definition, ok := vm.describeObjectDefinition(objectName)
	if !ok {
		return Null, false
	}
	describe := overlaySObjectDescribe(vm.describeSObjectValue(resolvedName, definition), "", "")
	key := strings.ToLower(property[:1]) + property[1:]
	switch key {
	case "name", "label", "labelPlural", "keyPrefix", "custom", "customSetting",
		"feedEnabled", "mergeable", "mruEnabled", "undeletable", "deprecatedAndHidden":
		if value, exists := describe.Fields[key]; exists {
			return value, true
		}
	}
	return Null, false
}

func sObjectFieldToken(objectName, fieldName string) Value {
	token := Object("Schema.SObjectField")
	token.Fields["object"] = String(objectName)
	token.Fields["field"] = String(fieldName)
	token.Fields["Name"] = String(fieldName)
	token.Fields["name"] = String(fieldName)
	return token
}

func (vm *VM) sObjectFieldToken(objectName, fieldName string) Value {
	if vm == nil {
		return sObjectFieldToken(objectName, fieldName)
	}
	return sObjectFieldToken(objectName, vm.describeFieldNameOn(objectName, fieldName))
}

func sObjectFieldTokenFromField(objectName string, field storage.Field) Value {
	fieldName := field.APIName
	token := sObjectFieldToken(objectName, fieldName)
	label := field.Label
	if label == "" {
		label = fieldName
	}
	token.Fields["label"] = String(label)
	return token
}

func (vm *VM) sObjectFieldTokenFromField(objectName string, field storage.Field) Value {
	fieldName := field.APIName
	token := vm.sObjectFieldToken(objectName, fieldName)
	label := field.Label
	if label == "" {
		label = fieldName
	}
	token.Fields["label"] = String(label)
	return token
}

func (vm *VM) lookupPath(root Value, parts []string) (Value, error) {
	return vm.lookupPathFromHop(root, parts, 0)
}

// lookupPathFromHop resolves parts below root. hops counts the dotted
// segments already consumed before root, so a null SObject member reached
// through "this.member" behaves like one reached through "holder.member".
func (vm *VM) lookupPathFromHop(root Value, parts []string, hops int) (Value, error) {
	current := root
	for i, part := range parts {
		if vm.currentMethod.SourceContextBound && vm.currentMethod.Namespace != "" || !vm.currentMethod.SourceContextBound && vm.currentMethod.ClassName != "" {
			part = vm.packageTwinFieldName(current, part)
		}
		// Publishing identity is not a readable event Id.
		if vm.hasPlatformEventMetadata(current.Type) && strings.EqualFold(part, "Id") {
			if _, published := current.Fields[sobjectPublishedEventIDField]; published {
				return Null, newExceptionError("SObjectException", "Invalid field Id")
			}
		}
		if current.Kind == ValueNull {
			if vm.isSObjectLikeType(current.Type) {
				if isRelationshipNull(current) || i+hops > 0 {
					// Native shapemisc_capture cs2 c02-c04, d01: Id of a null SObject
					// member read through a dotted chain throws; other fields read
					// as null or their default.
					if !isRelationshipNull(current) && strings.EqualFold(part, "Id") {
						return Null, newNullDereferenceError("while accessing " + strings.Join(parts[:i+1], "."))
					}
					if value, ok := vm.relationshipNullFieldAccessValue(current.Type, part); ok {
						current = value
						continue
					}
					if isRelationshipNull(current) {
						return Null, nil
					}
					return Null, newNullDereferenceError("while accessing " + strings.Join(parts[:i+1], "."))
				} else {
					return Null, newNullDereferenceError("while accessing " + strings.Join(parts[:i+1], "."))
				}
			} else {
				return Null, newNullDereferenceError("while accessing " + strings.Join(parts[:i+1], "."))
			}
		}
		if current.Kind == ValueList {
			if len(current.Coll.GetList()) == 0 {
				return Null, vm.emptySObjectQueryError(current)
			}
			if len(current.Coll.GetList()) > 1 {
				if element, ok := collectionElementType(current.Type); ok && vm.isSObjectLikeType(element) {
					return Null, newExceptionError("QueryException", "List has more than 1 row for assignment to SObject")
				}
				return Null, fmt.Errorf("cannot access %s on list", part)
			}
			current = current.Coll.GetList()[0]
		}
		if current.Kind != ValueObject {
			if current.Kind == ValueMap {
				switch part {
				case "values":
					current = mapValuesList(current)
					continue
				case "keySet":
					out := Set()
					for _, rawKey := range orderedValueMapKeys(current) {
						out.SetSet(append(out.Coll.GetSet(), mapStoredKey(current, rawKey)))
					}
					if keyType, _, ok := mapTypeArgs(current.Type); ok {
						out.Type = "Set<" + keyType + ">"
					}
					current = out
					continue
				}
			}
			return Null, fmt.Errorf("cannot access %s on %s", part, current.Kind)
		}
		switch current.Type {
		case "Schema.DescribeSObjectResult", "Schema.DescribeFieldResult":
			if describeReceiver(current) {
				if strings.EqualFold(current.Type, "Schema.DescribeSObjectResult") && strings.EqualFold(part, "childRelationships") {
					children, err := vm.describeChildRelationshipsForDescribe(&current)
					if err != nil {
						return Null, err
					}
					current = children
					continue
				}
				var list string
				switch {
				case strings.EqualFold(part, "recordTypeInfos"):
					list = "recordTypeInfos"
				case strings.EqualFold(part, "picklistValues"):
					list = "picklistValues"
				case strings.EqualFold(part, "referenceTo"):
					list = "referenceTo"
				}
				if list != "" && current.Fields[list].Kind == ValueList {
					current = vm.describeCollection(current, list)
					continue
				}
			}
		case "Schema.SObjectType":
			objectValue, ok := current.Fields["object"]
			if !ok || objectValue.Kind != ValueString {
				return Null, fmt.Errorf("Schema.SObjectType token missing object")
			}
			if strings.EqualFold(part, "SObjectType") {
				continue
			}
			if strings.EqualFold(part, "fields") {
				objectName := objectValue.Text
				objectName, definition, ok := vm.describeObjectDefinition(objectName)
				if !ok {
					return Null, fmt.Errorf("Schema.SObjectType.fields unknown object %s", objectName)
				}
				describe := vm.describeSObjectValue(objectName, definition)
				current = describe.Fields["fields"]
				continue
			}
			if strings.EqualFold(part, "fieldSets") {
				objectName := objectValue.Text
				objectName, definition, ok := vm.describeObjectDefinition(objectName)
				if !ok {
					return Null, fmt.Errorf("Schema.SObjectType.fieldSets unknown object %s", objectName)
				}
				describe := vm.describeSObjectValue(objectName, definition)
				current = describe.Fields["fieldSets"]
				continue
			}
			if value, ok := vm.sObjectTypeDescribePropertyValue(objectValue.Text, part); ok {
				current = value
				continue
			}
			// Qualified Schema.Object.Field paths reach this type token before
			// the full field-token lookup. Keep describe properties above, and
			// resolve only fields present in the object's schema here.
			if objectName, definition, ok := vm.describeObjectDefinition(objectValue.Text); ok {
				if fieldName, found := vm.resolveFieldName(definition, part); found {
					if field, present := definition.Fields[fieldName]; present {
						current = vm.sObjectFieldTokenFromField(objectName, field)
						continue
					}
				}
			}
		case "Schema.SObjectFieldMap":
			mapValue, ok := vm.privateDescribeFieldMap(current)
			if !ok || mapValue.Kind != ValueMap {
				return Null, fmt.Errorf("Schema.SObjectFieldMap is missing map")
			}
			if value, ok := mapValue.Coll.GetMap()[mapKey(String(part))]; ok {
				current = value
				continue
			}
			if value, ok := mapValue.Coll.GetMap()[mapKey(String(strings.ToLower(part)))]; ok {
				current = value
				continue
			}
			if objectName, ok := sObjectFieldMapObjectName(mapValue); ok {
				if field, known := vm.sourcePermissionToken(objectName, part); known {
					current = vm.sObjectFieldTokenFromField(objectName, field)
					continue
				}
			}
			current = Null
			continue
		case "Schema.SObjectTypeFieldSets", "Schema.FieldSetMap":
			mapValue, ok := current.Fields["map"]
			if !ok || mapValue.Kind != ValueMap {
				return Null, fmt.Errorf("Schema.FieldSetMap is missing map")
			}
			if value, ok := mapValue.Coll.GetMap()[mapKey(String(part))]; ok {
				current = privateDescribeFieldSet(value)
				continue
			}
			if value, ok := mapValue.Coll.GetMap()[mapKey(String(strings.ToLower(part)))]; ok {
				current = privateDescribeFieldSet(value)
				continue
			}
			current = Null
			continue
		case "Schema.RecordTypeInfo", "RecordTypeInfo":
			key := strings.ToLower(part)
			switch key {
			case "active", "available", "defaultrecordtypemapping", "developername", "master", "name", "recordtypeid":
				if value, ok := current.Fields[key]; ok {
					current = value
					continue
				}
			}
		}
		if value, ok := vm.flowInterviewMember(current, part); ok {
			current = value
			continue
		}
		currentType := runtimeObjectType(current)
		if strings.EqualFold(currentType, "FieldDefinition") && strings.EqualFold(part, "EntityDefinition") {
			if err := vm.unqueriedSObjectFieldError(current, part, false); err != nil {
				return Null, err
			}
		}
		if current.Text != "" {
			switch {
			case strings.EqualFold(part, "name"):
				if value, handled, err := vm.callEnumMember(current, "name", nil); handled || err != nil {
					current = value
					continue
				}
			case strings.EqualFold(part, "ordinal"):
				if value, handled, err := vm.callEnumMember(current, "ordinal", nil); handled || err != nil {
					current = value
					continue
				}
			}
		}
		if current.Fields[sobjectModifiedSinceQueryField].Bool && vm.legacyModifiedQueryCanReadNull(current, vm.resolveSObjectFieldName(current.Type, part)) {
			current = Null
			continue
		}
		if field, owner, ok := vm.lookupPathField(current, part); ok {
			if err := vm.checkFieldAccess(owner, field.Access, part, field.Modifiers); err != nil {
				return Null, err
			}
			if field.Getter != nil && vm.isCurrentGetter(field.Getter) {
				if _, value, ok := objectFieldValue(current, sourcePropertyStorageName(field, field.Name)); ok {
					current = vm.currentGetterStoredValue(owner, field, value)
					continue
				}
				if _, value, ok := objectFieldValue(current, part); ok {
					current = vm.currentGetterStoredValue(owner, field, value)
					continue
				}
				current = Null
				continue
			}
			if field.Getter != nil && !field.HasSetter && !current.jsonDecodedPropertyBacking {
				if _, value, ok := objectFieldValue(current, sourcePropertyStorageName(field, field.Name)); ok && value.Kind != ValueNull {
					current = value
					continue
				}
			}
			if field.Getter != nil {
				value, err := vm.callGetter(owner, field, current)
				if err != nil {
					return Null, err
				}
				current = value
				continue
			}
			if _, value, ok := vm.instanceFieldValue(current, owner, field); ok {
				if relationship, isRelationship := vm.typedParentRelationshipFieldValue(current, field.Name, value); isRelationship {
					current = relationship
					continue
				}
				value = coerceRawRecordTypeDefaultTokenRuntimeValue(field.Name, value)
				if definition, fieldDef, exists := vm.sObjectFieldDefinition(current.Type, field.Name); exists {
					value = vm.savedPlaces(current, value, coerceReadSchemaFieldIdentity(current, value, fieldDef), fieldDef)
					if !current.classInstance {
						value = coerceDottedSObjectBooleanNull(current, value, field.Name, definition, fieldDef)
					}
				}
				value = vm.datetimeFieldReadValue(owner, field, value)
				current = value
				continue
			}
			if _, value, ok := objectFieldValue(current, part); ok {
				if relationship, isRelationship := vm.typedParentRelationshipFieldValue(current, part, value); isRelationship {
					current = relationship
					continue
				}
				value = coerceRawRecordTypeDefaultTokenRuntimeValue(part, value)
				if definition, fieldDef, exists := vm.sObjectFieldDefinition(current.Type, part); exists {
					value = vm.savedPlaces(current, value, coerceReadSchemaFieldIdentity(current, value, fieldDef), fieldDef)
					if !current.classInstance {
						value = coerceDottedSObjectBooleanNull(current, value, part, definition, fieldDef)
					}
				}
				value = vm.datetimeFieldReadValue(owner, field, value)
				current = value
				continue
			}
			if canonical := vm.resolveSObjectFieldName(current.Type, field.Name); canonical != field.Name {
				if _, value, ok := objectFieldValue(current, canonical); ok {
					if relationship, isRelationship := vm.typedParentRelationshipFieldValue(current, canonical, value); isRelationship {
						current = relationship
						continue
					}
					value = coerceRawRecordTypeDefaultTokenRuntimeValue(canonical, value)
					if definition, fieldDef, exists := vm.sObjectFieldDefinition(current.Type, canonical); exists {
						value = vm.savedPlaces(current, value, coerceReadSchemaFieldIdentity(current, value, fieldDef), fieldDef)
						if !current.classInstance {
							value = coerceDottedSObjectBooleanNull(current, value, canonical, definition, fieldDef)
						}
					}
					value = vm.datetimeFieldReadValue(owner, field, value)
					current = value
					continue
				}
			}
			if vm.isSObjectLikeType(current.Type) {
				canonical := vm.resolveSObjectFieldName(current.Type, part)
				if value, ok := vm.missingSObjectFieldValue(current, canonical); ok {
					if value.Kind == ValueNull && i < len(parts)-1 {
						if shell, hasShell := vm.missingParentShell(current, canonical, parts[i+1]); hasShell {
							value = shell
						}
					}
					current = value
					continue
				}
			}
			current = Null
			continue
		}
		if value, ok := vm.generatedPlatformInstanceField(current, part); ok {
			current = value
			continue
		}
		canonicalPart := vm.resolveSObjectFieldName(current.Type, part)
		_, value, ok := vm.sObjectTwinAwareFieldValue(current, canonicalPart)
		if actualName, childValue, hasChild := vm.loadedChildRelationshipValue(current, canonicalPart); hasChild {
			canonicalPart = actualName
			value = childValue
			ok = true
		} else if !ok && canonicalPart != part {
			_, value, ok = vm.sObjectTwinAwareFieldValue(current, part)
		}
		if !ok || (!isSObjectSystemField(canonicalPart) && !isParentProjectionSObject(current)) {
			if err := vm.unqueriedSObjectFieldError(current, canonicalPart, false); err != nil {
				return Null, err
			}
		}
		if ok && value.Kind == ValueNull && value.Runtime == sharingHiddenParentNullRuntime {
			// Preserve the projection boundary before field coercion can erase
			// its marker and rebuild a shell from the retained foreign key.
			current = value
			continue
		}
		if ok {
			if relationship, isRelationship := vm.typedParentRelationshipFieldValue(current, canonicalPart, value); isRelationship {
				current = relationship
				continue
			}
			value = coerceRawRecordTypeDefaultTokenRuntimeValue(canonicalPart, value)
			definition, fieldDef, hasField := vm.sObjectFieldDefinition(current.Type, canonicalPart)
			if value.Kind != ValueList && !declaredSObjectColumn(definition, canonicalPart) {
				if relationshipType, hasChildRelationship := vm.jsonSObjectChildRelationshipType(current.Type, canonicalPart); hasChildRelationship && !vm.sObjectParentRelationshipField(current.Type, canonicalPart) {
					children := List()
					children.Type = relationshipType
					current = vm.childFieldRows(children)
					continue
				}
			}
			if value.Kind == ValueList && vm.sObjectChildRelationshipField(current.Type, canonicalPart) {
				value = vm.childFieldRows(value)
			}
			// A queried custom compound is a snapshot: later component edits do
			// not change it (address_location_review DML_COMPONENT_AFTER_COMPOUND).
			// No native row covers standard compounds, which keep following
			// their components.
			if value.Kind == ValueObject && value.Runtime == "System.Address" && hasSuffixFold(canonicalPart, "__c") {
				current = value
				continue
			}
			if addressValue, hasAddress := vm.sObjectCompoundAddressValue(current, canonicalPart); hasAddress {
				value = addressValue
				current = value
				continue
			}
			if hasField {
				value = vm.savedPlaces(current, value, coerceReadSchemaFieldIdentity(current, value, fieldDef), fieldDef)
				value = coerceDottedSObjectBooleanNull(current, value, canonicalPart, definition, fieldDef)
				// Preserve the supplied COUNT and SUM snapshot on trigger records
				// (review_round7: a mixed upsert's parent trigger reads the held
				// values in memory). MIN and MAX never had a live read path.
				triggerCountSnapshot := isTriggerSObject(current) && (strings.EqualFold(fieldDef.SummaryOperation, "count") || strings.EqualFold(fieldDef.SummaryOperation, "sum"))
				if fieldDef.Type == storage.FieldSummary && !triggerCountSnapshot && !isExplicitSObjectField(current, canonicalPart) && !vm.queriedSObjectFieldsIncludes(current, canonicalPart) {
					if summaryValue, hasSummary := vm.evaluateSummaryField(current, fieldDef); hasSummary {
						value = vmValueFromStorage(summaryValue)
						current = value
						continue
					}
				}
			}
		}
		if ok && value.Kind == ValueNull {
			if i < len(parts)-1 {
				if shell, hasShell := vm.missingParentShell(current, canonicalPart, parts[i+1]); hasShell && shell.Kind == ValueObject {
					current = shell
					continue
				}
			}
			if isExplicitSObjectField(current, canonicalPart) {
				if typedNull, hasTypedNull := vm.explicitParentRelationshipNullValue(current, canonicalPart); hasTypedNull {
					current = typedNull
					continue
				}
				current = value
				continue
			}
			if definition, fieldDef, exists := vm.sObjectFieldDefinition(current.Type, canonicalPart); exists && fieldDef.Type == storage.FieldReference {
				if lookupID, hasLookupID := vm.lookupIDFromLoadedParentRelationship(current, definition, canonicalPart); hasLookupID {
					value = lookupID
					current = value
					continue
				}
			}
			if relationshipValue, hasRelationship := vm.parentRelationshipValue(current, canonicalPart); hasRelationship {
				value = relationshipValue
				if value.Kind == ValueNull && i < len(parts)-1 {
					if shell, ok := vm.missingParentShell(current, canonicalPart, parts[i+1]); ok {
						value = shell
					}
				}
			}
		}
		if !ok {
			if value, hasComponentExpression := componentApexExpressionValue(current, part); hasComponentExpression {
				current = value
				continue
			}
			if value, ok := vm.missingSObjectFieldValue(current, canonicalPart); ok {
				if value.Kind == ValueNull && i < len(parts)-1 {
					if shell, hasShell := vm.missingParentShell(current, canonicalPart, parts[i+1]); hasShell {
						value = shell
					}
				}
				current = value
				continue
			}
			if isCustomFieldOrRelationshipType(current.Type) {
				current = Null
				continue
			}
			if looksManagedQualifiedType(current.Type) {
				value = managedPassiveFieldDefault(part)
				if current.Fields == nil {
					current.Fields = make(map[string]Value)
				}
				vm.heapFieldChange(current, part, value)
				current.Fields[part] = value
				current = value
				continue
			}
			if componentApexRuntimeType(current.Type) {
				current = Null
				continue
			}
			if strings.EqualFold(runtimeObjectType(current), "AggregateResult") {
				// AggregateResult is a dynamic projection type. Salesforce returns
				// null for an unprojected field (for example Id) rather than
				// treating the field access as a local unknown-member error.
				current = Null
				continue
			}
			return Null, fmt.Errorf("unknown field %q on %s", part, currentType)
		}
		current = value
	}
	return current, nil
}

func componentApexExpressionValue(value Value, field string) (Value, bool) {
	if value.Kind != ValueObject || !componentApexRuntimeType(value.Type) {
		return Null, false
	}
	expressions, ok := value.Fields["expressions"]
	if !ok || expressions.Kind != ValueObject {
		return Null, false
	}
	_, out, ok := objectFieldValue(expressions, field)
	return out, ok
}

// Only a direct child field can supply a single record. getSObjects returns a list.
func (vm *VM) childFieldRows(rows Value) Value {
	rows = vm.childRowsRead(rows)
	rows.listOrigin = childFieldExpression
	return rows
}

// childRowsRead gives a program the child rows of a record: for each read, also
// through getSObjects, a new list of the same rows, whatever made the record. A
// member that changes the list or an element of it leaves the record as it was; a
// field of a row changes for every list that has the row. The list belongs to
// the program from the start, so no change of it is carried back to the record.
//
// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfChildRowsT.run istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) childRowsRead(rows Value) Value {
	rows = shallowCopyListValue(rows)
	vm.ownCollection(&rows)
	return rows
}

func shallowCopyListValue(value Value) Value {
	out := value
	out.Ref = newValueRef()
	if value.Coll.GetList() != nil {
		out.SetList(append([]Value(nil), value.Coll.GetList()...))
	}
	out.partFrom(value)
	return out
}

// A declared scalar column can share its name with a loaded child list.
func declaredSObjectColumn(definition storage.ObjectDefinition, name string) bool {
	kind := definition.Fields[name].Type
	return kind != "" && kind != storage.FieldAny
}

func (vm *VM) sObjectChildRelationshipField(typeName, field string) bool {
	_, ok := vm.jsonSObjectChildRelationshipType(typeName, field)
	return ok
}

func (vm *VM) sObjectParentRelationshipField(typeName, field string) bool {
	if vm == nil || vm.Org == nil || strings.TrimSpace(typeName) == "" || strings.TrimSpace(field) == "" {
		return false
	}
	_, ok := vm.parentRelationshipField(typeName, field)
	return ok
}

func (vm *VM) relationshipNullFieldAccessValue(typeName, field string) (Value, bool) {
	if relation, ok := vm.parentRelationshipForName(Object(typeName), field); ok {
		return vm.parentRelationshipTypedNull(relation), true
	}
	_, fieldDef, ok := vm.sObjectFieldDefinition(typeName, field)
	if !ok {
		return Null, false
	}
	if defaultValue, ok := storage.DefaultValueForField(fieldDef); ok {
		return vmValueFromStorage(defaultValue), true
	}
	if fieldDef.Type == storage.FieldBoolean {
		return Bool(false), true
	}
	return storageFieldNullValue(fieldDef), true
}

func (vm *VM) explicitParentRelationshipNullValue(receiver Value, relationshipName string) (Value, bool) {
	if _, ok := vm.parentRelationshipForName(receiver, relationshipName); !ok {
		return Null, false
	}
	value, ok := vm.parentRelationshipValue(receiver, relationshipName)
	if !ok || value.Kind != ValueNull {
		return Null, false
	}
	return value, true
}

func (vm *VM) addQueriedRelationshipFieldToPopulatedMap(out *Value, receiver Value, fieldPath string) {
	if out == nil || out.Kind != ValueMap || strings.TrimSpace(fieldPath) == "" {
		return
	}
	parts := strings.Split(fieldPath, ".")
	if len(parts) < 2 {
		return
	}
	relationshipName := strings.TrimSpace(parts[0])
	if relationshipName == "" || strings.EqualFold(relationshipName, "object") || isInternalSObjectField(relationshipName) {
		return
	}
	if actual, loaded, ok := objectFieldValue(receiver, relationshipName); ok {
		if loaded.Kind != ValueObject {
			return
		}
		relationshipName = actual
	} else if _, queried := receiver.Fields[sobjectQueriedFieldsField]; queried {
		return
	}
	encodedRelationship := mapKey(String(relationshipName))
	relationshipValue := Null
	if existing, ok := out.Coll.GetMap()[encodedRelationship]; ok && existing.Kind == ValueObject {
		relationshipValue = existing
	} else if _, loaded, ok := objectFieldValue(receiver, relationshipName); ok && loaded.Kind == ValueObject {
		relationshipValue = loaded
	} else if shell, ok := vm.parentRelationshipShell(receiver, relationshipName); ok {
		relationshipValue = shell
	}
	if relationshipValue.Kind != ValueObject {
		return
	}
	current := relationshipValue
	for i := 1; i < len(parts); i++ {
		segment := strings.TrimSpace(parts[i])
		if segment == "" {
			return
		}
		if i == len(parts)-1 {
			if _, _, ok := objectFieldValue(current, segment); !ok {
				vm.heapFieldChange(current, segment, Null)
				current.Fields[segment] = Null
			}
			break
		}
		_, child, ok := objectFieldValue(current, segment)
		if !ok || child.Kind != ValueObject {
			child = Object(segment)
			vm.heapFieldChange(current, segment, child)
			current.Fields[segment] = child
		}
		current = child
	}
	out.Coll.GetMap()[encodedRelationship] = relationshipValue
	if out.Coll.GetMapKeys() == nil {
		out.SetMapKeys(make(map[string]Value))
	}
	out.Coll.GetMapKeys()[encodedRelationship] = String(relationshipName)
	if !containsString(out.Coll.GetMapOrder(), encodedRelationship) {
		out.AddMapOrder(encodedRelationship)
	}
}

func (vm *VM) isCurrentGetter(getter *Method) bool {
	if getter == nil || vm.currentMethod.Name == "" {
		return false
	}
	if getter.ClassName != "" && vm.currentMethod.ClassName != "" && !strings.EqualFold(getter.ClassName, vm.currentMethod.ClassName) {
		return false
	}
	if strings.EqualFold(getter.Name, vm.currentMethod.Name) {
		return true
	}
	return hasSuffixFold(vm.currentMethod.Name, "."+strings.ToLower(getter.Name))
}

// datetimeFieldReadValue preserves the declared overload view without changing
// the stored value, runtime type, or reference identity.
func (vm *VM) datetimeFieldReadValue(owner string, field Field, value Value) Value {
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Datetime") {
		fieldType := vm.resolveTypeNameInClass(owner, field.Type)
		canonicalType := canonicalRuntimePlatformType(fieldType)
		if strings.EqualFold(canonicalType, "Object") || strings.EqualFold(canonicalType, "Datetime") {
			value.Static = fieldType
		}
	}
	return value
}

func (vm *VM) currentGetterStoredValue(owner string, field Field, value Value) Value {
	fieldType := vm.resolveTypeNameInClass(owner, field.Type)
	if strings.TrimSpace(fieldType) == "" || value.Kind == ValueNull {
		return value
	}
	if _, err := vm.coerceAssignable(fieldType, value); err == nil {
		return value
	}
	return defaultValue(field.Type, field.InitialValue)
}

func (vm *VM) assign(name string, value Value) error {
	return vm.assignValue(name, value, true)
}

// Receiver and DML result stores mutate a reference without rebinding the local.
func (vm *VM) assignValue(name string, value Value, rebind bool) error {
	return vm.assignValueAfterInsertion(name, value, rebind, nil)
}

func (vm *VM) assignValueAfterInsertion(name string, value Value, rebind bool, insertion *scalarInsertionWriteback) error {
	value = plainNull(value)
	if rebind && vm.activeTrigger != nil {
		if field, ok := vm.qualifiedTriggerVariable(name); ok {
			for hidden := range vm.triggerHidden.values {
				if strings.EqualFold(field, hidden) {
					vm.triggerHidden.values[hidden] = vm.triggerReceiver()
					return nil
				}
			}
			if actual, found := vm.lookupGlobalName(field); found {
				vm.storeHeapLocal(actual, vm.triggerReceiver())
				return nil
			}
		}
		if _, ok, err := vm.triggerAccessor(name, "set", []Value{value}); ok {
			return err
		}
	}
	if actual, ok := vm.lookupGlobalName(name); ok {
		initialized, final := vm.finalLocals[actual]
		if rebind && final && initialized {
			// source syntax and version rules C094/F02/F07/F08/F10: this raw error bypasses Apex catches.
			err := &RuntimeError{Type: "System.FinalException", Message: "Final variable has already been initialized"}
			if vm.toolingExecuteAnonymous && vm.currentMethod.Name == "" && vm.hasStatement {
				err.anonymousFailureLine = vm.currentStatement.Line
			}
			return err
		}
		if typeName := vm.VarTypes[actual]; typeName != "" {
			coerced, err := vm.coerceAssignable(typeName, value)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			value = coerced
			value.Static = typeName
		}
		vm.storeHeapLocal(actual, value)
		if rebind && final {
			vm.finalLocals[actual] = true
		}
		return nil
	}
	if frame, types, actual, ok := vm.outerLocal(name); ok {
		if typeName := types[actual]; typeName != "" {
			coerced, err := vm.coerceAssignable(typeName, value)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			value = coerced
			value.Static = typeName
		}
		frame[actual] = value
		return nil
	}
	if ok, err := vm.assignRestContextField(name, value); ok || err != nil {
		return err
	}
	root, tail, dotted := strings.Cut(name, ".")
	parts := []string{root}
	if dotted {
		if strings.Contains(tail, ".") {
			parts = strings.Split(name, ".")
		} else {
			parts = []string{root, tail}
		}
	}
	if receiver, ok, err := vm.triggerPathRoot(parts); ok {
		if err != nil {
			return err
		}
		return vm.assignPathWithWriteback(receiver, parts[2:], value, nil, insertion)
	}
	if len(parts) > 1 {
		if strings.EqualFold(parts[0], "super") {
			if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject {
				if len(parts) == 2 {
					if field, owner, ok := vm.lookupSuperField(parts[1]); ok {
						actualName := field.Name
						if actualName == "" {
							actualName = parts[1]
						}
						if err := vm.checkFieldAccess(owner, field.Access, actualName, field.Modifiers); err != nil {
							return err
						}
						fieldType := vm.resolveTypeNameInClass(owner, field.Type)
						coerced, err := vm.coerceAssignable(fieldType, value)
						if err != nil {
							return fmt.Errorf("%s.%s: %w", owner, actualName, err)
						}
						storageName := vm.objectFieldSlot(this, owner, field)
						vm.setObjectFieldValue(&this, storageName, coerced)
						vm.Globals["this"] = this
						return nil
					}
				} else if root, found, err := vm.readSuperField(this, parts[1]); found {
					if err != nil {
						return err
					}
					return vm.assignPath(root, parts[2:], value)
				}
				return vm.assignPath(this, parts[1:], value)
			}
		}
		// A dotted target mutates the result of the getter. A receiver
		// writeback has already evaluated it.
		if vm.activeTrigger != nil && rebind {
			if receiver, ok, err := vm.triggerAccessor(parts[0], "get", nil); ok {
				if err != nil {
					return err
				}
				return vm.assignPathWithWriteback(receiver, parts[1:], value, nil, insertion)
			}
		}
		if rootName, ok := vm.lookupGlobalName(parts[0]); ok {
			root := fieldReceiver(vm.Globals[rootName], vm.VarTypes[rootName])
			if rootName == "this" {
				root = vm.thisReceiver(root)
			}
			if len(parts) == 2 && insertion != nil {
				return vm.assignPathWithWriteback(root, parts[1:], value, nil, insertion)
			}
			return vm.assignPath(root, parts[1:], value)
		}
		if frame, types, actual, ok := vm.outerLocal(parts[0]); ok {
			return vm.assignPath(fieldReceiver(frame[actual], types[actual]), parts[1:], value)
		}
		if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.hidesInstanceField(vm.currentClass, parts[0]) && !vm.readsClassStatic(this, parts) {
			if root, field, owner, ok := vm.lookupThisFieldRoot(this, parts[0]); ok {
				if err := vm.checkFieldAccess(owner, field.Access, field.Name, field.Modifiers); err != nil {
					return err
				}
				if field.Getter != nil {
					var err error
					root, err = vm.callGetter(owner, field, this)
					if err != nil {
						return err
					}
				}
				return vm.assignPath(root, parts[1:], value)
			}
		}
		if vm.currentClass != "" {
			if field, owner, ok := vm.staticPathRootFor(parts, !rebind); ok {
				if err := vm.checkFieldAccess(owner, field.Access, parts[0], field.Modifiers); err != nil {
					return err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, parts[0], vm.currentMethod.Dependency)
				root := field.Value
				if field.Getter != nil {
					var err error
					root, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return err
					}
				}
				return vm.assignPath(root, parts[1:], value)
			}
		}
		if len(parts) > 2 {
			preferDependency := vm.currentMethod.Dependency || vm.classMemberReferenceUsesExplicitNamespace(strings.Join(parts[:2], "."), parts[0])
			if field, owner, ok := vm.lookupStaticFieldForReceiver(parts[0], parts[1], preferDependency); ok {
				if err := vm.checkFieldAccess(owner, field.Access, parts[1], field.Modifiers); err != nil {
					return err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, parts[1], preferDependency)
				root := field.Value
				if field.Getter != nil {
					var err error
					root, err = vm.callGetter(owner, field, Null)
					if err != nil {
						return err
					}
				}
				return vm.assignPath(root, parts[2:], value)
			}
		}
		if className, memberName, ok := vm.splitStaticFieldMember(name); ok {
			preferDependency := vm.classMemberReferenceUsesExplicitNamespace(name, className)
			if field, owner, ok := vm.lookupStaticFieldForReceiver(className, memberName, preferDependency); ok {
				if err := vm.checkFieldAccess(owner, field.Access, memberName, field.Modifiers); err != nil {
					return err
				}
				if err := vm.ensureClassInitialized(owner); err != nil {
					return err
				}
				field, _, _ = vm.lookupStaticFieldForReceiver(owner, memberName, preferDependency)
				if err := vm.finalFieldWrite(field, owner, Null, field.Value, value, rebind); err != nil {
					return err
				}
				fieldType := vm.resolveTypeNameInClass(owner, field.Type)
				coerced, err := vm.coerceAssignable(fieldType, value)
				if err != nil {
					return fmt.Errorf("%s.%s: %w", owner, memberName, err)
				}
				value = coerced
				if field.Setter != nil {
					storageName := staticFieldStorageName(memberName, field)
					key := owner + "." + storageName
					if vm.activeSetters[key] > 0 && vm.isCurrentGetter(field.Setter) {
						class, _ := vm.classEntry(owner)
						vm.writeStaticFieldValue(owner, memberName, class, field, value)
						return nil
					}
					vm.activeSetters[key]++
					defer func() {
						vm.activeSetters[key]--
						if vm.activeSetters[key] == 0 {
							delete(vm.activeSetters, key)
						}
					}()
					_, err := vm.callMethod(*field.Setter, []Value{value}, resultForLookup())
					if err != nil {
						return vm.staticSetterReentryError(key, err)
					}
					if vm.isCurrentGetter(field.Getter) {
						class, _ := vm.classEntry(owner)
						vm.writeStaticFieldValue(owner, memberName, class, field, value)
					}
					return nil
				}
				class, _ := vm.classEntry(owner)
				vm.writeStaticFieldAfterInsertion(owner, memberName, class, field, value, insertion)
				return nil
			}
		}
	}
	if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.hidesInstanceField(vm.currentClass, name) {
		if this.Fields == nil {
			this.Fields = make(map[string]Value)
		}
		if actualName, _, ok := objectFieldValue(this, name); ok {
			if def, owner, ok := vm.lookupPathField(vm.thisReceiver(this), actualName); ok {
				if !plainInstanceField(def) {
					insertion = nil
				}
				actualName = sourcePropertyStorageName(def, actualName)
				if err := vm.checkFieldAccess(owner, def.Access, name, def.Modifiers); err != nil {
					return err
				}
				actualName = vm.fieldWriteSlot(this, owner, def, actualName)
				if err := vm.finalFieldWrite(def, owner, this, storedOwnField(this, actualName), value, rebind); err != nil {
					return err
				}
				fieldType := vm.resolveTypeNameInClass(owner, def.Type)
				coerced, err := vm.coerceAssignable(fieldType, value)
				if err != nil {
					return fmt.Errorf("%s.%s: %w", this.Type, name, err)
				}
				value = coerced
				if def.Setter != nil {
					if vm.isCurrentGetter(def.Getter) {
						vm.setObjectFieldValue(&this, actualName, value)
						vm.Globals["this"] = this
						return nil
					}
					key := activeInstanceSetterKey(owner, actualName, this)
					if vm.activeSetters[key] > 0 {
						vm.setObjectFieldValue(&this, actualName, value)
						vm.Globals["this"] = this
						return nil
					}
					vm.activeSetters[key]++
					defer func() {
						vm.activeSetters[key]--
						if vm.activeSetters[key] == 0 {
							delete(vm.activeSetters, key)
						}
					}()
					_, err := vm.callMethodWithReceiver(*def.Setter, this, []Value{value}, resultForLookup())
					if err != nil {
						return err
					}
					if vm.isCurrentGetter(def.Getter) {
						if updated, ok := vm.Globals["this"]; ok && updated.Kind == ValueObject {
							this = updated
						}
						vm.setObjectFieldValue(&this, actualName, value)
						vm.Globals["this"] = this
					}
					return nil
				}
			} else {
				insertion = nil
			}
			vm.setObjectFieldValueAfterInsertion(&this, actualName, value, insertion)
			vm.Globals["this"] = this
			return nil
		}
		if def, owner, ok := vm.lookupPathField(vm.thisReceiver(this), name); ok {
			actualName := def.Name
			if actualName == "" {
				actualName = name
			}
			actualName = sourcePropertyStorageName(def, actualName)
			if err := vm.checkFieldAccess(owner, def.Access, name, def.Modifiers); err != nil {
				return err
			}
			actualName = vm.fieldWriteSlot(this, owner, def, actualName)
			if err := vm.finalFieldWrite(def, owner, this, storedOwnField(this, actualName), value, rebind); err != nil {
				return err
			}
			fieldType := vm.resolveTypeNameInClass(owner, def.Type)
			coerced, err := vm.coerceAssignable(fieldType, value)
			if err != nil {
				return fmt.Errorf("%s.%s: %w", this.Type, name, err)
			}
			value = coerced
			if def.Setter != nil {
				if vm.isCurrentGetter(def.Getter) {
					vm.setObjectFieldValue(&this, actualName, value)
					vm.Globals["this"] = this
					return nil
				}
				key := activeInstanceSetterKey(owner, actualName, this)
				if vm.activeSetters[key] > 0 {
					vm.setObjectFieldValue(&this, actualName, value)
					vm.Globals["this"] = this
					return nil
				}
				vm.activeSetters[key]++
				defer func() {
					vm.activeSetters[key]--
					if vm.activeSetters[key] == 0 {
						delete(vm.activeSetters, key)
					}
				}()
				_, err := vm.callMethodWithReceiver(*def.Setter, this, []Value{value}, resultForLookup())
				if err != nil {
					return err
				}
				if vm.isCurrentGetter(def.Getter) {
					if updated, ok := vm.Globals["this"]; ok && updated.Kind == ValueObject {
						this = updated
					}
					vm.setObjectFieldValue(&this, actualName, value)
					vm.Globals["this"] = this
				}
				return nil
			}
			vm.setObjectFieldValue(&this, actualName, value)
			vm.Globals["this"] = this
			return nil
		}
	}
	if vm.currentClass != "" {
		if field, owner, ok := vm.lookupStaticFieldForReceiver(vm.currentClass, name, vm.currentMethod.Dependency); ok {
			if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
				return err
			}
			if err := vm.ensureClassInitialized(owner); err != nil {
				return err
			}
			field, _, _ = vm.lookupStaticFieldForReceiver(owner, name, vm.currentMethod.Dependency)
			if err := vm.finalFieldWrite(field, owner, Null, field.Value, value, rebind); err != nil {
				return err
			}
			fieldType := vm.resolveTypeNameInClass(owner, field.Type)
			coerced, err := vm.coerceAssignable(fieldType, value)
			if err != nil {
				return fmt.Errorf("%s.%s: %w", owner, name, err)
			}
			value = coerced
			if field.Setter != nil {
				storageName := staticFieldStorageName(name, field)
				key := owner + "." + storageName
				if vm.activeSetters[key] > 0 && vm.isCurrentGetter(field.Setter) {
					class, _ := vm.classEntry(owner)
					vm.writeStaticFieldValue(owner, name, class, field, value)
					return nil
				}
				vm.activeSetters[key]++
				defer func() {
					vm.activeSetters[key]--
					if vm.activeSetters[key] == 0 {
						delete(vm.activeSetters, key)
					}
				}()
				_, err := vm.callMethod(*field.Setter, []Value{value}, resultForLookup())
				if err != nil {
					return vm.staticSetterReentryError(key, err)
				}
				if vm.isCurrentGetter(field.Getter) {
					class, _ := vm.classEntry(owner)
					vm.writeStaticFieldValue(owner, name, class, field, value)
				}
				return nil
			}
			class, _ := vm.classEntry(owner)
			vm.writeStaticFieldAfterInsertion(owner, name, class, field, value, insertion)
			return nil
		}
	}
	return fmt.Errorf("unknown variable %q", name)
}

func (vm *VM) writeStaticFieldValue(owner, memberName string, class Class, field Field, value Value) {
	vm.writeStaticFieldAfterInsertion(owner, memberName, class, field, value, nil)
}

func (vm *VM) writeStaticFieldAfterInsertion(owner, memberName string, class Class, field Field, value Value, insertion *scalarInsertionWriteback) {
	if vm.sharedStaticClasses {
		if mutable, ok := vm.ensureMutableClass(owner); ok {
			class = mutable
			if current, found := vm.lookupClassStaticField(&class, memberName, false); found {
				field = current
			}
		}
	}
	previous := field.Value
	sameStaticCollection := sameStaticCollectionWriteback(previous, value)
	if !sameStaticCollection {
		vm.markCollectionRefsEscaped(value)
	}
	field.Value = value
	if class.StaticFields == nil {
		class.StaticFields = make(map[string]Field)
	}
	fieldKey := vm.staticFieldWritebackKey(owner, memberName, field)
	oldField, existed := class.StaticFields[fieldKey]
	flatHeap, listed := vm.heapStaticFlatOK, vm.staticHeapListed()
	class.StaticFields[fieldKey] = field
	if !existed {
		vm.noteStaticFieldNames(class)
		vm.dropTypeContexts() // They may say that no class has this field.
	}
	vm.storeStaticClassValue(class)
	if existed && oldField.Static && field.Static {
		if flatHeap {
			vm.repriceStaticScalar(class.StaticFields, oldField.Value, field.Value)
		}
		if listed && !vm.heapStaticFlatOK {
			vm.heapStaticListKept = vm.relistStaticHeapField(class.StaticFields, fieldKey, oldField.Value, field.Value)
		}
	}
	location := canonicalStaticFieldLocationForClass(class, owner, fieldKey)
	vm.replaceStaticValueRefsInField(previous, value, location)
	if insertion != nil && value.Kind == ValueList && field.Getter == nil && field.Setter == nil &&
		insertion.matches(previous, value) {
		index := vm.staticRefIndex()
		if index.known(value.Ref) && index.locations(value.Ref).contains(location) {
			insertion.staticListField = location
		}
	}
}

// missingParentError is what a write through a parent throws when the record has
// no value for it. A queried record throws for a parent that the query did not
// ask for. Every other record, also one with only the Id of the parent and one of
// a trigger, has null there. Nothing is written and no parent is made.
//
// NATIVE internal/apextest/testdata/conformance/record_cycle_clones/org.tsv CycT.writeThroughNullParent, CycT.writeThroughNullGrandParent istest 50.0, 62.0, 67.0, 68.0
func (vm *VM) missingParentError(record Value, name string, parts []string) error {
	if record.classInstance || !vm.isSObjectLikeType(record.Type) || !vm.sObjectParentRelationshipField(record.Type, name) {
		return nil
	}
	if _, queried := record.Fields[sobjectQueriedFieldsField]; queried && !dmlAccessibleSObject(record) && !isTriggerSObject(record) && !vm.queriedSObjectFieldsIncludes(record, name) {
		return newExceptionError("SObjectException", fmt.Sprintf("SObject row was retrieved via SOQL without querying the requested field: %s.%s", record.Type, vm.resolveSObjectFieldName(record.Type, name)))
	}
	return newNullDereferenceError("while assigning " + strings.Join(parts, "."))
}

func (vm *VM) assignPath(root Value, parts []string, value Value) error {
	return vm.assignPathWithStaticIndexDelta(root, parts, value, nil)
}

func (vm *VM) assignPathWithStaticIndexDelta(root Value, parts []string, value Value, delta *staticAliasIndexDelta) error {
	return vm.assignPathWithWriteback(root, parts, value, delta, nil)
}

func (vm *VM) assignPathWithWriteback(root Value, parts []string, value Value, delta *staticAliasIndexDelta, insertion *scalarInsertionWriteback) error {
	if len(parts) == 0 {
		return fmt.Errorf("empty assignment target")
	}
	value = plainNull(value)
	previousRoot := snapshotAlias(root)
	current := root
	previousLeaf := aliasSnapshot{}
	var previousLeafValue Value
	type pathParent struct {
		object Value
		field  string
	}
	parents := make([]pathParent, 0, len(parts)-1)
	propagate := func(updated Value) {
		vm.advanceMapPutParentContainment(delta, updated)
		skipScopePropagation := len(parents) == 0 && previousLeaf.valid() && vm.shouldElideRecordScopeWalk(previousLeafValue, updated)
		if previousLeaf.valid() {
			if !skipScopePropagation {
				vm.propagateAliasSnapshotToScopeWithMapPutParent(vm.Globals, previousLeaf, updated, delta)
			}
			vm.propagateAliasSnapshotToStaticsWithIndexDelta(previousLeaf, updated, delta)
		}
		// A direct field write has one snapshot, shared by the leaf and root.
		// Its aliases were just updated; a second pass repeats the same work.
		if len(parents) == 0 && previousLeaf.valid() && previousLeaf.ref == previousRoot.ref && previousLeaf.kind == previousRoot.kind {
			return
		}
		for i := len(parents) - 1; i >= 0; i-- {
			parent := parents[i]
			// In a ring the written object can be one of its own parents, and the
			// written field the one the path went through. It names another now.
			passed := parent.object.classInstance && parent.object.Ref == previousLeaf.ref && parent.object.Fields[parent.field].Ref != updated.Ref
			if parent.object.Kind == ValueObject && parent.object.Fields != nil && !passed {
				vm.setGraphFieldValue(&parent.object, parent.field, updated)
			}
			updated = parent.object
		}
		vm.propagateAliasSnapshotToScope(vm.Globals, previousRoot, updated)
		vm.propagateAliasSnapshotToStaticsWithIndexDelta(previousRoot, updated, delta)
	}
	for i, part := range parts[:len(parts)-1] {
		if current.Kind == ValueNull {
			return newNullDereferenceError("while assigning " + strings.Join(parts[:i+1], "."))
		}
		vm.privatizeSharedDescribeToken(&current)
		if current.Kind != ValueObject {
			return fmt.Errorf("cannot assign field %s on %s", part, current.Kind)
		}
		if field, owner, ok := vm.lookupPathField(current, part); ok {
			if err := vm.checkFieldAccess(owner, field.Access, part, field.Modifiers); err != nil {
				return err
			}
			if field.Getter != nil {
				next, err := vm.callGetter(owner, field, current)
				if err != nil {
					return err
				}
				if current.Ref != 0 {
					if refreshed, ok := vm.findValueByRef(current.Ref); ok {
						current = refreshed
					}
				}
				if next.Kind != ValueObject && next.Kind != ValueNull {
					return fmt.Errorf("unknown field %q on %s", part, current.Type)
				}
				actualName := field.Name
				if actualName == "" {
					actualName = part
				}
				actualName = sourcePropertyStorageName(field, actualName)
				parents = append(parents, pathParent{object: current, field: actualName})
				current = next
				continue
			}
			storageName := vm.objectFieldSlot(current, owner, field)
			if isInheritedInstanceFieldStorage(storageName) || isLexicalInstanceFieldStorage(storageName) || (plainInstanceField(field) && storageName != field.Name) || sourcePropertyStorageName(field, field.Name) != field.Name {
				_, next, _ := vm.instanceFieldValue(current, owner, field)
				if next.Kind != ValueObject && next.Kind != ValueNull {
					return fmt.Errorf("unknown field %q on %s", part, current.Type)
				}
				parents = append(parents, pathParent{object: current, field: storageName})
				current = next
				continue
			}
		}
		actualName := vm.resolveSObjectFieldName(current.Type, part)
		next, ok := current.Fields[actualName]
		if !ok {
			var resolved string
			resolved, next, ok = objectFieldValue(current, part)
			if ok {
				actualName = resolved
			}
		}
		if !ok || (next.Kind != ValueObject && next.Kind != ValueNull) {
			if generated, generatedOK := vm.generatedPlatformInstanceField(current, part); generatedOK && generated.Kind == ValueObject {
				vm.setGraphFieldValue(&current, part, generated)
				parents = append(parents, pathParent{object: current, field: part})
				current = generated
				continue
			}
			if !ok {
				if err := vm.missingParentError(current, part, parts); err != nil {
					return err
				}
			}
			return fmt.Errorf("unknown field %q on %s", part, current.Type)
		}
		parents = append(parents, pathParent{object: current, field: actualName})
		current = next
	}
	fieldName := parts[len(parts)-1]
	if current.Kind == ValueNull {
		return newNullDereferenceError("while assigning " + strings.Join(parts, "."))
	}
	if current.Kind != ValueObject {
		return fmt.Errorf("cannot assign field %s on %s", fieldName, current.Kind)
	}
	// A class field keeps its declared storage name, including its case.
	// NATIVE ../apextest/testdata/field_error_dispatch/org.tsv:6-9
	isSObject := !current.classInstance && vm.isSObjectLikeType(current.Type)
	if isSObject && sObjectIDFromFields(current.Fields) != "" {
		if objectName, ok := vm.resolveObjectName(current.Type); ok {
			if object, exists := vm.Org.Objects[objectName]; exists {
				canonical := vm.resolveSObjectFieldName(current.Type, fieldName)
				if fieldDef, known := object.Definition.Fields[canonical]; known &&
					(fieldDef.MasterDetail || (fieldDef.Required && fieldDef.Updateable != nil && !storage.FieldFlagValue(fieldDef.Updateable, true))) &&
					!fieldDef.ReparentableMasterDetail {
					return newExceptionError("SObjectException", fmt.Sprintf("Field is not writeable: %s.%s", object.Definition.APIName, canonical))
				}
				// Under runAs a Standard User cannot assign the User fields its
				// describe reports neither createable nor updateable (native
				// user_self_update byIdProfileId and assignManagerInside, API
				// 62.0 and 67.0). Constructor arguments are not checked.
				if vm.testContext != nil && vm.testContext.RunAsDepth > 0 && standardUserManagedUserField(objectName, canonical) &&
					!vm.currentUserFieldPermission(objectName, canonical, "isUpdateable") && !vm.currentUserFieldPermission(objectName, canonical, "isCreateable") {
					return newExceptionError("SObjectException", fmt.Sprintf("Field is not writeable: %s.%s", object.Definition.APIName, object.Definition.Fields[canonical].APIName))
				}
			}
		}
	}
	if strings.EqualFold(fieldName, "Message") && !current.projectClass && !current.classInstance && vm.replayDescribeStandardEvent(current.Type) && !vm.batchApexErrorEventMessageAssignable() {
		return newExceptionError("SObjectException", "Field is not writeable: BatchApexErrorEvent.Message")
	}
	if isSObject && value.Kind == ValueString {
		// User classes can share names with standard sObjects (for example,
		// Quip's Folder/FolderRef DTOs). Only apply sObject Id validation when
		// the receiver is not a loaded Apex class with the same runtime name.
		if _, classExists := vm.lookupClass(current.Type); !classExists {
			if _, field, ok := vm.sObjectFieldDefinition(current.Type, fieldName); ok {
				if err := sObjectTypedIDAssignmentError(value, field); err != nil {
					return err
				}
			}
		}
	}
	// The pre-write value stays the elision baseline: a privatized token must
	// still be propagated to its other holders.
	previousLeafValue = current
	vm.privatizeSharedDescribeToken(&current)
	previousLeaf = snapshotAlias(current)
	if vm.currentMethod.SourceContextBound && vm.currentMethod.Namespace != "" || !vm.currentMethod.SourceContextBound && vm.currentMethod.ClassName != "" {
		fieldName = vm.packageTwinFieldName(current, fieldName)
	}
	if reason, ok := sobjectReadOnlyReason(current); ok {
		if isTriggerSObject(current) {
			// Trigger records reject direct field assignment.
			return &RuntimeError{Type: "System.FinalException", Message: "Record is read-only"}
		}
		return fmt.Errorf("cannot modify read-only %s", reason)
	}
	// Saved Apex begins rejecting these two direct field setters at API 67.
	// Anonymous Apex retains its separate compile-time rule.
	if isSObject {
		if major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion); known && major >= 67 {
			if definition, field, ok := vm.sObjectFieldDefinition(current.Type, fieldName); ok && storage.StandardFieldAssignmentRequiresNamedCode(definition.APIName, field.APIName) {
				return newExceptionError("SObjectException", fmt.Sprintf("Field is not writeable: %s.%s", definition.APIName, field.APIName))
			}
		}
	}
	if isSObject && sObjectIDFromFields(current.Fields) != "" {
		if definition, field, ok := vm.sObjectFieldDefinition(current.Type, fieldName); ok && storage.StandardFieldAssignmentRequiresEmptyID(definition.APIName, field.APIName) {
			return newExceptionError("SObjectException", fmt.Sprintf("Field is not writeable: %s.%s", definition.APIName, field.APIName))
		}
	}
	if isSObject && vm.sObjectParentRelationshipField(current.Type, fieldName) {
		vm.markCollectionRefsEscaped(value)
		vm.setExplicitSObjectFieldValue(&current, fieldName, value)
		vm.markAssignedSObjectField(&current, fieldName)
		propagate(current)
		return nil
	}
	if isSObject {
		if handled, err := vm.numericSlotFieldStore(current.Type, fieldName, value); err != nil {
			return err
		} else if !handled {
			if err := vm.nonScalarSObjectFieldAssignmentError(current, fieldName, value); err != nil {
				return err
			}
		}
	}
	if isSObject && value.Kind == ValueObject && vm.isSObjectLikeType(value.Type) {
		if definition, fieldDef, exists := vm.sObjectFieldDefinition(current.Type, fieldName); exists && fieldDef.Type == storage.FieldReference {
			relationshipName := vm.parentRelationshipNameForReferenceField(definition, fieldDef)
			if relationshipName != "" {
				vm.markCollectionRefsEscaped(value)
				vm.setExplicitSObjectFieldValue(&current, relationshipName, value)
				vm.markAssignedSObjectField(&current, relationshipName)
				propagate(current)
				return nil
			}
		}
	}
	if def, owner, ok := vm.lookupPathField(current, fieldName); ok {
		actualName := def.Name
		if actualName == "" {
			actualName = fieldName
		}
		actualName = sourcePropertyStorageName(def, actualName)
		if isSObject && vm.Org != nil {
			if objectName, ok := vm.resolveObjectName(current.Type); ok {
				definition := vm.Org.Objects[objectName].Definition
				if canonical, ok := vm.resolveFieldName(definition, actualName); ok {
					actualName = canonical
					value = coerceSObjectFieldRuntimeValue(value, definition.Fields[canonical])
				}
			}
		}
		if err := vm.checkFieldAccess(owner, def.Access, actualName, def.Modifiers); err != nil {
			return err
		}
		actualName = vm.fieldWriteSlot(current, owner, def, actualName)
		if len(parts) == 1 && current.Kind == ValueObject && !vm.isSObjectLikeType(current.Type) {
			if err := vm.finalFieldWrite(def, owner, current, storedOwnField(current, actualName), value, true); err != nil {
				return err
			}
		}
		fieldType := vm.resolveTypeNameInClass(owner, def.Type)
		coerced, err := vm.coerceDMLLocaleProperty(current, fieldName, fieldType, value)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", current.Type, fieldName, err)
		}
		value = coerced
		if delta != nil && !staticAliasIndexDeltaMatchesMap(value, delta) {
			// A coercion that rebuilds the map can introduce references beyond
			// the key and value covered by the original mutation.
			delta = nil
		}
		if vm.assignSingleEmailRecipientField(&current, actualName, value) {
			propagate(current)
			return nil
		}
		if def.Setter != nil {
			key := activeInstanceSetterKey(owner, actualName, current)
			if vm.activeSetters[key] > 0 {
				if isSObject {
					vm.markCollectionRefsEscaped(value)
					vm.setExplicitSObjectFieldValue(&current, actualName, value)
					vm.markAssignedSObjectField(&current, actualName)
				} else {
					vm.setObjectFieldValue(&current, actualName, value)
				}
				propagate(current)
				return nil
			}
			vm.activeSetters[key]++
			defer func() {
				vm.activeSetters[key]--
				if vm.activeSetters[key] == 0 {
					delete(vm.activeSetters, key)
				}
			}()
			_, err := vm.callMethodWithReceiver(*def.Setter, current, []Value{value}, resultForLookup())
			if err == nil {
				if current.Ref != 0 {
					if refreshed, ok := vm.findValueByRef(current.Ref); ok {
						current = refreshed
					}
				}
				propagate(current)
			}
			return err
		}
		if isSObject {
			vm.markCollectionRefsEscaped(value)
			vm.setExplicitSObjectFieldValue(&current, actualName, value)
			vm.markAssignedSObjectField(&current, actualName)
		} else {
			if !plainInstanceField(def) {
				insertion = nil
			}
			vm.setObjectFieldValueAfterInsertion(&current, actualName, value, insertion)
		}
		propagate(current)
		return nil
	}
	if def, _, ok := vm.generatedPlatformField(current.Type, fieldName, false); ok {
		actualName := def.Name
		if actualName == "" {
			actualName = fieldName
		}
		coerced, err := vm.coerceDMLLocaleProperty(current, fieldName, def.Type, value)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", current.Type, fieldName, err)
		}
		if !vm.assignSingleEmailRecipientField(&current, actualName, coerced) {
			vm.markCollectionRefsEscaped(coerced)
			vm.setGraphFieldValue(&current, actualName, coerced)
		}
		vm.syncDatabaseOptionAliasField(&current, actualName, coerced)
		propagate(current)
		return nil
	}
	resolvedField := vm.resolveSObjectFieldName(current.Type, fieldName)
	if actualName, _, ok := vm.sObjectTwinAwareFieldValue(current, resolvedField); ok {
		resolvedField = actualName
	}
	if vm.Org != nil {
		if objectName, ok := vm.resolveObjectName(current.Type); ok {
			definition := vm.Org.Objects[objectName].Definition
			if canonical, ok := vm.resolveFieldName(definition, resolvedField); ok {
				resolvedField = canonical
				value = coerceSObjectFieldRuntimeValue(value, definition.Fields[canonical])
			}
		}
	}
	vm.markCollectionRefsEscaped(value)
	vm.setExplicitSObjectFieldValue(&current, resolvedField, value)
	vm.markAssignedSObjectField(&current, resolvedField)
	propagate(current)
	return nil
}

// A chained write reads the same parent field as a chained read.
// NATIVE super_path_and_inherited_call/org.tsv:2-9 throughBase, direct and paths
func (vm *VM) readSuperField(this Value, name string) (Value, bool, error) {
	field, owner, ok := vm.lookupSuperField(name)
	if !ok {
		return Null, false, nil
	}
	if err := vm.checkFieldAccess(owner, field.Access, name, field.Modifiers); err != nil {
		return Null, true, err
	}
	if field.Getter != nil {
		value, err := vm.callGetter(owner, field, this)
		return value, true, err
	}
	_, value, _ := vm.instanceFieldValue(this, owner, field)
	return value, true, nil
}

// super is relative to the executing declaration, including on a more-derived receiver.
func (vm *VM) lookupSuperField(name string) (Field, string, bool) {
	class, ok := vm.lookupClass(vm.codeClass())
	if !ok {
		return Field{}, "", false
	}
	return vm.lookupField(vm.resolvedSuperClassName(class), name)
}
