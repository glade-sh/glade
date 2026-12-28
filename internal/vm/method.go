package vm

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
)

type Param struct {
	Name  string
	Type  string
	Final bool
}

type Method struct {
	// SourceUnit binds duplicate project declarations to captured source context.
	SourceUnit    string
	Name          string
	ReturnType    string
	Params        []Param
	Program       ir.Program
	ClassName     string
	IsStatic      bool
	IsConstructor bool
	Access        string
	Modifiers     []string
	File          string
	APIVersion    string
	// SavedAPIVersion is the declared source version before the execution floor.
	SavedAPIVersion string `json:",omitempty"`
	// SourceContextBound preserves the source occurrence context for runners
	// that compile an entry method outside the shared project class registry.
	// Namespace and SharingMode are meaningful only when this is true.
	SourceContextBound bool
	Namespace          string
	SharingMode        string
	Line               int
	Column             int
	// SourceOrigin locates a request-local program compiled from a source fragment.
	SourceOrigin    *diagnostic.Position `json:"-"`
	Unsupported     string
	RuntimeLowering bool
	Dependency      bool
	anonymousLocal  bool
	// declaredSharing records that the class itself declares a sharing mode.
	declaredSharing bool
	// The runner binds this after loading the shared startup cache.
	testStatementLineBytes int
	hasTestStatementTable  bool
	// isTrigger identifies the executing trigger body, not a caller of a helper.
	isTrigger bool
	// triggerObject is the object of that trigger: Trigger.new is a list of it.
	triggerObject string
	// Instance initializers saved before API 25 use the constructing frame's version.
	isInstanceInitializer                bool
	instanceInitializerLegacyOrgDefaults bool
	// Scoped to the executing trigger and its own helper calls.
	triggerLocalMethods map[string]Method
}

// SetTestStatementLineBytes binds the saved test class's executable-line table size.
func (m *Method) SetTestStatementLineBytes(size int) {
	m.testStatementLineBytes = size
	m.hasTestStatementTable = true
}

func (m Method) sourcePosition(line, column int) (int, int) {
	if m.SourceOrigin != nil {
		position := (diagnostic.Position{Line: line, Column: column}).WithOrigin(*m.SourceOrigin)
		return position.Line, position.Column
	}
	return line, column
}

// SetSourceUnitValidator checks saved source before its executable body is used.
func (vm *VM) SetSourceUnitValidator(validate func(string) error) {
	vm.validateSourceUnit = validate
}

func (vm *VM) checkSourceUnit(file string) error {
	if vm.validateSourceUnit == nil || file == "" {
		return nil
	}
	return vm.validateSourceUnit(file)
}

func (vm *VM) RegisterMethod(method Method) error {
	if method.Name == "" {
		return fmt.Errorf("method name is required")
	}
	if !vm.heapMaySample && !method.anonymousLocal && !method.Dependency {
		if owner, _ := vm.classEntryRaw(method.ClassName); !owner.PlatformType && !owner.Dependency {
			vm.noteHeapReader(method.Program.Source)
		}
	}
	return vm.registerMethod(method)
}

func (vm *VM) registerMethod(method Method) error {
	// A method registered apart from its class still holds the class's sharing.
	if class, ok := vm.Classes[method.ClassName]; ok && !method.declaredSharing {
		method.declaredSharing = declaresSharing(&class)
	}
	if vm.runtimeArtifactsShared.Load() {
		vm.registerSharedMethod(method)
		vm.forgetMethodAnswers()
		return nil
	}
	if vm.Methods == nil {
		vm.Methods = make(map[string]Method)
	}
	if vm.MethodOverloads == nil {
		vm.MethodOverloads = make(map[string][]Method)
	}
	if vm.MethodFolded == nil {
		vm.MethodFolded = make(map[string][]Method)
	}
	vm.Methods[method.Name] = method
	vm.MethodOverloads[method.Name] = append(vm.MethodOverloads[method.Name], method)
	foldedName := strings.ToLower(method.Name)
	vm.MethodFolded[foldedName] = append(vm.MethodFolded[foldedName], method)
	vm.forgetMethodAnswers()
	return nil
}

// forgetMethodAnswers drops what was found out about the registered methods.
func (vm *VM) forgetMethodAnswers() {
	vm.methodCandidates = nil
	vm.methodResolveCache = nil
	vm.overloadChoices, vm.siteChoices, vm.enclosingStatics, vm.receiverTypes = nil, nil, nil, nil
	vm.dropTypeContexts()
}

func (vm *VM) unregisterMethod(method Method) {
	if method.Name == "" {
		return
	}
	vm.ensureRuntimeArtifactsOwned()
	remove := func(methods []Method) []Method {
		out := methods[:0]
		for _, candidate := range methods {
			if sameRegisteredMethod(candidate, method) {
				continue
			}
			out = append(out, candidate)
		}
		return out
	}
	if methods := remove(vm.MethodOverloads[method.Name]); len(methods) > 0 {
		vm.MethodOverloads[method.Name] = methods
		vm.Methods[method.Name] = methods[len(methods)-1]
	} else {
		delete(vm.MethodOverloads, method.Name)
		delete(vm.Methods, method.Name)
	}
	foldedName := strings.ToLower(method.Name)
	if methods := remove(vm.MethodFolded[foldedName]); len(methods) > 0 {
		vm.MethodFolded[foldedName] = methods
	} else {
		delete(vm.MethodFolded, foldedName)
	}
	vm.forgetMethodAnswers()
}

func sameRegisteredMethod(left, right Method) bool {
	return strings.EqualFold(left.Name, right.Name) &&
		strings.EqualFold(left.ClassName, right.ClassName) &&
		left.IsStatic == right.IsStatic &&
		left.Dependency == right.Dependency &&
		sameMethodFile(left.File, right.File) &&
		methodSignature(left) == methodSignature(right)
}

type Field struct {
	SourceUnit   string
	Name         string
	Type         string
	Static       bool
	Value        Value
	InitialValue Value
	Access       string
	Modifiers    []string
	Property     bool
	Getter       *Method
	Setter       *Method
	HasGetter    bool
	HasSetter    bool
	File         string
	Dependency   bool
	StorageName  string

	// InitializerLine/Column mark a folded initializer's source position. Its
	// value is assigned among the executable initializer bodies, rather than when
	// the receiver's fields are first allocated or the class is registered. Zero
	// retains eager defaults.
	InitializerLine   int
	InitializerColumn int
}

// The debugger serializes exported fields of an embedded struct to JSON.
// Gob skips the private embed; the test cache keeps its optional heap record.
type savedClassHeap struct {
	SavedLineBytes int `json:"savedHeapLineBytes,omitempty"`
}

type Class struct {
	SourceUnit string
	savedClassHeap
	// PlatformType records a standard-platform symbol, independent of its name.
	PlatformType         bool
	Name                 string
	Namespace            string
	APIVersion           string
	SavedAPIVersion      string `json:",omitempty"`
	SuperClass           string
	Interfaces           []string
	Fields               map[string]Field
	StaticFields         map[string]Field
	FieldOrder           []string
	StaticFieldOrder     []string
	Methods              map[string]Method
	Constructors         []Method
	StaticInitializers   []Method
	InstanceInitializers []Method
	EnumValues           []string
	Access               string
	Modifiers            []string
	IsAbstract           bool
	IsInterface          bool
	IsTest               bool
	// Nested records a type declared inside another type, from the type system.
	Nested     bool
	Dependency bool

	// lazy marks a header-only shell whose members are built on first use; see
	// LazyClassSet.
	lazy *lazyClass
	// names is set by registration; see classNames.
	names *classNames
}

// SavedHeapLineBytes returns the size of the saved class's source line lists.
func (class *Class) SavedHeapLineBytes() int { return class.SavedLineBytes }

func (class *Class) SetSavedHeapLineBytes(size int) { class.SavedLineBytes = size }

func (vm *VM) RegisterClass(class Class) error {
	if class.Name == "" {
		return fmt.Errorf("class name is required")
	}
	vm.notePlatformClassRegistration(class)
	if class.lazy != nil {
		if vm.canRegisterLazy(class) {
			vm.registerLazyShell(class)
			return nil
		}
		// The name is taken, or the VM holds shells from another set: register
		// the class eagerly, from a private copy, through the merge path below.
		class = class.FreshClass()
	}
	initializeReportsRuntimeClass(&class)
	ownerName := class.runtimeName()
	prepareRegisteredClass(&class)
	if vm.Classes == nil {
		vm.Classes = make(map[string]Class)
	}
	vm.methodResolveCache = nil
	vm.overloadChoices, vm.siteChoices, vm.enclosingStatics, vm.receiverTypes = nil, nil, nil, nil
	vm.uniqueNestedTypeCache = nil
	vm.onlyNestedTypeCache = nil
	vm.topLevelTypeCache = nil
	vm.classNameSearchCache = nil
	if vm.lazySet != nil {
		// A shell this class would replace or merge with becomes the class an
		// eager registration would have made first.
		vm.realizeLazyClassAt(class.Name)
		if ownerName != class.Name {
			vm.realizeLazyClassAt(ownerName)
		}
	}
	existingClass, mergeWithExisting := vm.duplicateClassForMerge(class)
	if mergeWithExisting {
		vm.unregisterClassMethods(existingClass)
		class = mergeDuplicateClass(existingClass, class)
		class.names = newClassNames(&class)
	}
	// Duplicate definitions can share a method name under distinct source
	// keys. Materializing the same merge on a fresh or cloned VM must not
	// give it a different order. Ordinary registration keeps its map order.
	for _, method := range stampRegisteredMethods(&class, ownerName, mergeWithExisting) {
		if err := vm.registerMethod(method); err != nil {
			return err
		}
	}
	if !vm.heapMaySample {
		vm.heapMaySample = class.hasHeapReader()
	}
	vm.storeClassAliases(class)
	vm.markStaticInitializationUninitialized(class)
	return nil
}

// hasHeapReader checks all executable project bodies, including accessors
// and initializers that do not appear in the method table.
func (class *Class) hasHeapReader() bool {
	if class.PlatformType || class.Dependency {
		return false
	}
	reads := func(m *Method) bool {
		return m != nil && !m.anonymousLocal && !m.Dependency && hasHeapCall(m.Program.Source)
	}
	for _, method := range class.Methods {
		if reads(&method) {
			return true
		}
	}
	for _, group := range [][]Method{class.Constructors, class.InstanceInitializers, class.StaticInitializers} {
		for i := range group {
			if reads(&group[i]) {
				return true
			}
		}
	}
	for _, fields := range []map[string]Field{class.Fields, class.StaticFields} {
		for _, field := range fields {
			if reads(field.Getter) || reads(field.Setter) {
				return true
			}
		}
	}
	return false
}

// prepareRegisteredClass gives a class the maps, field order, accessor owners,
// static defaults and source provenance RegisterClass stamps before it
// registers anything. initializeReportsRuntimeClass runs first.
func prepareRegisteredClass(class *Class) {
	ownerName := class.runtimeName()
	if class.Fields == nil {
		class.Fields = make(map[string]Field)
	}
	if class.StaticFields == nil {
		class.StaticFields = make(map[string]Field)
	}
	class.FieldOrder = orderedFieldNames(class.Fields, class.FieldOrder)
	class.StaticFieldOrder = orderedFieldNames(class.StaticFields, class.StaticFieldOrder)
	for name, field := range class.Fields {
		class.Fields[name] = stampFieldAccessorOwners(ownerName, class.Name, name, field)
	}
	for _, name := range class.StaticFieldOrder {
		field := class.StaticFields[name]
		field = stampFieldAccessorOwners(ownerName, class.Name, name, field)
		if field.InitialValue.Kind == "" {
			field.InitialValue = defaultStaticFieldValue(class.Name, name, field.Type, field.Value)
		}
		field.Value = defaultStaticFieldValue(class.Name, name, field.Type, field.InitialValue)
		class.StaticFields[name] = field
	}
	if class.Methods == nil {
		class.Methods = make(map[string]Method)
	}
	stampClassProvenance(class)
	class.names = newClassNames(class)
}

// stampRegisteredMethods stamps the owner onto the class's methods and
// constructors and returns the method registrations RegisterClass makes, in
// order: each method, then its namespace-qualified alias. sorted orders the
// methods by key; otherwise the order is the map's.
func stampRegisteredMethods(class *Class, ownerName string, sorted bool) []Method {
	methodNames := make([]string, 0, len(class.Methods))
	for name := range class.Methods {
		methodNames = append(methodNames, name)
	}
	if sorted {
		sort.Strings(methodNames)
	}
	sharing := declaresSharing(class)
	registrations := make([]Method, 0, len(methodNames))
	for _, name := range methodNames {
		method := class.Methods[name]
		if method.Name == "" {
			method.Name = class.Name + "." + name
		}
		if method.ClassName == "" || strings.EqualFold(method.ClassName, class.Name) {
			method.ClassName = ownerName
		}
		method.declaredSharing = sharing
		class.Methods[name] = method
		registrations = append(registrations, method)
		if class.Namespace != "" && !strings.HasPrefix(method.Name, class.Namespace+".") {
			alias := method
			alias.Name = class.Namespace + "." + method.Name
			if alias.ClassName != "" && !strings.HasPrefix(alias.ClassName, class.Namespace+".") {
				alias.ClassName = class.Namespace + "." + alias.ClassName
			}
			registrations = append(registrations, alias)
		}
	}
	for i := range class.Constructors {
		class.Constructors[i].declaredSharing = sharing
		if class.Constructors[i].Name == "" {
			class.Constructors[i].Name = class.Name + ".<init>"
		}
		if class.Constructors[i].ClassName == "" || strings.EqualFold(class.Constructors[i].ClassName, class.Name) {
			class.Constructors[i].ClassName = ownerName
		}
		class.Constructors[i].IsConstructor = true
	}
	return registrations
}

func stampFieldAccessorOwners(ownerName, className, fieldName string, field Field) Field {
	if field.Getter != nil {
		field.HasGetter = true
		getter := *field.Getter
		if getter.Name == "" {
			getter.Name = className + "." + fieldName + ".get"
		}
		if getter.ClassName == "" || strings.EqualFold(getter.ClassName, className) {
			getter.ClassName = ownerName
		}
		field.Getter = &getter
	}
	if field.Setter != nil {
		field.HasSetter = true
		setter := *field.Setter
		if setter.Name == "" {
			setter.Name = className + "." + fieldName + ".set"
		}
		if setter.ClassName == "" || strings.EqualFold(setter.ClassName, className) {
			setter.ClassName = ownerName
		}
		field.Setter = &setter
	}
	return field
}

func (vm *VM) unregisterClassMethods(class Class) {
	for _, method := range class.Methods {
		vm.unregisterMethod(method)
		if class.Namespace != "" && !strings.HasPrefix(method.Name, class.Namespace+".") {
			alias := method
			alias.Name = class.Namespace + "." + method.Name
			if alias.ClassName != "" && !strings.HasPrefix(alias.ClassName, class.Namespace+".") {
				alias.ClassName = class.Namespace + "." + alias.ClassName
			}
			vm.unregisterMethod(alias)
		}
	}
}

func (vm *VM) duplicateClassForMerge(class Class) (Class, bool) {
	existing, ok := vm.classEntry(class.Name)
	if !ok || existing.Name == "" {
		return Class{}, false
	}
	if !strings.EqualFold(existing.Name, class.Name) || !strings.EqualFold(existing.Namespace, class.Namespace) {
		return Class{}, false
	}
	return existing, true
}

func stampClassProvenance(class *Class) {
	if class != nil && class.SourceUnit != "" {
		for key, method := range class.Methods {
			method.SourceUnit = class.SourceUnit
			class.Methods[key] = method
		}
		for _, fields := range []map[string]Field{class.Fields, class.StaticFields} {
			for key, field := range fields {
				field.SourceUnit = class.SourceUnit
				if field.Getter != nil {
					getter := *field.Getter
					getter.SourceUnit = class.SourceUnit
					field.Getter = &getter
				}
				if field.Setter != nil {
					setter := *field.Setter
					setter.SourceUnit = class.SourceUnit
					field.Setter = &setter
				}
				fields[key] = field
			}
		}
		for i := range class.Constructors {
			class.Constructors[i].SourceUnit = class.SourceUnit
		}
		for i := range class.StaticInitializers {
			class.StaticInitializers[i].SourceUnit = class.SourceUnit
		}
		for i := range class.InstanceInitializers {
			class.InstanceInitializers[i].SourceUnit = class.SourceUnit
		}
	}
	if class == nil || !class.Dependency {
		return
	}
	for name, method := range class.Methods {
		method.Dependency = true
		class.Methods[name] = method
	}
	for name, field := range class.Fields {
		field.Dependency = true
		stampFieldAccessors(&field)
		class.Fields[name] = field
	}
	for name, field := range class.StaticFields {
		field.Dependency = true
		stampFieldAccessors(&field)
		class.StaticFields[name] = field
	}
	for i := range class.Constructors {
		class.Constructors[i].Dependency = true
	}
	for i := range class.StaticInitializers {
		class.StaticInitializers[i].Dependency = true
	}
	for i := range class.InstanceInitializers {
		class.InstanceInitializers[i].Dependency = true
	}
}

func stampFieldAccessors(field *Field) {
	if field == nil {
		return
	}
	if field.Getter != nil {
		field.Getter.Dependency = true
	}
	if field.Setter != nil {
		field.Setter.Dependency = true
	}
}

func mergeDuplicateClass(existing, incoming Class) Class {
	merged := existing
	preferIncoming := !incoming.Dependency || existing.Dependency
	if preferIncoming && incoming.Namespace != "" {
		merged.Namespace = incoming.Namespace
	}
	if preferIncoming && incoming.APIVersion != "" {
		merged.APIVersion = incoming.APIVersion
		merged.SavedAPIVersion = incoming.SavedAPIVersion
	}
	if preferIncoming && incoming.SuperClass != "" {
		merged.SuperClass = incoming.SuperClass
	}
	merged.Interfaces = mergeStrings(merged.Interfaces, incoming.Interfaces)
	if preferIncoming && incoming.Access != "" {
		merged.Access = incoming.Access
	}
	merged.Modifiers = mergeStrings(merged.Modifiers, incoming.Modifiers)
	if preferIncoming {
		merged.SavedLineBytes = incoming.SavedLineBytes
		merged.IsAbstract = incoming.IsAbstract
		merged.IsInterface = incoming.IsInterface
		merged.Nested = incoming.Nested
		merged.Dependency = incoming.Dependency
	}
	merged.IsTest = merged.IsTest || incoming.IsTest
	merged.EnumValues = mergeStrings(merged.EnumValues, incoming.EnumValues)
	merged.Fields = mergeFields(merged.Fields, incoming.Fields, preferIncoming)
	merged.StaticFields = mergeFields(merged.StaticFields, incoming.StaticFields, preferIncoming)
	merged.Methods = mergeMethods(merged.Methods, incoming.Methods, preferIncoming)
	merged.FieldOrder = mergeStrings(merged.FieldOrder, incoming.FieldOrder)
	merged.StaticFieldOrder = mergeStrings(merged.StaticFieldOrder, incoming.StaticFieldOrder)
	merged.Constructors = append(append([]Method(nil), merged.Constructors...), incoming.Constructors...)
	merged.StaticInitializers = dependencyMethodsFirst(append(append([]Method(nil), merged.StaticInitializers...), incoming.StaticInitializers...))
	merged.InstanceInitializers = dependencyMethodsFirst(append(append([]Method(nil), merged.InstanceInitializers...), incoming.InstanceInitializers...))
	if classExtendsItself(merged) {
		merged.SuperClass = ""
	}
	return merged
}

func classExtendsItself(class Class) bool {
	superClass := strings.TrimSpace(class.SuperClass)
	if superClass == "" {
		return false
	}
	if strings.EqualFold(superClass, class.Name) {
		return true
	}
	if class.Namespace != "" && strings.EqualFold(superClass, class.Namespace+"."+class.Name) {
		return true
	}
	return false
}

func dependencyMethodsFirst(methods []Method) []Method {
	sort.SliceStable(methods, func(i, j int) bool {
		return methods[i].Dependency && !methods[j].Dependency
	})
	return methods
}

func mergeFields(existing, incoming map[string]Field, preferIncoming bool) map[string]Field {
	out := make(map[string]Field, len(existing)+len(incoming))
	for name, field := range existing {
		out[name] = field
	}
	for name, field := range incoming {
		if existingField, exists := out[name]; exists {
			if duplicateFieldDefsDiffer(existingField, field) {
				if preferIncoming {
					out[name] = field
				} else {
					out[name] = existingField
				}
				out[duplicateFieldMapKey(name, existingField)] = existingField
				out[duplicateFieldMapKey(name, field)] = field
				continue
			}
			if !preferIncoming {
				continue
			}
			out[name] = field
			continue
		}
		out[name] = field
	}
	return out
}

func duplicateFieldDefsDiffer(existing, incoming Field) bool {
	return !strings.EqualFold(existing.Type, incoming.Type) ||
		(!existing.Dependency && !incoming.Dependency && existing.SourceUnit != "" && incoming.SourceUnit != "" && existing.SourceUnit != incoming.SourceUnit)
}

func duplicateFieldMapKey(base string, field Field) string {
	file := filepath.Clean(field.File)
	if file == "." {
		file = ""
	}
	return base + "\x00" + file + "\x00" + fmt.Sprint(field.Dependency)
}

func mergeMethods(existing, incoming map[string]Method, preferIncoming bool) map[string]Method {
	out := make(map[string]Method, len(existing)+len(incoming))
	for name, method := range existing {
		out[name] = method
	}
	for name, method := range incoming {
		if existingMethod, exists := out[name]; exists {
			if duplicateMethodBodiesDiffer(existingMethod, method) {
				delete(out, name)
				widest := widestMethodAccess(existingMethod.Access, method.Access)
				existingMethod.Access = widest
				method.Access = widest
				out[duplicateMethodMapKey(name, existingMethod)] = existingMethod
				out[duplicateMethodMapKey(name, method)] = method
				continue
			}
			out[name] = mergeMethod(existingMethod, method, preferIncoming)
			continue
		}
		out[name] = method
	}
	return out
}

func duplicateMethodBodiesDiffer(existing, incoming Method) bool {
	return !sameMethodFile(existing.File, incoming.File) || existing.Dependency != incoming.Dependency
}

func sameMethodFile(left, right string) bool {
	return filepath.Clean(left) == filepath.Clean(right)
}

func duplicateMethodMapKey(base string, method Method) string {
	file := filepath.Clean(method.File)
	if file == "." {
		file = ""
	}
	return base + "\x00" + file + "\x00" + fmt.Sprint(method.Dependency)
}

func mergeMethod(existing, incoming Method, preferIncoming bool) Method {
	merged := existing
	if preferIncoming {
		merged = incoming
	}
	merged.Access = widestMethodAccess(existing.Access, incoming.Access)
	return merged
}

func widestMethodAccess(left, right string) string {
	if accessRank(right) > accessRank(left) {
		return right
	}
	return left
}

func accessRank(access string) int {
	switch strings.ToLower(strings.TrimSpace(access)) {
	case "private":
		return 1
	case "protected":
		return 2
	case "global", "webservice":
		return 4
	default:
		return 3
	}
}

func mergeStrings(existing, incoming []string) []string {
	out := make([]string, 0, len(existing)+len(incoming))
	seen := make(map[string]bool, len(existing)+len(incoming))
	for _, value := range append(append([]string(nil), existing...), incoming...) {
		key := strings.ToLower(value)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, value)
	}
	return out
}

func orderedFieldNames(fields map[string]Field, order []string) []string {
	out := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, name := range order {
		if _, ok := fields[name]; ok && !seen[name] {
			out = append(out, name)
			seen[name] = true
		}
	}
	missing := make([]string, 0, len(fields)-len(out))
	for name := range fields {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	out = append(out, missing...)
	return out
}

// runStaticInitializers fills the static variables of a class in the order of
// their declarations. A variable is null for the code before its declaration.
//
// NATIVE Plain TypeInt BlockReads AssignLate Trace internal/apextest/testdata/conformance/static-initializer-order/org.tsv saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) runStaticInitializers(class Class) error {
	owner := class.runtimeName()
	literals := vm.unsetStaticLiterals(class)
	for i, initializer := range class.StaticInitializers {
		vm.writeStaticLiterals(owner, literals[i], true)
		if initializer.Name == "" {
			initializer.Name = class.Name + ".<static_init>"
		}
		if owner != "" {
			initializer.ClassName = owner
		}
		initializer.IsStatic = true
		if _, err := vm.callMethod(initializer, nil, &Result{}); err != nil {
			return err
		}
	}
	vm.writeStaticLiterals(owner, literals[len(class.StaticInitializers)], true)
	return nil
}

// unsetStaticLiterals clears the static variables whose literal stands behind
// executable static code. It returns their names by the index of the code they
// stand before. A value stored from outside before the class runs stays.
//
// NATIVE WrMade WoWord WoInt WoFlag internal/apextest/testdata/conformance/static-initializer-order/org.tsv saved 50.0, 62.0, 67.0, 68.0
func (vm *VM) unsetStaticLiterals(class Class) map[int][]string {
	owner := runtimeClassName(class)
	current, ok := vm.classEntry(owner)
	if !ok || len(class.StaticInitializers) == 0 {
		return nil
	}
	var literals map[int][]string
	var unset []string
	for _, name := range orderedFieldNames(class.StaticFields, class.StaticFieldOrder) {
		field := class.StaticFields[name]
		if field.InitializerLine == 0 {
			continue
		}
		index := literalInitializerIndex(class.StaticInitializers, field)
		if index == 0 || !sameLiteral(current.StaticFields[name].Value, defaultValue(field.Type, field.InitialValue)) {
			continue
		}
		if literals == nil {
			literals = make(map[int][]string)
		}
		literals[index] = append(literals[index], name)
		unset = append(unset, name)
	}
	vm.writeStaticLiterals(owner, unset, false)
	return literals
}

// sameLiteral compares two values of a literal initializer: null, a Boolean, a
// number or a text.
func sameLiteral(a, b Value) bool {
	return a.Kind == b.Kind && a.Text == b.Text && a.Bool == b.Bool && a.Int == b.Int && a.Decimal == b.Decimal
}

// writeStaticLiterals gives the named static variables of a class their
// literals, or null, and stores the class once.
func (vm *VM) writeStaticLiterals(owner string, names []string, fill bool) {
	if len(names) == 0 {
		return
	}
	class, ok := vm.ensureMutableClass(owner)
	if !ok {
		return
	}
	flatHeap, listed := vm.heapStaticFlatOK, vm.staticHeapListed()
	previous := make([]Value, len(names))
	for i, name := range names {
		field := class.StaticFields[name]
		previous[i] = field.Value
		literal := Value{}
		if fill {
			literal = field.InitialValue
		}
		field.Value = defaultValue(field.Type, literal)
		class.StaticFields[name] = field
	}
	vm.storeStaticClassValue(class)
	// Enter each write in the static heap as writeStaticFieldValue does.
	for i, name := range names {
		if i > 0 {
			flatHeap, listed = vm.heapStaticFlatOK, vm.staticHeapListed()
			vm.staleStaticHeap()
		}
		value := class.StaticFields[name].Value
		if flatHeap {
			vm.repriceStaticScalar(class.StaticFields, previous[i], value)
		}
		if listed && !vm.heapStaticFlatOK {
			vm.heapStaticListKept = vm.relistStaticHeapField(class.StaticFields, name, previous[i], value)
		}
		vm.replaceStaticValueRefsInField(previous[i], value, canonicalStaticFieldLocationForClass(class, owner, name))
	}
}

// ensureClassInitialized runs the static code of a class at its first use. The
// static code of the superclass waits for the first use of the superclass: its
// own member, or its constructor when an object of the subclass is made.
// NATIVE apextest/testdata/conformance/static-superclass-order/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func (vm *VM) ensureClassInitialized(className string) error {
	if vm.staticInitSettled(className) {
		return nil
	}
	class, ok := vm.lookupClass(className)
	if !ok {
		return nil
	}
	canonical := class.runtimeName()
	if vm.staticInitState == nil {
		vm.staticInitState = make(map[string]staticInitState)
	}
	switch vm.staticInitState[canonical] {
	case staticInitDone:
		if len(vm.staticFailures) != 0 {
			return vm.unseenStaticFailure(canonical)
		}
		return nil
	case staticInitRunning:
		return nil
	}
	delete(vm.staticFailures, canonical)
	vm.staticInitState[canonical] = staticInitRunning
	initBytes := vm.heapStaticInitializationBytes(&class)
	if vm.coverage != nil {
		vm.coverage.CoverClassInit(canonical, true)
	}
	vm.unsetFinalStatics(class)
	if err := vm.runStaticInitializers(class); err != nil {
		// The code does not run again. What stands behind the failure stays null.
		// NATIVE ThrTwice ThrFirst ThrNew ThrField internal/apextest/testdata/conformance/static-initializer-order/org.tsv saved 50.0, 62.0, 67.0, 68.0
		vm.staticInitState[canonical] = staticInitDone
		vm.recordStaticFailure(canonical, err)
		return err
	}
	vm.staticInitState[canonical] = staticInitDone
	// Unadjusted triggers use the ordinary class total, even in a saved
	// test. The saved and ordinary totals are mutually exclusive.
	vm.limits.heapClassBytes += initBytes
	if entry := vm.testExecutionEntry; entry != nil && entry.heapClass != "" {
		if !strings.EqualFold(canonical, entry.heapClass) {
			entry.heapBase += class.SavedLineBytes + initBytes
			if vm.heapMaySample && vm.tracksSavedTestHeapOperands() && class.APIVersion == vm.currentMethod.APIVersion {
				entry.heapSampleExtra += savedPropertyBytes(&class)
			}
			return vm.checkSavedClassLoadHeap(&class)
		}
		return nil
	}
	vm.limits.heapTestClassBytes += initBytes
	if class.SavedLineBytes > 0 && (vm.anonymousEntryBytes() != 0 || vm.anonymousEntry && vm.heapLoops.trigger != nil) {
		vm.anonymousHeap.bytes += class.SavedLineBytes
	}
	distinctClass := vm.testExecutionEntry != nil && vm.currentMethod.ClassName != "" &&
		!strings.EqualFold(canonical, vm.currentMethod.ClassName) &&
		!class.PlatformType && len(class.EnumValues) == 0
	loadedClass := distinctClass && vm.hasNativeHostedExpressionSizes()
	sampledLoad := distinctClass && vm.limits.heapSampleCount != 0 && vm.samplesSavedTestOperandSizes()
	if loadedClass || sampledLoad && len(class.Methods) != 0 {
		vm.limits.heapClassBytes++
	}
	// A saved named test already retained its entry class at startup.
	// Each other initialized source class retains its declaration line table.
	if entry := vm.testExecutionEntry; entry != nil && entry.heapBase > 0 && !class.PlatformType && !class.Dependency && len(class.EnumValues) == 0 {
		if !strings.EqualFold(canonical, entry.className) {
			if sampledLoad {
				// The explicit sample charges one byte for a class with methods.
				if len(class.Methods) != 0 {
					vm.limits.heapTestClassBytes++
				}
			} else {
				vm.limits.heapTestClassBytes += heapDeclarationLineBytes(class)
			}
		}
	} else if loadedClass {
		vm.limits.heapTestClassBytes++
	}
	return nil
}
