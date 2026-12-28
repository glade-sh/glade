package apextest

import (
	"slices"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type triggerLocalDeclaration struct {
	name string
	node apexast.Declaration
}

// triggerExecutableSource separates the methods a trigger declares from its
// statements. The source it returns keeps every offset.
func triggerExecutableSource(source string, trigger typesys.TriggerSymbol) (string, []triggerLocalDeclaration, error) {
	executable, methods, err := apexast.SplitTrigger(source, apexast.TriggerIdentity{
		File: trigger.File, Name: trigger.Name, ObjectName: trigger.ObjectName, Range: trigger.Range, BodyRange: trigger.BodyRange,
	})
	if err != nil {
		return source, nil, err
	}
	if len(methods) == 0 {
		return executable, nil, nil
	}
	declarations := make([]triggerLocalDeclaration, 0, len(methods))
	for _, method := range methods {
		declarations = append(declarations, triggerLocalDeclaration{name: method.Name, node: method})
	}
	return executable, declarations, nil
}

// compileTriggerLocalMethods compiles the methods a trigger declares. A method
// whose body the interpreter cannot execute keeps its signature and fails when
// it is called, as the method of a class does.
func compileTriggerLocalMethods(source string, trigger typesys.TriggerSymbol, declarations []triggerLocalDeclaration) map[string]vm.Method {
	if len(declarations) == 0 {
		return nil
	}
	methods := make(map[string]vm.Method, len(declarations))
	for _, declaration := range declarations {
		node := declaration.node
		method, err := compileProjectMethod(trigger.Name, node.Name, node.Type, node.Modifiers, trigger.File, node.Range, node.BodyRange, source, trigger.EffectiveAPIVersion)
		if err != nil {
			unsupported, ok := unsupportedProjectMethod(trigger.Name, node.Name, node.Type, node.Modifiers, trigger.File, node.Range, source, err)
			if !ok {
				continue
			}
			method = unsupported
			method.APIVersion = trigger.EffectiveAPIVersion
		}
		method.IsStatic = true
		method.SourceContextBound = true
		method.SharingMode = "without sharing"
		method.Namespace = trigger.Namespace
		method.Dependency = trigger.Dependency
		n := 0
		for {
			if _, taken := methods[vm.TriggerMethodKey(node.Name, n)]; !taken {
				break
			}
			n++
		}
		methods[vm.TriggerMethodKey(node.Name, n)] = method
	}
	return methods
}

type triggerSourceKey struct{ path, namespace, name, text string }

type triggerDeclarations struct {
	parts apexast.TriggerParts
	types []typesys.TypeSymbol
}

// Cache symbols for the three compilation passes of one source generation.
func (sources *sourceCache) declarations(trigger typesys.TriggerSymbol, source string) triggerDeclarations {
	key := triggerSourceKey{trigger.File, trigger.Namespace, trigger.Name, source}
	sources.mu.Lock()
	defer sources.mu.Unlock()
	if entry, ok := sources.triggerDeclarations[key]; ok {
		return entry
	}
	parts := trigger.TriggerSource().Parts(trigger.File, source)
	if len(parts.Members) == 0 {
		return triggerDeclarations{parts: parts}
	}
	owner := typesys.TriggerOwner(trigger.Namespace, trigger.Name)
	entry := triggerDeclarations{parts: parts, types: typesys.TriggerMemberTypes(trigger, owner, parts.Members)}
	for i := 1; i < len(entry.types); i++ {
		t := &entry.types[i]
		t.Modifiers = append(slices.Clip(t.Modifiers), vm.TriggerTypeModifier)
	}
	if sources.triggerDeclarations == nil {
		sources.triggerDeclarations = make(map[triggerSourceKey]triggerDeclarations)
	}
	sources.triggerDeclarations[key] = entry
	return entry
}

// The project index must not resolve trigger types from another file.
func withTriggerTypes(index typesys.Index, sources *sourceCache, include func(typesys.TypeSymbol) bool) []typesys.TypeSymbol {
	types := slices.Clip(index.Types)
	for _, trigger := range index.Triggers {
		if !trigger.HasSourceSnapshot() || trigger.TriggerSource() != nil && !trigger.TriggerSource().HasMembers() {
			continue
		}
		if include != nil && !include(typesys.TypeSymbol{Name: trigger.Name, Namespace: trigger.Namespace, File: trigger.File, SourceBacked: true}) {
			continue
		}
		source, err := sources.read(trigger.File)
		if err != nil {
			continue
		}
		entry := sources.declarations(trigger, source)
		if len(entry.types) < 2 {
			continue
		}
		nested := entry.types[1:]
		types = append(types, nested...)
	}
	return types
}
