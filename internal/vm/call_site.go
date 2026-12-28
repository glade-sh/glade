package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
)

// callSite is the call that the running frame is about to make. It ties the
// evaluated arguments to their expressions, so that the choice of a method can
// read declared types. A call that Salesforce makes into Apex has none.
type callSite struct {
	args  []ir.Expr
	first *Value // the evaluated arguments these expressions belong to
}

// siteChoice remembers what one place in the source binds to.
type siteChoice struct {
	api     string
	entry   *testExecutionEntry
	schema  uint64 // see schemaNumber
	types   []string
	typed   bool
	answers []siteAnswer
}

type siteAnswer struct {
	kind     overload.Kind
	inStatic bool
	typeName string
	name     string
	choice   *overloadChoice // nil when the arguments' own types decide
}

// declaredChoice chooses by the declared types of the arguments. It answers nil
// for a call without a site, for a name with one declaration, where the type of
// an argument that decides is not known, and where nothing fits: these go by
// the values, as calls from the platform do.
func (vm *VM) declaredChoice(call overloadCall, args []Value) *overloadChoice {
	if len(args) == 0 || vm.callSite.first != &args[0] || len(vm.callSite.args) != len(args) {
		return nil
	}
	key := &vm.callSite.args[0]
	schema := vm.schemaNumber()
	site := vm.siteChoices[key]
	if site == nil || site.entry != vm.testExecutionEntry || site.schema != schema || site.api != vm.currentSourceAPIVersion() {
		site = &siteChoice{entry: vm.testExecutionEntry, schema: schema, api: vm.currentSourceAPIVersion()}
	}
	for i := range site.answers {
		answer := &site.answers[i]
		if answer.kind == call.Kind && answer.inStatic == call.InStatic && answer.typeName == call.Type && answer.name == call.Name {
			return answer.choice
		}
	}
	remember := func(choice *overloadChoice) *overloadChoice {
		if vm.siteChoices == nil {
			vm.siteChoices = make(map[*ir.Expr]*siteChoice)
		}
		if vm.siteChoices[key] != site {
			// A new site, or one that was forgotten because a class was built on the
			// way. boundByDeclaredTypes has to find this answer, and no older one.
			site = &siteChoice{entry: site.entry, schema: schema, api: site.api, types: site.types, typed: site.typed}
			vm.siteChoices[key] = site
		}
		site.answers = append(site.answers, siteAnswer{kind: call.Kind, inStatic: call.InStatic, typeName: call.Type, name: call.Name, choice: choice})
		return choice
	}
	sharedKey, shared := vm.sharedSiteKey(key, call)
	if shared {
		if choice, ok := vm.frozenClassLookup.siteAnswers.Load(sharedKey); ok {
			return remember(choice.(*overloadChoice))
		}
		private := remember
		remember = func(choice *overloadChoice) *overloadChoice {
			// An answer from a schema that has changed meanwhile is not that of the key.
			if vm.schemaNumber() == schema && vm.frozenClassLookup.siteAnswerCount.Add(1) <= maxSharedSiteAnswers {
				vm.frozenClassLookup.siteAnswers.Store(sharedKey, choice)
			}
			return private(choice)
		}
	}
	// With every type unknown, the answer is Unknown only if there is a choice.
	call.Args = make([]string, len(args))
	if vm.chooseOverload(call).Outcome != overload.Unknown {
		return remember(nil)
	}
	if !site.typed {
		site.typed = true
		site.types = make([]string, len(args))
		for i := range vm.callSite.args {
			if typ := vm.declaredType(&vm.callSite.args[i], runningLocals{vm}); !strings.EqualFold(typ, "void") {
				site.types[i] = typ
			}
		}
	}
	copy(call.Args, site.types)
	choice := vm.chooseOverload(call)
	if choice.Outcome != overload.Chosen && choice.Outcome != overload.NotVisible {
		choice = nil
	}
	return remember(choice)
}

// siteArgumentFits reports that the declared type of an argument fits a
// parameter. The object itself carries the view of the variable that it was last
// written through, which can be a base class.
func (vm *VM) siteArgumentFits(args []Value, i int, paramType string) bool {
	if vm.callSite.first != &args[0] || len(vm.callSite.args) != len(args) {
		return false
	}
	typ := vm.declaredType(&vm.callSite.args[i], runningLocals{vm})
	return typ != "" && typ != overload.Null && vm.typeAssignableTo(typ, paramType)
}

// receiverKey names what the declared type of a receiver depends on besides the
// registered classes: the expression, or the path with the type of the local that
// it starts at.
type receiverKey struct {
	expr              *ir.Expr
	path, root, class string
	static, dependent bool
	local             bool // the path starts at one
	schema            uint64
}

// receiverType is the declared type of a receiver expression of the running
// method. An object carries the view of the variable that it was last written
// through, which can be a base class or a subclass of it.
func (vm *VM) receiverType(e *ir.Expr) string {
	key := receiverKey{expr: e, class: vm.currentMethod.ClassName, static: vm.currentMethod.IsStatic, dependent: vm.currentMethod.Dependency, schema: vm.schemaNumber()}
	return vm.keptReceiverType(key, func(d *declaredTypes) string { return d.of(e) })
}

// Keep the declared Object view as well as source classes. It selects
// equals(Object) even when the stored value has a narrower overload.
func (vm *VM) receiverPathType(path string) string {
	root, _, _ := strings.Cut(path, ".")
	// The local is found as the path finds it, however either is spelled.
	local, found := runningLocals{vm}.localType(root)
	key := receiverKey{path: path, root: local, local: found, class: vm.currentMethod.ClassName, static: vm.currentMethod.IsStatic, dependent: vm.currentMethod.Dependency, schema: vm.schemaNumber()}
	return vm.keptReceiverType(key, func(d *declaredTypes) string {
		typ := d.declaredName(path)
		if strings.EqualFold(canonicalRuntimePlatformType(typ), "Object") {
			return "Object"
		}
		if class, ok := vm.lookupClass(typ); ok && !class.PlatformType {
			return class.runtimeName()
		}
		return ""
	})
}

func (vm *VM) keptReceiverType(key receiverKey, find func(*declaredTypes) string) string {
	if typ, ok := vm.receiverTypes[key]; ok {
		return typ
	}
	types := vm.declaredTypesOf(runningLocals{vm})
	typ := find(&types)
	if vm.receiverTypes == nil {
		vm.receiverTypes = make(map[receiverKey]string)
	}
	vm.receiverTypes[key] = typ
	return typ
}

const maxSharedSiteAnswers = 1 << 18

// schemaNumber names the state of the org's schema. A deployment, a rollback
// that takes objects away and an object installed late give the org another one,
// and none of them registers a method.
func (vm *VM) schemaNumber() uint64 {
	if vm.Org == nil {
		return 0
	}
	return vm.Org.RuntimeGenerationID()
}

// sharedSiteKey names what an answer of declaredChoice depends on, so that the
// machines of a run, one for each test, work out a call site once.
type sharedSiteKey struct {
	api           string
	site          *ir.Expr
	kind          overload.Kind
	inStatic      bool
	dependency    bool
	typeName      string
	name          string
	class         string
	method        string
	sourceUnit    string
	testFile      string
	namespace     string
	generation    uint64
	classes       int
	orgGeneration uint64
	orgSchema     uint64
	orgObjects    int
	orgNamespace  string
}

func (vm *VM) sharedSiteKey(site *ir.Expr, call overloadCall) (sharedSiteKey, bool) {
	if vm.frozenClassLookup == nil || vm.classOverlay != nil || vm.classStructureWritten || vm.methodOverlay != nil || vm.classLookupGeneration == 0 ||
		vm.Org == nil || strings.TrimSpace(vm.Org.RuntimeSchemaStamp) == "" {
		return sharedSiteKey{}, false
	}
	testFile := ""
	if entry := vm.testExecutionEntry; entry != nil && (strings.EqualFold(vm.currentMethod.ClassName, entry.className) || strings.EqualFold(vm.currentClass, entry.className)) {
		testFile = entry.file // the source that wins when the test class exists twice
	}
	return sharedSiteKey{
		api:           vm.currentSourceAPIVersion(),
		testFile:      testFile,
		site:          site,
		kind:          call.Kind,
		inStatic:      call.InStatic,
		dependency:    vm.currentMethod.Dependency,
		typeName:      call.Type,
		name:          call.Name,
		class:         vm.currentClass,
		method:        vm.currentMethod.ClassName,
		sourceUnit:    vm.currentMethod.SourceUnit,
		namespace:     vm.currentNamespace,
		generation:    vm.classLookupGeneration,
		classes:       len(vm.Classes),
		orgGeneration: vm.Org.RuntimeGenerationID(),
		orgSchema:     vm.Org.SchemaGeneration(),
		orgObjects:    len(vm.Org.Objects),
		orgNamespace:  vm.Org.Namespace,
	}, true
}

// boundByDeclaredTypes reports a call that declaredChoice has bound to method.
// A value that does not convert fails there: the text 'no id' for an Id
// parameter throws, although a method for Object exists.
func (vm *VM) boundByDeclaredTypes(method Method, args []Value) bool {
	if len(args) == 0 || vm.callSite.first != &args[0] {
		return false
	}
	site := vm.siteChoices[&vm.callSite.args[0]]
	if site == nil {
		return false
	}
	for _, answer := range site.answers {
		if answer.choice != nil && answer.choice.Method.ClassName == method.ClassName && methodSignature(*answer.choice.Method) == methodSignature(method) {
			return true
		}
	}
	return false
}

// recordListSeenAs takes a list of records as a list of another record type. A
// List<SObject> goes to a List<Account> parameter whatever records it holds
// (overload_by_expression, dynamicNarrow).
func (vm *VM) recordListSeenAs(paramType string, value Value) (Value, bool) {
	from, fromOK := collectionElementType(value.Type)
	to, toOK := collectionElementType(paramType)
	if value.Kind != ValueList || !fromOK || !toOK || collectionBase(paramType) != "List" || !vm.isSObjectLikeType(from) || !vm.isSObjectLikeType(to) {
		return Null, false
	}
	if value.Runtime == "" {
		value.Runtime = value.Type
	}
	value.Type = paramType
	return value, true
}
