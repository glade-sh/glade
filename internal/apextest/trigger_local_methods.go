package apextest

import (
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
