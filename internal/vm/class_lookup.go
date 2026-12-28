package vm

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexlang"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

type runtimeClassNameCacheKey struct {
	Namespace string
	Name      string
}

type frozenClassLookup struct {
	generation uint64
	// units holds the method bodies bound for this generation; see bound.go.
	units   sync.Map // bunitKey -> *bunit
	schemas bfew[uint64]
	pool    bpool
	// keys maps canonical class names to live Classes keys. On a root
	// generation (base == nil) it is complete. On a layer it holds only the
	// keys whose result differs from base, where "" hides the base entry.
	keys map[string]string
	// base is the root generation a layer was registered on. written lists
	// the Classes keys a layer's runtime wrote since base, cumulatively.
	base    *frozenClassLookup
	written map[string]struct{}
	// platformOver is the generation this layer adds only platform classes to.
	platformOver *frozenClassLookup

	// Derived artifacts of this generation, shared like keys. A nil
	// searchEntries or copyPlan disables layering on this generation.
	searchEntries  []classNameSearchEntry
	topLevel       map[string]topLevelClassLookup
	copyPlan       *classCopyPlan
	enumSuffixKeys map[string][]string

	// These roots describe the class map at freeze, including its static field
	// map identities. Eager clones and VMs with class writes use local roots.
	heapStaticClasses   map[string]Class
	heapStaticRootsOnce sync.Once
	heapStaticRoots     []map[string]Field
	heapStaticRootsOK   bool

	// contributors maps each root key to every Classes key that writes it
	// in a full build. It is built once, by the first registering clone.
	contributorsOnce  sync.Once
	contributorsReady atomic.Bool
	contributors      map[string][]string

	// overrideCandidates caches uniqueConcreteOverride's type filter for
	// clones of this generation whose org is a stamped runtime generation;
	// see concreteOverrideCandidateKey.
	overrideCandidates sync.Map

	// siteAnswers keeps for the clones of this generation what a call site
	// binds to; see sharedSiteKey.
	siteAnswers     sync.Map
	siteAnswerCount atomic.Int64

	// namespaceAliases is built lazily, once per namespace, by the first clone
	// that queries it and then shared by every clone of this generation.
	namespaceMu      sync.RWMutex
	namespaceAliases map[string]map[string]namespaceClassAlias

	// staticNames is built by the first clone that needs it.
	staticNames atomic.Pointer[staticFieldNames]
}

type namespaceClassAlias struct {
	Alias string
	Name  string
	OK    bool
}

var (
	runtimeClassNameCacheMu sync.RWMutex
	runtimeClassNameCache   = make(map[runtimeClassNameCacheKey]string)
)

const (
	// Managed-package runtimes exercise tens of thousands of distinct raw
	// type-name spellings per worker. Keep the overlay above that working set
	// while retaining explicit memory bounds for pathological inputs.
	maxClassLookupNameCacheEntries = 64 << 10
	maxClassLookupNameCacheBytes   = 8 << 20
)

var nextClassLookupGeneration atomic.Uint64

func (vm *VM) classNamespace(className string) string {
	if vm.classNamespaceCache == nil {
		vm.classNamespaceCache = make(map[string]string)
	}
	cacheKey := strings.TrimSpace(className)
	if cacheKey != "" {
		if namespace, ok := vm.classNamespaceCache[cacheKey]; ok {
			return namespace
		}
	}
	class, ok := vm.lookupClassRaw(className)
	if !ok {
		if resolved, found := vm.resolveClassName(className); found {
			class, ok = vm.lookupClassRaw(resolved)
		}
	}
	if !ok {
		for _, triggers := range vm.Triggers {
			for _, trigger := range triggers {
				if strings.EqualFold(trigger.Name, className) {
					namespace := trigger.Namespace
					if cacheKey != "" {
						vm.classNamespaceCache[cacheKey] = namespace
					}
					return namespace
				}
			}
		}
		if cacheKey != "" {
			vm.classNamespaceCache[cacheKey] = ""
		}
		return ""
	}
	if cacheKey != "" {
		vm.classNamespaceCache[cacheKey] = class.Namespace
	}
	return class.Namespace
}
func (vm *VM) currentCallerNamespaceUncached() string {
	if vm.currentTrigger && len(vm.activeTriggerNamespaces) > 0 {
		return strings.TrimSpace(vm.activeTriggerNamespaces[len(vm.activeTriggerNamespaces)-1])
	}
	if vm.currentMethod.SourceContextBound || vm.currentMethod.isTrigger {
		return strings.TrimSpace(vm.currentMethod.Namespace)
	}
	if vm.currentMethodMatchesExecutionClass() {
		if ns := vm.classNamespace(vm.currentMethod.ClassName); ns != "" {
			return ns
		}
		if owner := classNameFromMethod(vm.currentMethod.Name); owner != "" && !strings.EqualFold(owner, vm.currentMethod.ClassName) {
			if ns := vm.classNamespace(owner); ns != "" {
				return ns
			}
		}
	}
	if count := len(vm.activeTriggerNamespaces); count > 0 {
		if ns := strings.TrimSpace(vm.activeTriggerNamespaces[count-1]); ns != "" {
			return ns
		}
	}
	if ns := vm.activeTriggerNamespace(); ns != "" {
		return ns
	}
	if ns := vm.currentTriggerNamespace(); ns != "" {
		return ns
	}
	if strings.TrimSpace(vm.currentClass) != "" && vm.classNamespace(vm.currentClass) == "" {
		if ns := strings.TrimSpace(vm.currentNamespace); ns != "" {
			return ns
		}
	}
	if ns := vm.classNamespace(vm.currentClass); ns != "" {
		return ns
	}
	if ns := strings.TrimSpace(vm.currentNamespace); ns != "" {
		return ns
	}
	return ""
}
func (vm *VM) currentMethodMatchesExecutionClass() bool {
	methodClass := strings.TrimSpace(vm.currentMethod.ClassName)
	if methodClass == "" {
		return false
	}
	currentClass := strings.TrimSpace(vm.currentClass)
	return currentClass == "" || vm.sameAccessScope(currentClass, methodClass)
}
func (vm *VM) currentTriggerNamespace() string {
	if strings.TrimSpace(vm.currentClass) == "" {
		return ""
	}
	return vm.triggerNamespaceByName(vm.currentClass)
}
func (vm *VM) activeTriggerNamespace() string {
	for i := len(vm.callStack) - 1; i >= 0; i-- {
		symbol := strings.TrimSpace(vm.callStack[i].Symbol)
		if symbol == "" {
			continue
		}
		if ns := vm.triggerNamespaceByName(symbol); ns != "" {
			return ns
		}
	}
	return ""
}
func (vm *VM) triggerNamespaceByName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	cacheKey := triggerNamespaceLookupKey{CurrentNamespace: strings.TrimSpace(vm.currentNamespace), Name: name}
	if vm.triggerNamespaceCache == nil {
		vm.triggerNamespaceCache = make(map[triggerNamespaceLookupKey]string)
	}
	if cached, ok := vm.triggerNamespaceCache[cacheKey]; ok {
		return cached
	}
	for _, triggers := range vm.Triggers {
		for _, trigger := range triggers {
			vm.work.triggerNamespaceVisits++
			if !strings.EqualFold(trigger.Name, name) {
				continue
			}
			if ns := strings.TrimSpace(trigger.Namespace); ns != "" {
				vm.triggerNamespaceCache[cacheKey] = ns
				return ns
			}
			ns := strings.TrimSpace(vm.currentNamespace)
			vm.triggerNamespaceCache[cacheKey] = ns
			return ns
		}
	}
	vm.triggerNamespaceCache[cacheKey] = ""
	return ""
}
func (vm *VM) classForAccess(className string) (Class, bool) {
	if vm.classForAccessCache == nil {
		vm.classForAccessCache = make(map[classForAccessKey]classForAccessLookup)
	}
	cacheKey := classForAccessKey{
		ClassName:        strings.TrimSpace(className),
		CurrentClass:     strings.TrimSpace(vm.currentClass),
		CurrentNamespace: strings.TrimSpace(vm.currentNamespace),
	}
	if cached, ok := vm.classForAccessCache[cacheKey]; ok {
		return cached.Class, cached.OK
	}
	store := func(class Class, ok bool) (Class, bool) {
		vm.classForAccessCache[cacheKey] = classForAccessLookup{Class: class, OK: ok}
		return class, ok
	}
	if className != "" && !strings.Contains(className, ".") && vm.currentClass != "" {
		if currentNS := strings.TrimSpace(vm.currentNamespace); currentNS != "" {
			if class, ok := vm.lookupClassInNamespace(currentNS, className); ok {
				return store(class, true)
			}
		}
		if callerNS := vm.classNamespace(vm.currentClass); callerNS != "" {
			if class, ok := vm.lookupClassInNamespace(callerNS, className); ok {
				return store(class, true)
			}
		}
		if class, ok := vm.lookupClassInNamespace("", className); ok {
			return store(class, true)
		}
	}
	class, ok := vm.classEntry(className)
	if !ok {
		if resolved, found := vm.resolveClassName(className); found {
			class, ok = vm.classEntry(resolved)
		}
	}
	return store(class, ok)
}

// lookupClassInNamespace returns the class with its members built;
// lookupClassInNamespaceRaw leaves a lazy shell unbuilt.
func (vm *VM) lookupClassInNamespace(namespace, className string) (Class, bool) {
	class, ok := vm.lookupClassInNamespaceRaw(namespace, className)
	return resolveLazy(class), ok
}

func (vm *VM) lookupClassInNamespaceRaw(namespace, className string) (Class, bool) {
	vm.bindGatedPlatformClassInNamespace(namespace, className)
	rawKey := namespaceClassRawKey{Namespace: namespace, ClassName: className}
	if cached, ok := vm.namespaceClassRawLookup[rawKey]; ok {
		return cached.Class, cached.OK
	}
	class, ok := vm.lookupClassInNamespaceUncached(namespace, className)
	if vm.namespaceClassRawLookup == nil || len(vm.namespaceClassRawLookup) >= maxAccessMemoEntries {
		// Dynamic type names can mint unbounded raw keys; drop the memo at the cap.
		vm.namespaceClassRawLookup = make(map[namespaceClassRawKey]namespaceClassLookup)
	}
	vm.namespaceClassRawLookup[rawKey] = namespaceClassLookup{Class: class, OK: ok}
	return class, ok
}
func (vm *VM) lookupClassInNamespaceUncached(namespace, className string) (Class, bool) {
	if vm.namespaceClassLookup == nil {
		vm.namespaceClassLookup = make(map[string]map[string]namespaceClassLookup)
	}
	className = strings.TrimSpace(className)
	if className == "" {
		return Class{}, false
	}
	nsKey := strings.ToLower(strings.TrimSpace(namespace))
	shortKey := strings.ToLower(shortTypeName(className))
	if classesByShort, ok := vm.namespaceClassLookup[nsKey]; ok {
		result, found := classesByShort[shortKey]
		if !found || !result.OK {
			return Class{}, false
		}
		return result.Class, true
	}
	if aliases, ok := vm.frozenNamespaceAliases(nsKey); ok {
		// Resolve only the queried name. The raw-key memo keeps the answer, so
		// a clone never copies the whole namespace table to answer a few names.
		entry, found := aliases[shortKey]
		if !found || !entry.OK {
			return Class{}, false
		}
		if class, exists := vm.classEntryRaw(entry.Alias); exists {
			return class, true
		}
	}
	classesByShort := make(map[string]namespaceClassLookup)
	for _, entry := range vm.classNameSearchEntries() {
		class, ok := vm.lookupClassRaw(entry.Name)
		if !ok {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(class.Namespace), nsKey) {
			continue
		}
		if !strings.Contains(class.Name, ".") {
			key := strings.ToLower(strings.TrimSpace(class.Name))
			classesByShort[key] = namespaceClassLookup{Class: class, OK: true}
			continue
		}
		key := strings.ToLower(shortTypeName(class.Name))
		if existing, exists := classesByShort[key]; exists {
			if existing.OK && strings.Contains(existing.Class.Name, ".") && !strings.EqualFold(existing.Class.Name, class.Name) {
				classesByShort[key] = namespaceClassLookup{}
			}
			continue
		}
		classesByShort[key] = namespaceClassLookup{Class: class, OK: true}
	}
	vm.namespaceClassLookup[nsKey] = classesByShort
	result, found := classesByShort[shortKey]
	if !found || !result.OK {
		return Class{}, false
	}
	return result.Class, true
}

// frozenNamespaceAliases returns the per-namespace short-name alias table
// shared by every clone of one frozen generation. The shared table holds live
// Classes keys only; a clone reads the Class value for a name from its own
// Classes map when the name is first queried. Registration drops the frozen
// generation, so a changed class set never reads a stale table.
func (vm *VM) frozenNamespaceAliases(nsKey string) (map[string]namespaceClassAlias, bool) {
	frozen := vm.frozenClassLookup
	if frozen == nil {
		return nil, false
	}
	frozen.namespaceMu.RLock()
	aliases, ok := frozen.namespaceAliases[nsKey]
	frozen.namespaceMu.RUnlock()
	if ok {
		return aliases, true
	}
	aliases = vm.buildFrozenNamespaceClassAliases(frozen, nsKey)
	frozen.namespaceMu.Lock()
	defer frozen.namespaceMu.Unlock()
	if frozen.namespaceAliases == nil {
		frozen.namespaceAliases = make(map[string]map[string]namespaceClassAlias)
	}
	if existing, exists := frozen.namespaceAliases[nsKey]; exists {
		return existing, true
	}
	frozen.namespaceAliases[nsKey] = aliases
	return aliases, true
}

// buildFrozenNamespaceClassAliases mirrors the unshared table build in
// lookupClassInNamespace, recording the frozen alias each lookupClass call
// would resolve instead of the Class value.
func (vm *VM) buildFrozenNamespaceClassAliases(frozen *frozenClassLookup, nsKey string) map[string]namespaceClassAlias {
	aliases := make(map[string]namespaceClassAlias)
	for _, entry := range vm.classNameSearchEntries() {
		typeName := strings.TrimSpace(entry.Name)
		if typeName == "" {
			continue
		}
		alias, ok := frozen.resolve(typeName)
		if !ok {
			continue
		}
		class, ok := vm.classEntryRaw(alias)
		if !ok {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(class.Namespace), nsKey) {
			continue
		}
		if !strings.Contains(class.Name, ".") {
			key := strings.ToLower(strings.TrimSpace(class.Name))
			aliases[key] = namespaceClassAlias{Alias: alias, Name: class.Name, OK: true}
			continue
		}
		key := strings.ToLower(shortTypeName(class.Name))
		if existing, exists := aliases[key]; exists {
			if existing.OK && strings.Contains(existing.Name, ".") && !strings.EqualFold(existing.Name, class.Name) {
				aliases[key] = namespaceClassAlias{}
			}
			continue
		}
		aliases[key] = namespaceClassAlias{Alias: alias, Name: class.Name, OK: true}
	}
	return aliases
}

func (vm *VM) isSubclassUncached(child, parent string) bool {
	if resolved, ok := vm.resolveClassName(child); ok {
		child = resolved
	}
	if resolved, ok := vm.resolveClassName(parent); ok {
		parent = resolved
	}
	seen := make(map[string]bool)
	for child != "" {
		key := canonicalClassLookupKey(child)
		if seen[key] {
			return false
		}
		seen[key] = true
		class, ok := vm.lookupClassRaw(child)
		if !ok {
			return false
		}
		superClass := vm.resolvedSuperClassName(class)
		if strings.EqualFold(superClass, parent) || vm.classNamesReferToSameRuntimeType(superClass, parent) {
			return true
		}
		child = superClass
	}
	return false
}
func (vm *VM) splitClassMember(name string) (string, string, bool) {
	return vm.splitClassMemberPath(name, true)
}

// splitStaticFieldMember splits a static field read or assignment target.
// The bare EventBus.publish receiver rule applies only to method calls.
func (vm *VM) splitStaticFieldMember(name string) (string, string, bool) {
	return vm.splitClassMemberPath(name, false)
}

// splitClassMemberPathUncached cuts a dotted path behind the longest class. itself
// says that class is a part of name, not a text of the registry.
func (vm *VM) splitClassMemberPathUncached(name string, call bool) (class, member string, itself, ok bool) {
	eventBusPublish := call && strings.EqualFold(name, "EventBus.publish")
	if eventBusPublish {
		if resolved, ok := vm.resolveScopedEventBusPublisher(); ok {
			return resolved, "publish", false, true
		}
	}
	for dot := strings.LastIndexByte(name, '.'); dot >= 0; dot = strings.LastIndexByte(name[:dot], '.') {
		className, member := name[:dot], name[dot+1:]
		if !eventBusPublish && !strings.Contains(className, ".") && vm.currentClass != "" {
			// Only an enclosing class can outrank an inherited type. Stop at the namespace.
			// NATIVE static_member_subclass_qualifier/org.tsv:10-13,46-49,58-61
			if call && strings.Contains(vm.currentClass, ".") {
				if lexical, ok := findLexicalNestedType(vm.currentClass, className, vm.lookupDeclaredNestedType, vm.declaredOuterName); ok {
					return lexical, member, false, true
				}
			}
			if resolved, ok := vm.resolveNestedTypeInClassHierarchy(vm.currentClass, className); ok {
				return resolved, member, false, true
			}
		}
		if resolved, itself, ok := vm.resolveClassNameWithNestedScope(className, !eventBusPublish); ok {
			return resolved, member, itself, true
		}
		if generated, ok := lookupGeneratedPlatformTypeNamed(className); ok {
			return generated.Name, member, false, true
		}
		if class, ok := vm.resolveEnumClass(className); ok {
			return class.Name, member, false, true
		}
	}
	return "", "", false, false
}
func apexIdentifierStartsUpper(name string) bool {
	if name == "" {
		return false
	}
	first := name[0]
	return first >= 'A' && first <= 'Z'
}

// typeTokenName gives each resolved record a stable qualified identity, including
// records nested in generic Type tokens. Class declarations retain their identity.
func (vm *VM) typeTokenName(name string) string {
	// SObject is the record base type, not a concrete schema declaration.
	if strings.EqualFold(canonicalRuntimePlatformType(name), "SObject") {
		return "SObject"
	}
	if record, ok := vm.explicitSchemaRecordType(name); ok {
		if strings.EqualFold(record, "SObject") {
			return "SObject"
		}
		return "Schema." + record
	}
	if strings.HasSuffix(name, "[]") {
		return vm.typeTokenName(strings.TrimSuffix(name, "[]")) + "[]"
	}
	if args, ok := genericTypeArgs(name); ok {
		base, _ := genericBaseName(name)
		for i := range args {
			args[i] = vm.typeTokenName(args[i])
		}
		return base + "<" + strings.Join(args, ",") + ">"
	}
	if _, class := vm.lookupClassRaw(name); class {
		return name
	}
	if record, ok := vm.resolveObjectName(name); ok {
		return "Schema." + record
	}
	if vm.isSObjectLikeType(name) {
		return "Schema." + name
	}
	return name
}

// Record identity is private metadata so the existing Type display and scalar
// payload stay unchanged. A later class registration cannot redirect the token.
const reflectionTypeIdentityField = "__gladeTypeIdentity"

func (vm *VM) markReflectionTypeToken(value Value, name string) Value {
	identity := vm.typeTokenName(name)
	if identity != typeValueText(value) {
		if value.Fields == nil {
			value.Fields = make(map[string]Value)
		}
		value.Fields[reflectionTypeIdentityField] = String(identity)
	}
	return value
}

func (vm *VM) reflectionTypeToken(name string) Value {
	display := name
	if record, ok := vm.explicitSchemaRecordType(name); ok {
		display = record
	}
	return vm.markReflectionTypeToken(platformScalar("Type", triggerDisplayName(display)), name)
}

// typeForNameDollarNested spells a namespace-qualified nested class written as
// "ns.Outer$Inner" as "ns.Outer.Inner". Native rows
// (namespace_forname_nested d5_Pb, API 40.0/62.0/67.0, namespaced project):
// the single-argument form finds a public nested class under that spelling,
// and a private one stays null. Only the caller's own namespace prefix is
// rewritten; other spellings keep their previous result.
func (vm *VM) typeForNameDollarNested(name string) string {
	namespace := vm.currentCallerNamespace()
	if namespace == "" || strings.Count(name, "$") != 1 || !hasPrefixFold(name, namespace+".") {
		return name
	}
	rest := name[len(namespace)+1:]
	if strings.Contains(rest, ".") || strings.HasPrefix(rest, "$") || strings.HasSuffix(rest, "$") {
		return name
	}
	return name[:len(namespace)+1] + strings.Replace(rest, "$", ".", 1)
}

func (vm *VM) typeForName(namespace, name string, explicitNamespace bool) Value {
	// A dynamic name of a gated platform namespace requests it, as a static
	// mention in source does; the lookup below late-binds its stub class.
	if namespace != "" {
		typesys.RequestGatedPlatformNamespaceFor(namespace + "." + name)
	} else {
		typesys.RequestGatedPlatformNamespaceFor(name)
	}
	if strings.EqualFold(namespace, "ConnectApi") || namespace == "" && hasPrefixFold(name, "ConnectApi.") {
		typesys.RequestConnectAPIShape()
		qualified := name
		if namespace != "" {
			qualified = namespace + "." + name
		}
		if _, _, missing := connectAPIReflectionFailure(qualified, "forName"); missing {
			return Null
		}
	}
	if vm.Org != nil && namespace == "" && !explicitNamespace &&
		strings.EqualFold(name, "CampaignInfluence") && !vm.Org.AllowsStandardObject(name) {
		// Preserve user-class lookup; the captured setting controls the schema
		// alias even when the unlicensed object is not queryable.
		if class, ok := vm.lookupClassRaw(name); !ok || class.PlatformType {
			if vm.Org.HasFeature("CampaignInfluence2Enabled") {
				return vm.reflectionTypeToken("Schema.CampaignInfluence")
			}
			return Null
		}
	}
	if vm.Org != nil && namespace == "" && hasPrefixFold(name, "Schema.") &&
		!vm.allowsStandardObject(name[len("Schema."):]) {
		// Native unlicensed campaign shapes expose this type token after the
		// setting is enabled, despite rejecting describe and dynamic queries.
		if strings.EqualFold(name, "Schema.CampaignInfluence") && vm.Org.HasFeature("CampaignInfluence2Enabled") {
			return vm.reflectionTypeToken("Schema.CampaignInfluence")
		}
		return Null
	}
	// The platform Network class remains available when its schema object is off.
	if namespace == "" && strings.EqualFold(name, "Schema.Network") && (vm.Org == nil || !vm.Org.AllowsStandardObject("Network")) {
		return Null
	}
	// R195: forName does not trim a type-name argument.
	if name == "" || name != strings.TrimSpace(name) {
		return Null
	}
	const networkClass = "System.Network"
	// Native API 50.0, 56.0 and 68.0 expose the System class through
	// these qualified lookups independently of schema availability.
	if !explicitNamespace && strings.EqualFold(name, networkClass) ||
		strings.EqualFold(namespace, "System") && strings.EqualFold(name, "Network") {
		return vm.reflectionTypeToken(networkClass)
	}
	if namespace == "" && strings.EqualFold(name, "UserInfo") {
		if class, ok := vm.lookupClassRaw(name); !ok || class.PlatformType {
			return vm.reflectionTypeToken("System.UserInfo")
		}
	}
	if namespace == "" && strings.EqualFold(name, "System.UserInfo") ||
		strings.EqualFold(namespace, "System") && (strings.EqualFold(name, "UserInfo") || strings.EqualFold(name, "System.UserInfo")) {
		return vm.reflectionTypeToken("System.UserInfo")
	}
	if namespace != "" && strings.EqualFold(name, "System.UserInfo") &&
		vm.legacyPlainDeveloperTypeLookup() && vm.unregisteredTypeLookupNamespace(namespace) {
		// Grid int6 methodfixture-9e776bb5cfd4bb37b761e42f (API 50–59):
		// the fully qualified UserInfo class resolves despite a missing namespace.
		return vm.reflectionTypeToken("System.UserInfo")
	}
	// R185/R187: qualified schema records and System interfaces are visible
	// through the single-name overload; System scalar aliases are not.
	if namespace == "" && hasPrefixFold(name, "Schema.") {
		if _, namedOnly := storage.ResolveNamedApexReferenceObjectName(name[len("Schema."):]); namedOnly && !vm.namedApexReferenceClassShadow(name) &&
			(explicitNamespace || !vm.namedApexReferenceReflectionAvailable()) {
			return Null
		}
		if record, ok := vm.explicitSchemaRecordType(name); ok {
			return vm.reflectionTypeToken("Schema." + record)
		}
	}
	if namespace == "" {
		for _, visible := range []string{"System.Callable", "System.Schedulable", "System.SchedulableContext"} {
			if strings.EqualFold(name, visible) && (visible == "System.Callable" || !explicitNamespace) {
				return vm.reflectionTypeToken(visible)
			}
		}
	}
	// The single-name overload prefers a schema record even when a project
	// class has the same name. Empty/null explicit namespaces keep class lookup.
	if namespace == "" && !explicitNamespace {
		if record, ok := vm.resolveObjectName(name); ok && vm.allowsStandardObject(record) {
			return vm.reflectionTypeToken("Schema." + record)
		}
		if event, ok := standardChangeEventName(name); ok {
			return vm.reflectionTypeToken("Schema." + event)
		}
		// Native (standard_object_shape_compile b15): a standard object the
		// declared shape lacks is not found by Type.forName.
		if record, ok := storage.ResolveKnownStandardObjectName(name); ok {
			if vm.Org != nil && vm.Org.AllowsStandardObject(record) || vm.Org == nil && record != "Network" {
				return vm.reflectionTypeToken("Schema." + record)
			}
		}
	}
	if namespace != "" {
		if resolved, ok := generatedPlatformTypeForName(namespace, name); ok {
			return vm.reflectionTypeToken(resolved)
		}
		// Salesforce exposes concrete System exception types through the
		// two-argument overload, but the abstract Exception base type is not
		// returned from Type.forName('System', 'Exception').
		if strings.EqualFold(namespace, "System") &&
			!strings.EqualFold(name, "Exception") && isBuiltinExceptionType(name) {
			return vm.reflectionTypeToken("System." + exceptionTypeName(name))
		}
		var legacyNestedClass Class
		for _, candidate := range namespaceTypeNameCandidates(namespace, name) {
			if class, ok := vm.lookupClassRaw(candidate); ok && !methodHasModifier(class.Modifiers, AnonymousClassModifier) {
				classNamespace := class.Namespace
				if classNamespace == "" && vm.Org != nil {
					classNamespace = vm.Org.Namespace
				}
				if !strings.EqualFold(classNamespace, namespace) {
					if vm.legacyLocalNestedTypeNamespace(class, classNamespace, namespace, name, candidate) {
						legacyNestedClass = class
					}
					continue
				}
				if !vm.typeForNameNestedClassVisible(class, namespace, name) {
					return Null
				}
				return vm.reflectionTypeToken(typeForNameClassToken(namespace, class))
			}
		}
		if objectName, ok := vm.localNamespaceSObjectTypeForName(namespace, name); ok {
			return vm.reflectionTypeToken(objectName)
		}
		// Native rows (scratch org): below API 60, forName('Schema', sObject)
		// returns the SObject type; from API 60 it returns null.
		if strings.EqualFold(namespace, "Schema") && apexversion.Before(vm.currentMethod.APIVersion, 60) {
			// Grid int6 anonfixture-a6c31ec8246f50d34750ecce (API 50–59):
			// the default Developer shape has no CampaignInfluence type token.
			if strings.EqualFold(name, "CampaignInfluence") && vm.legacyPlainDeveloperTypeLookup() &&
				!vm.Org.AllowsStandardObject(name) && !vm.Org.HasFeature("CampaignInfluence2Enabled") {
				return Null
			}
			if record, ok := vm.resolveObjectName(name); ok {
				return vm.reflectionTypeToken("Schema." + record)
			}
			if record, ok := storage.ResolveKnownStandardObjectName(name); ok {
				return vm.reflectionTypeToken("Schema." + record)
			}
			// NATIVE reference_only_sharing/names-org.tsv fsme_two_schema:
			// found at 50.0-58.0, null at 62.0-68.0.
			if record, ok := vm.namedApexReferenceObjectName(name); ok && vm.namedApexReferenceReflectionAvailable() {
				return vm.reflectionTypeToken("Schema." + record)
			}
		}
		if legacyNestedClass.Name != "" && vm.typeForNameNestedClassVisible(legacyNestedClass, namespace, legacyNestedClass.Name) {
			return vm.reflectionTypeToken(typeForNameClassToken(namespace, legacyNestedClass))
		}
		return Null
	}
	if resolved, ok := vm.resolveClassName(name); ok {
		class, found := vm.lookupClassRaw(resolved)
		// The bare name reaches the System class after schema lookup and
		// respects a resolved source declaration.
		if !explicitNamespace && strings.EqualFold(name, "Network") && (!found || class.PlatformType) {
			return vm.reflectionTypeToken(networkClass)
		}
		if found && !methodHasModifier(class.Modifiers, AnonymousClassModifier) {
			// A single-name lookup of a schema alias is global, unlike a
			// lexical class literal. API 62/67 keep the platform type visible
			// even when the caller declares a same-named nested source class.
			if !explicitNamespace && class.Nested && !class.PlatformType && !strings.Contains(name, ".") {
				if alias, ok := platformShortTypeAlias(name); ok {
					if platform, captured := schemaMetadataClassAlias(alias); captured {
						return vm.reflectionTypeToken(platform)
					}
				}
			}
			if !vm.typeForNameNestedClassVisible(class, namespace, name) {
				return Null
			}
			if class.PlatformType && !strings.EqualFold(name, "Network") {
				if record, known := storage.ResolveKnownStandardObjectName(name); known && vm.Org != nil && !vm.Org.AllowsStandardObject(record) {
					return Null
				}
			}
			// H01/H05 API62/67/68 local observations also hide private
			// top-level tests through empty/null explicit namespaces.
			if !strings.Contains(name, ".") && !typeForNameClassVisible(class) &&
				(!explicitNamespace || class.Namespace == "" && vm.currentCallerNamespace() == "") {
				return Null
			}
			return vm.reflectionTypeToken(vm.classTypeToken(class))
		}
		if !found {
			if record, known := storage.ResolveKnownStandardObjectName(strings.TrimPrefix(resolved, "Schema.")); known && !strings.EqualFold(record, "Network") && vm.Org != nil && !vm.Org.AllowsStandardObject(record) {
				return Null
			}
			return vm.reflectionTypeToken(resolved)
		}
	}
	// NATIVE reference_only_sharing/names-org.tsv fsme_two_null, fsme_two_empty:
	// an empty or null namespace finds it as well.
	if record, ok := vm.namedApexReferenceObjectName(name); ok && vm.namedApexReferenceReflectionAvailable() {
		return vm.reflectionTypeToken("Schema." + record)
	}
	if vm.outboundTemplateStockRowType(name) {
		return vm.reflectionTypeToken("Schema." + storage.OutboundTemplateViewName)
	}
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(name); ok && vm.allowsStandardObject(canonical) {
			return vm.reflectionTypeToken("Schema." + canonical)
		}
	}
	if hasPrefixFold(name, "System.") {
		return Null
	}
	if resolved, ok := vm.resolveTypeNameToken(name); ok {
		if class, exists := vm.lookupClassRaw(resolved); exists && methodHasModifier(class.Modifiers, AnonymousClassModifier) {
			return Null
		}
		if record, known := storage.ResolveKnownStandardObjectName(strings.TrimPrefix(resolved, "Schema.")); known && !strings.EqualFold(record, "Network") && vm.Org != nil && !vm.Org.AllowsStandardObject(record) {
			return Null
		}
		return vm.reflectionTypeToken(resolved)
	}
	if !explicitNamespace && name == "ANY" {
		// After user-class lookup, the exact unqualified token also resolves
		// in legacy anonymous, named, and saved test Apex in the captured contexts.
		savedTest := vm.testContext != nil && vm.currentMethod.ClassName != ""
		legacy := (apexversion.Range{Since: 50, Until: 62}).Allows(vm.currentMethod.APIVersion) &&
			(savedTest || vm.currentCallerNamespace() == "")
		if vm.collectionCastReflectionEnabled() || legacy {
			return vm.reflectionTypeToken("Object")
		}
	}
	if !explicitNamespace {
		if alias, ok := vm.rawListReflectionAlias(name); ok {
			return vm.reflectionTypeToken(alias)
		}
	}
	if record, ok := storage.ResolveKnownStandardObjectName(name); ok && vm.Org != nil && !vm.Org.AllowsStandardObject(record) {
		return Null
	}
	if isBuiltinTypeName(name) || isGenericTypeName(name) || isCommonSObjectTypeName(name) {
		return vm.reflectionTypeToken(name)
	}
	return Null
}
func (vm *VM) localNamespaceSObjectTypeForName(namespace, name string) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	namespace = strings.TrimSpace(namespace)
	name = strings.TrimSpace(name)
	if namespace == "" || name == "" {
		return "", false
	}
	candidates := []string{name}
	if strings.Contains(name, ".") {
		_, rest, _ := strings.Cut(name, ".")
		if rest != "" {
			candidates = append(candidates, rest)
		}
	}
	for _, candidate := range candidates {
		prefixed := storage.NamespaceTokenName(namespace, candidate)
		for _, objectCandidate := range []string{candidate, prefixed} {
			if objectName, ok := vm.resolveObjectName(objectCandidate); ok && sObjectBelongsToNamespace(objectName, namespace) {
				return objectName, true
			}
		}
	}
	return "", false
}
func sObjectBelongsToNamespace(objectName, namespace string) bool {
	prefix := strings.TrimSpace(namespace) + "__"
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(objectName)), strings.ToLower(prefix))
}
func generatedPlatformTypeForName(namespace, name string) (string, bool) {
	name = strings.TrimSpace(name)
	namespace = strings.TrimSpace(namespace)
	if name == "" {
		return "", false
	}
	candidates := []string{name}
	if namespace != "" {
		qualifiedName := name
		if prefix, rest, ok := strings.Cut(name, "."); !ok || !strings.EqualFold(prefix, namespace) {
			qualifiedName = namespace + "." + name
		} else {
			qualifiedName = namespace + "." + rest
		}
		candidates = []string{qualifiedName}
	}
	for _, candidate := range candidates {
		if generated, ok := lookupGeneratedPlatformTypeNamed(candidate); ok {
			return generated.Name, true
		}
		if alias, ok := platformShortTypeAlias(candidate); ok {
			return alias, true
		}
	}
	return "", false
}

// Before API 60, a saved test can resolve a local qualified nested type
// despite a missing namespace. The caller still checks nested visibility.
func (vm *VM) legacyLocalNestedTypeNamespace(class Class, classNamespace, namespace, name, candidate string) bool {
	if vm.currentMethod.ClassName != "" && vm.testContext == nil ||
		!(apexversion.Range{Since: 50, Until: 60}).Allows(vm.currentMethod.APIVersion) ||
		classNamespace != "" || vm.currentCallerNamespace() != "" || !class.Nested ||
		class.PlatformType || class.Dependency || namespace != strings.TrimSpace(namespace) || strings.Contains(namespace, ".") {
		return false
	}
	if candidate == name {
		return true
	}
	// Grid int6 methodfixture-20db2c2b3ca3701b3c30ae55 (API 50–59):
	// a public local class is found when the outer name and inner name
	// are passed as the two separate arguments.
	outer, inner, nested := strings.Cut(class.Name, ".")
	return nested && !strings.Contains(name, ".") && strings.EqualFold(outer, namespace) &&
		strings.EqualFold(inner, name) && strings.EqualFold(class.Access, "public") &&
		!class.IsInterface && !class.IsAbstract && len(class.EnumValues) == 0
}

func (vm *VM) typeForNameNestedClassVisible(class Class, namespace, name string) bool {
	if methodHasModifier(class.Modifiers, TriggerTypeModifier) {
		return false
	}
	// Native rows (namespace_subscriber_members S05-S08): a subscriber cannot
	// look up a package's non-global nested class by name.
	if class.Dependency && class.Nested && class.Namespace != "" && !strings.EqualFold(class.Namespace, vm.currentCallerNamespace()) {
		return strings.EqualFold(class.Access, "global")
	}
	// Native rows (nested_type_visibility v13-v24, namespace_owner_nested_inventory
	// O09-O13), plain and namespaced orgs: a nested source class that is neither
	// public nor global is not found by name, from outside or inside its top-level
	// type and for default access as well as private.
	// Native rows (namespace_forname_independent): before API 28.0 such a class
	// is found. The calling class's API version decides, not the target's.
	if class.Nested && !class.Dependency && !class.PlatformType && strings.Contains(name, ".") && strings.Contains(class.Name, ".") && !vm.callerBeforeAPI(28) {
		switch strings.ToLower(class.Access) {
		case "public", "global":
		default:
			return false
		}
	}
	if class.Namespace != "" || vm.currentCallerNamespace() != "" ||
		(vm.Org != nil && strings.TrimSpace(vm.Org.Namespace) != "") ||
		!strings.Contains(name, ".") || !strings.Contains(class.Name, ".") {
		return true
	}
	// A local nested class is not found through an outer-name prefix with a
	// trailing separator, even when its qualified name is otherwise visible.
	if strings.HasSuffix(namespace, ".") {
		return false
	}
	// Local private nested classes are not discoverable by qualified name,
	// including from their declaring class. Class literals remain usable.
	return !strings.EqualFold(class.Access, "private")
}

func (vm *VM) legacyPlainDeveloperTypeLookup() bool {
	return (vm.currentMethod.ClassName == "" || vm.testContext != nil) &&
		(apexversion.Range{Since: 50, Until: 60}).Allows(vm.currentMethod.APIVersion) &&
		vm.Org != nil && vm.Org.Namespace == "" && vm.Org.HasFeature(project.PlainDeveloperObjectShape) &&
		!vm.Org.Metadata.PackageFieldsNarrow && vm.currentCallerNamespace() == ""
}

func (vm *VM) unregisteredTypeLookupNamespace(namespace string) bool {
	if namespace == "" || !isIdentStart(namespace[0]) || namespace[0] == '_' || typesys.IsGatedPlatformNamespace(namespace) {
		return false
	}
	for i := 1; i < len(namespace); i++ {
		if !isIdentPart(namespace[i]) {
			return false
		}
	}
	for _, symbol := range typesys.StandardPlatformSymbolView() {
		if strings.EqualFold(symbol.Namespace, namespace) {
			return false
		}
	}
	for _, class := range vm.Classes {
		if strings.EqualFold(class.Namespace, namespace) {
			return false
		}
	}
	return true
}

func (vm *VM) callerBeforeAPI(minimum int) bool {
	return apexversion.Before(vm.currentMethod.savedAPIVersion(), minimum)
}

func typeForNameClassVisible(class Class) bool {
	if methodHasModifier(class.Modifiers, TriggerTypeModifier) {
		return false
	}
	if !class.IsTest || strings.Contains(class.Name, ".") {
		return true
	}
	switch strings.ToLower(class.Access) {
	case "public", "global":
		return true
	default:
		return false
	}
}
func namespaceTypeNameCandidates(namespace, name string) []string {
	namespace = strings.TrimSpace(namespace)
	name = strings.TrimSpace(name)
	if namespace == "" || name == "" {
		return nil
	}
	candidates := []string{namespace + "." + name}
	if strings.Contains(name, ".") {
		candidates = append(candidates, name)
	}
	return candidates
}
func typeForNameClassToken(namespace string, class Class) string {
	namespace = strings.TrimSpace(namespace)
	if class.Namespace == "" || namespace == "" || !strings.EqualFold(namespace, class.Namespace) {
		return class.Name
	}
	if hasTypePrefixFold(class.Name, class.Namespace) {
		return class.Name
	}
	return class.Namespace + "." + class.Name
}
func (vm *VM) classTypeToken(class Class) string {
	namespace := strings.TrimSpace(class.Namespace)
	if namespace == "" && vm.Org != nil {
		namespace = strings.TrimSpace(vm.Org.Namespace)
	}
	if namespace == "" {
		return class.Name
	}
	if hasTypePrefixFold(class.Name, namespace) {
		return class.Name
	}
	return namespace + "." + class.Name
}
func (vm *VM) resolveTypeNameToken(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	if strings.HasSuffix(name, "[]") {
		element, ok := vm.resolveTypeNameToken(strings.TrimSpace(strings.TrimSuffix(name, "[]")))
		if !ok {
			return "", false
		}
		return element + "[]", true
	}
	if args, ok := genericTypeArgs(name); ok {
		base, ok := genericBaseName(name)
		if !ok {
			return "", false
		}
		switch {
		case strings.EqualFold(base, "List"), strings.EqualFold(base, "Set"), strings.EqualFold(base, "Iterator"), strings.EqualFold(base, "Iterable"):
			if len(args) != 1 {
				return "", false
			}
			element, ok := vm.resolveTypeNameToken(args[0])
			if !ok {
				return "", false
			}
			return base + "<" + element + ">", true
		case strings.EqualFold(base, "Map"):
			if len(args) != 2 {
				return "", false
			}
			key, keyOK := vm.resolveTypeNameToken(args[0])
			value, valueOK := vm.resolveTypeNameToken(args[1])
			if !keyOK || !valueOK {
				return "", false
			}
			return base + "<" + key + "," + value + ">", true
		}
		return "", false
	}
	if resolved, ok := vm.resolveClassName(name); ok {
		return resolved, true
	}
	if vm.Org != nil {
		if canonical, ok := vm.resolveObjectName(name); ok {
			return canonical, true
		}
	}
	if resolved, ok := generatedPlatformTypeForName("", name); ok {
		return resolved, true
	}
	if isBuiltinTypeName(name) || isCommonSObjectTypeName(name) {
		return name, true
	}
	return "", false
}
func isBuiltinTypeName(name string) bool {
	if isBuiltinExceptionType(exceptionTypeName(name)) {
		return true
	}
	if strings.EqualFold(name, "sObject") {
		return true
	}
	switch name {
	case "Object", "String", "Boolean", "Integer", "Long", "Decimal", "Double", "Date", "Datetime", "Time", "TimeZone", "Blob", "Id", "Type", "URL", "JSONGenerator", "JSONParser", "JSONToken", "StatusCode", "ChildRelationship", "DescribeFieldResult", "DescribeSObjectResult", "DescribeTabResult", "DescribeTabSetResult", "PicklistEntry", "RecordTypeInfo", "XmlStreamReader", "XmlStreamWriter", "PageReference", "SelectOption", "LoggingLevel", "AccessType", "SObjectAccessDecision", "ApexPages.Severity", "ApexPages.StandardController", "ApexPages.StandardSetController", "RestContext", "RestRequest", "RestResponse", "Callable", "StubProvider", "InstallContext", "InstallHandler", "UninstallContext", "UninstallHandler", "Auth.JWT", "ConnectApi.UserSettings", "ConnectApi.TimeZone", "Metadata.Metadata", "Metadata.MetadataType", "Metadata.DeployContainer", "Metadata.CustomMetadata", "Metadata.CustomField", "Metadata.CustomObject", "Metadata.DeployCallback", "Metadata.DeployCallBack", "Metadata.DeployResult", "Metadata.DeployStatus", "Metadata.DeployDetails", "Metadata.DeployMessage", "Metadata.DeployCallbackContext", "Metadata.AsyncResult":
		return true
	default:
		return false
	}
}
func isGenericTypeName(name string) bool {
	open := strings.IndexByte(name, '<')
	if open <= 0 || !strings.HasSuffix(name, ">") {
		return false
	}
	base := name[:open]
	args, ok := genericTypeArgs(name)
	if !ok {
		return false
	}
	switch base {
	case "List", "Set":
		return len(args) == 1 && isTypeNameToken(args[0])
	case "Map":
		return len(args) == 2 && isTypeNameToken(args[0]) && isTypeNameToken(args[1])
	default:
		return false
	}
}
func isTypeNameToken(name string) bool {
	if strings.HasSuffix(name, "[]") {
		return isTypeNameToken(strings.TrimSpace(strings.TrimSuffix(name, "[]")))
	}
	return isBuiltinTypeName(name) || isGenericTypeName(name) || isCommonSObjectTypeName(name)
}
func isCommonSObjectTypeName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if commonSObjectTypeNameLookup()[apexlang.LowerName(name)] {
		return true
	}
	return storage.IsKnownStandardObject(name)
}

// explicitSchemaRecordType resolves record qualification without consulting
// user-class aliases. Keep Schema in type tokens until record allocation, where
// the canonical object name and classInstance=false carry the same provenance.
func (vm *VM) explicitSchemaRecordType(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if !hasPrefixFold(typeName, "Schema.") {
		return "", false
	}
	record := typeName[len("Schema."):]
	if canonical, ok := vm.resolveObjectName(record); ok {
		return canonical, true
	}
	if event, ok := standardChangeEventName(record); ok {
		return event, true
	}
	if canonical, ok := vm.namedApexReferenceObjectName(record); ok && !vm.namedApexReferenceClassShadow(typeName) {
		return canonical, true
	}
	if vm.outboundTemplateStockRowType(record) {
		return storage.OutboundTemplateViewName, true
	}
	// Suffix-shaped names alone do not establish that a record exists.
	if isCommonSObjectTypeName(record) {
		return record, true
	}
	return "", false
}

// resolveClassNameWithNestedScope finds what a class name means here. itself
// says that name is typeName, not a text of the registry.
func (vm *VM) resolveClassNameWithNestedScope(typeName string, nestedScope bool) (name string, itself, ok bool) {
	if record, ok := vm.explicitSchemaRecordType(typeName); ok {
		return "Schema." + record, false, true
	}
	if isCommonSObjectTypeName(typeName) {
		// A nested class named like a standard object the org lacks is the
		// type of the bare name inside its outer class (standard_object_shape_
		// compile expressions null Boolean and control flow). An object the org has keeps the class literal.
		if !strings.Contains(typeName, ".") && vm.currentClass != "" && vm.Org != nil {
			if record, known := storage.ResolveKnownStandardObjectName(typeName); known && !vm.Org.AllowsStandardObject(record) {
				if resolved, ok := vm.resolveNestedTypeInClassHierarchy(vm.currentClass, typeName); ok {
					return resolved, false, true
				}
			}
		}
		return typeName, true, true
	}
	if !strings.Contains(typeName, ".") && vm.currentClass != "" {
		if nestedScope {
			if resolved, ok := vm.resolveNestedTypeInClassHierarchy(vm.currentClass, typeName); ok {
				if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
					if class, found := vm.lookupClassInNamespaceRaw(namespace, typeName); found && strings.EqualFold(resolved, class.Name) {
						return class.runtimeName(), false, true
					}
				}
				return resolved, false, true
			}
		}
		if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
			if class, ok := vm.lookupClassInNamespaceRaw(namespace, typeName); ok {
				return class.runtimeName(), false, true
			}
		}
	}
	if strings.Contains(typeName, ".") && vm.currentClass != "" {
		if namespace := strings.TrimSpace(vm.currentExecutionNamespace()); namespace != "" {
			if class, ok := vm.lookupDottedClassRaw(namespace, typeName); ok {
				return class.runtimeName(), false, true
			}
		}
	}
	if class, ok := vm.lookupClassRaw(typeName); ok {
		if vm.cacheUnrelatedPlatformRootAlias(typeName, class) {
			if platform, found := vm.lookupClassRaw("System." + typeName); found && platform.PlatformType {
				return platform.runtimeName(), false, true
			}
			return "", false, false
		}
		if strings.Contains(typeName, ".") && class.Namespace != "" {
			return class.runtimeName(), false, true
		}
		return class.Name, false, true
	}
	return "", false, false
}

// lookupClass returns the class registered under typeName with its members
// built. lookupClassRaw leaves a lazy shell unbuilt, for callers that read only
// its name, namespace and flags.
func (vm *VM) lookupClass(typeName string) (Class, bool) {
	class, ok := vm.lookupClassRaw(typeName)
	if ok && class.lazy != nil {
		class = class.lazy.materialized()
	}
	return class, ok
}

func (vm *VM) lookupClassRaw(typeName string) (Class, bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return Class{}, false
	}
	if cached, ok := vm.classLookupNameCache[typeName]; ok {
		if cached.Generation == vm.classLookupGeneration {
			vm.recordClassLookupHit()
			if !cached.OK {
				return vm.gatedPlatformClassMiss(typeName)
			}
			// The Classes reads below are classEntry written out: on this
			// hot path the inlined call costs extra copies of the Class.
			if written := vm.classValueOverlay; written != nil {
				if class, ok := written[cached.Alias]; ok {
					return class, true
				}
			}
			class, ok := vm.Classes[cached.Alias]
			if ok {
				return class, true
			}
		}
		vm.deleteClassLookupNameCache(typeName)
	}
	vm.recordClassLookupMiss()
	if frozen := vm.frozenClassLookup; frozen != nil {
		if alias, ok := frozen.resolve(typeName); ok {
			if written := vm.classValueOverlay; written != nil {
				if class, ok := written[alias]; ok {
					vm.storeClassLookupNameCache(typeName, alias, true)
					return class, true
				}
			}
			if class, ok := vm.Classes[alias]; ok {
				vm.storeClassLookupNameCache(typeName, alias, true)
				return class, true
			}
		}
		vm.storeClassLookupNameCache(typeName, "", false)
		return vm.gatedPlatformClassMiss(typeName)
	}
	if written := vm.classValueOverlay; written != nil {
		if class, ok := written[typeName]; ok {
			vm.storeClassLookupNameCache(typeName, typeName, true)
			return class, true
		}
	}
	if class, ok := vm.Classes[typeName]; ok {
		vm.storeClassLookupNameCache(typeName, typeName, true)
		return class, true
	}
	if overlay := vm.classOverlay; overlay != nil {
		if class, ok := overlay.lookup(vm, typeName); ok {
			if alias := vm.liveClassAlias(class); alias != "" {
				vm.storeClassLookupNameCache(typeName, alias, true)
			}
			return class, true
		}
		vm.storeClassLookupNameCache(typeName, "", false)
		return vm.gatedPlatformClassMiss(typeName)
	}
	if vm.classLookup == nil {
		vm.rebuildClassLookup()
	}
	if class, ok := foldLookupClassMap(vm.classLookup, typeName); ok {
		if alias := vm.liveClassAlias(class); alias != "" {
			vm.storeClassLookupNameCache(typeName, alias, true)
		}
		return class, true
	}
	vm.storeClassLookupNameCache(typeName, "", false)
	return vm.gatedPlatformClassMiss(typeName)
}

// lookupDottedClassRaw is lookupClassRaw(owner + "." + name). It builds that
// text only for a name that was not asked before.
func (vm *VM) lookupDottedClassRaw(owner, name string) (Class, bool) {
	var storage [128]byte
	key := append(append(append(storage[:0], owner...), '.'), name...)
	if cached, ok := vm.classLookupNameCache[string(key)]; ok && cached.Generation == vm.classLookupGeneration && !cached.Gated {
		if !cached.OK {
			vm.recordClassLookupHit()
			return Class{}, false
		}
		if class, ok := vm.classEntryRaw(cached.Alias); ok {
			vm.recordClassLookupHit()
			return class, true
		}
	}
	return vm.lookupClassRaw(owner + "." + name)
}

func (vm *VM) liveClassAlias(class Class) string {
	for _, alias := range []string{class.runtimeName(), class.Name} {
		candidate, ok := vm.classEntryRaw(alias)
		if !ok {
			continue
		}
		if strings.EqualFold(candidate.Name, class.Name) &&
			strings.EqualFold(candidate.Namespace, class.Namespace) &&
			candidate.Dependency == class.Dependency {
			return alias
		}
	}
	return ""
}

func (vm *VM) storeClassLookupNameCache(typeName, alias string, ok bool) {
	// A fresh, unfrozen VM has no reusable class generation. Retaining lookup
	// results there only adds per-request allocations. Registration or a
	// post-freeze structural change assigns a private generation; frozen
	// runtimes resolve through their shared immutable lookup above.
	if vm.classLookupGeneration == 0 {
		return
	}
	retainedBytes := len(typeName) + len(alias)
	if retainedBytes > maxClassLookupNameCacheBytes {
		return
	}
	if vm.classLookupNameCache == nil {
		vm.classLookupNameCache = make(map[string]classLookupNameResult)
	}
	if existing, exists := vm.classLookupNameCache[typeName]; exists {
		vm.classLookupNameBytes -= len(typeName) + len(existing.Alias)
	} else {
		for len(vm.classLookupNameCache) >= maxClassLookupNameCacheEntries ||
			vm.classLookupNameBytes+retainedBytes > maxClassLookupNameCacheBytes {
			if len(vm.classLookupNameOrder) == 0 {
				break
			}
			oldest := vm.classLookupNameOrder[0]
			vm.classLookupNameOrder[0] = ""
			vm.classLookupNameOrder = vm.classLookupNameOrder[1:]
			if _, exists := vm.classLookupNameCache[oldest]; exists {
				vm.deleteClassLookupNameCache(oldest)
				vm.recordClassLookupEviction()
			}
		}
		vm.classLookupNameOrder = append(vm.classLookupNameOrder, typeName)
	}
	vm.classLookupNameCache[typeName] = classLookupNameResult{
		Alias:      alias,
		Generation: vm.classLookupGeneration,
		OK:         ok,
		Gated:      !ok && typesys.IsGatedPlatformTypeName(typeName),
	}
	vm.classLookupNameBytes += retainedBytes
	vm.updateClassLookupNameCacheGauges()
}

func (vm *VM) deleteClassLookupNameCache(typeName string) {
	existing, ok := vm.classLookupNameCache[typeName]
	if !ok {
		return
	}
	delete(vm.classLookupNameCache, typeName)
	vm.classLookupNameBytes -= len(typeName) + len(existing.Alias)
	if vm.classLookupNameBytes < 0 {
		vm.classLookupNameBytes = 0
	}
	vm.updateClassLookupNameCacheGauges()
}

func (vm *VM) resetClassLookupNameCache() {
	vm.classLookupNameCache = nil
	vm.classLookupNameOrder = nil
	vm.classLookupNameBytes = 0
	vm.classLookupNameStats = classLookupNameCacheStats{}
}

func (vm *VM) recordClassLookupHit() {
	vm.classLookupNameStats.Hits++
	if vm.classLookupPerf != nil {
		vm.classLookupPerf.hits.Add(1)
	}
}

func (vm *VM) recordClassLookupMiss() {
	vm.classLookupNameStats.Misses++
	if vm.classLookupPerf != nil {
		vm.classLookupPerf.misses.Add(1)
	}
}

func (vm *VM) recordClassLookupEviction() {
	vm.classLookupNameStats.Evictions++
	if vm.classLookupPerf != nil {
		vm.classLookupPerf.evictions.Add(1)
	}
}

func (vm *VM) updateClassLookupNameCacheGauges() {
	vm.classLookupNameStats.Entries = len(vm.classLookupNameCache)
	vm.classLookupNameStats.RetainedBytes = vm.classLookupNameBytes
	vm.classLookupPerf.recordGauge(len(vm.classLookupNameCache), vm.classLookupNameBytes)
}

// FreezeClassLookup binds the immutable canonical-key -> live Classes key
// results to one runtime generation. Subsequent CloneRuntime calls share that
// exact artifact by pointer instead of rebuilding a per-clone classLookup.
// Later registration invalidates the frozen artifact and starts a private
// generation with a bounded result overlay.
//
// After registrations on a frozen clone, freezing publishes a layer over the
// root generation in O(registered names); see class_lookup_overlay.go.
func (vm *VM) FreezeClassLookup() {
	if vm == nil {
		return
	}
	// The generation, copy plan and later pointer-shared clones describe
	// vm.Classes itself, so it must hold this VM's values.
	vm.foldClassValueOverlay()
	if overlay := vm.classOverlay; overlay != nil {
		vm.classOverlay = nil
		if vm.freezeClassLookupOverlay(overlay) {
			return
		}
	}
	vm.classLookupBuilds++
	keys := make(map[string]string, len(vm.Classes)*2)
	ranks := make(map[string]int, len(vm.Classes)*2)
	nss := make(map[string]string, len(vm.Classes)*2)
	put := func(key, alias string, class Class, exact bool) {
		rank := classLookupKeyRank(class, exact)
		if cur, ok := ranks[key]; ok && !classLookupKeyWins(rank, class.Namespace, cur, nss[key]) {
			return
		}
		keys[key] = alias
		ranks[key] = rank
		nss[key] = class.Namespace
	}
	for alias, class := range vm.Classes {
		var aliasKey string
		if class.lazy != nil && alias == class.lazy.key {
			aliasKey = class.lazy.canonicalKey
		} else {
			aliasKey = canonicalClassLookupKey(alias)
		}
		put(aliasKey, alias, class, true)
		put(canonicalClassLookupKey(class.Name), alias, class, false)
		if class.Namespace != "" {
			put(canonicalClassLookupKey(class.Namespace+"."+class.Name), alias, class, true)
		}
	}
	generation := nextClassLookupGeneration.Add(1)
	frozen := &frozenClassLookup{generation: generation, keys: keys, heapStaticClasses: vm.Classes}
	frozen.enumSuffixKeys = vm.buildFrozenEnumSuffixKeys()
	vm.frozenClassLookup = frozen
	vm.resetStaticFieldNames()
	vm.sharedClassCopyPlan = buildClassCopyPlan(vm.Classes)
	vm.classMapWritten = false
	vm.classStructureWritten = false
	vm.classValuesWritten = false
	vm.classLookupGeneration = generation
	// A search cache missing names (one that predates an unregistered alias
	// write) is kept as before but never extended by a layer.
	if entries := vm.classNameSearchEntries(); len(entries) == len(vm.Classes) {
		frozen.searchEntries = entries
	}
	frozen.topLevel = vm.rebuildTopLevelClassLookup()
	frozen.copyPlan = vm.sharedClassCopyPlan
	vm.resetClassLookupNameCache()
	vm.classLookup = nil
}

// classLookupKeyRank scores a write into a canonical class-lookup index so that
// short-name collisions between a local (project) class and a managed-dependency
// class resolve to the local class, matching Salesforce, where an unqualified
// name in local code never binds to a packaged class. Local provenance dominates;
// an exact alias match outranks a bare class-name fallback within the same
// provenance. Higher wins.
func classLookupKeyRank(class Class, exact bool) int {
	rank := 0
	if !class.Dependency {
		rank += 2
	}
	if exact {
		rank++
	}
	return rank
}

// classLookupKeyWins reports whether a candidate write should replace the current
// owner of a canonical key. Equal ranks break deterministically on namespace so
// the frozen and rebuilt indexes are stable regardless of map iteration order.
func classLookupKeyWins(candidateRank int, candidateNS string, currentRank int, currentNS string) bool {
	if candidateRank != currentRank {
		return candidateRank > currentRank
	}
	return strings.ToLower(strings.TrimSpace(candidateNS)) < strings.ToLower(strings.TrimSpace(currentNS))
}

// unshareClassLookup invalidates the frozen generation for this VM and rebuilds
// the structural index privately. Registration mutators call this so the shared
// base generation is never modified; ordinary per-test clones keep sharing it.
func (vm *VM) unshareClassLookup() {
	if vm == nil || vm.frozenClassLookup == nil {
		return
	}
	vm.frozenClassLookup = nil
	vm.sharedClassCopyPlan = nil
	vm.rebuildClassLookup()
}
func (vm *VM) storeClassAliases(class Class) {
	vm.prepareClassMapWrite()
	overlay := vm.beginClassLookupOverlay()
	if overlay == nil {
		vm.unshareClassLookup()
	}
	if vm.Classes == nil {
		vm.Classes = make(map[string]Class)
	}
	if overlay == nil && vm.classLookup == nil {
		vm.classLookup = make(map[string]Class)
	}
	if existing, exists := vm.Classes[class.Name]; !exists || shouldReplaceShortClassAlias(existing, class) {
		vm.writeRegisteredClass(overlay, class.Name, class)
	}
	vm.classLookupGeneration = nextClassLookupGeneration.Add(1)
	vm.resetClassAccessCaches()
	vm.enumLookup = nil
	vm.enumSuffixLookup = nil
	vm.enumSuffixBuilt = false
	vm.storeRegisteredClassLookupAlias(overlay, class.Name, class)
	if class.Namespace != "" {
		qualified := class.runtimeName()
		vm.writeRegisteredClass(overlay, qualified, class)
		vm.storeRegisteredClassLookupAlias(overlay, qualified, class)
	}
}

func (vm *VM) writeRegisteredClass(overlay *classLookupOverlay, alias string, class Class) {
	// Frozen clones can already have a static index before registration.
	// Replacing or adding static fields makes that index stale.
	previous, previousExists := vm.Classes[alias]
	vm.releaseReplacedLazy(previous, previousExists, class)
	vm.staleStaticHeap()
	vm.noteClassStaticRootsWrite(previous, previousExists, class)
	if len(previous.StaticFields) != 0 || len(class.StaticFields) != 0 {
		vm.invalidateStaticValueRefs()
	}
	if overlay != nil {
		overlay.recordWrite(vm.Classes, alias, class)
	}
	vm.noteStaticFieldNames(class)
	vm.Classes[alias] = class
}

func (vm *VM) storeRegisteredClassLookupAlias(overlay *classLookupOverlay, name string, class Class) {
	if overlay != nil {
		overlay.storeAlias(name, class)
		return
	}
	vm.storeClassLookupAlias(name, class)
}
func shouldReplaceShortClassAlias(existing, incoming Class) bool {
	if strings.EqualFold(existing.Namespace, incoming.Namespace) {
		return true
	}
	// Keep local/project class on short-name collisions; dependency classes
	// remain available through explicit namespace-qualified aliases.
	if !existing.Dependency && incoming.Dependency {
		return false
	}
	if existing.Dependency && !incoming.Dependency {
		return true
	}
	// Stable tie-breaker for same provenance kind.
	return strings.Compare(strings.ToLower(strings.TrimSpace(incoming.Namespace)), strings.ToLower(strings.TrimSpace(existing.Namespace))) < 0
}
func (vm *VM) storeClassLookupAlias(name string, class Class) {
	if strings.TrimSpace(name) == "" {
		return
	}
	vm.classLookup[canonicalClassLookupKey(name)] = class
}
func (vm *VM) storeClassValue(class Class) {
	vm.storeClassValueChecked(class, true)
}

// storeStaticClassValue is storeClassValue for a class value that the caller
// derived from the registered class by changing only its static field values,
// so its structure cannot differ and the structure comparison is skipped.
// It is called only from writeStaticFieldValue and writeStaticLiterals, on a registered or mutable class whose structure does not change.
func (vm *VM) storeStaticClassValue(class Class) {
	vm.storeClassValueChecked(class, false)
}

func (vm *VM) storeClassValueChecked(class Class, checkStructure bool) {
	// Frozen fast path: static-field writeback updates the value of an
	// already-registered class. When the shared lookup index is frozen,
	// lookupClass resolves through vm.Classes by live key, so updating the
	// clone's existing alias entries in place is immediately visible without
	// rebuilding the entire (~2x len(Classes)) lookup index or thrashing the
	// access caches. Class structure (name/namespace/access) is unchanged, so
	// those caches remain valid. A Classes map shared with other VMs is not
	// copied: the values go to this VM's overlay. Only fall back to the
	// rebuild path when a name would be newly introduced.
	vm.classValuesWritten = true
	if checkStructure && !vm.classStructureWritten {
		if existing, ok := vm.classEntryRaw(class.Name); !ok || !classStructureEqual(existing, class) {
			vm.classStructureWritten = true
			vm.noteStaticFieldNames(class)
		}
	}
	if vm.frozenClassLookup != nil && vm.updateExistingClassValue(class) {
		vm.classMapWritten = true
		return
	}
	vm.prepareClassMapWrite()
	vm.noteStaticFieldNames(class)
	vm.unshareClassLookup()
	if vm.Classes == nil {
		vm.Classes = make(map[string]Class)
	}
	if existing, exists := vm.Classes[class.Name]; !exists || shouldReplaceShortClassAlias(existing, class) {
		vm.writeClassValue(class.Name, class)
	}
	vm.writeClassValue(class.runtimeName(), class)
	if class.Namespace != "" && !strings.Contains(class.Name, ".") {
		vm.writeClassValue(class.Namespace+"."+class.Name, class)
	}
}

// writeClassValue writes a class value outside registration, keeping the
// pending overlay's view of the values its lookups were taken from.
func (vm *VM) writeClassValue(alias string, class Class) {
	if previous, exists := vm.Classes[alias]; exists && previous.lazy != nil {
		vm.releaseReplacedLazy(previous, exists, class)
	}
	vm.staleStaticHeap()
	if vm.heapStaticRootsOK {
		previous, exists := vm.Classes[alias]
		vm.noteClassStaticRootsWrite(previous, exists, class)
	}
	if vm.classOverlay != nil {
		vm.classOverlay.recordPrior(vm.Classes, alias)
	}
	vm.Classes[alias] = class
}

// updateExistingClassValue updates a class value in place on the frozen lookup
// fast path. It returns false (so the caller unshares and rebuilds) if any
// target alias is not already present in the clone's Classes map, since adding
// a new entry would require updating the shared frozen lookup index. It writes
// nothing before every target alias is known to exist.
func (vm *VM) updateExistingClassValue(class Class) bool {
	if vm.Classes == nil {
		return false
	}
	existing, exists := vm.classEntryRaw(class.Name)
	if !exists {
		return false
	}
	runtimeName := class.runtimeName()
	if _, ok := vm.classEntryRaw(runtimeName); !ok {
		return false
	}
	hasNamespaceAlias := class.Namespace != "" && !strings.Contains(class.Name, ".")
	namespaceAlias := ""
	if hasNamespaceAlias {
		namespaceAlias = class.Namespace + "." + class.Name
		if _, ok := vm.classEntryRaw(namespaceAlias); !ok {
			return false
		}
	}
	if shouldReplaceShortClassAlias(existing, class) {
		vm.writeExistingClassEntry(class.Name, class)
	}
	vm.writeExistingClassEntry(runtimeName, class)
	if hasNamespaceAlias {
		vm.writeExistingClassEntry(namespaceAlias, class)
	}
	return true
}
func runtimeClassName(class Class) string {
	name := strings.TrimSpace(class.Name)
	namespace := strings.TrimSpace(class.Namespace)
	if name == "" || namespace == "" {
		return name
	}
	if hasTypePrefixFold(name, namespace) {
		return name
	}
	key := runtimeClassNameCacheKey{Namespace: namespace, Name: name}
	runtimeClassNameCacheMu.RLock()
	cached, ok := runtimeClassNameCache[key]
	runtimeClassNameCacheMu.RUnlock()
	if ok {
		return cached
	}
	qualified := namespace + "." + name
	runtimeClassNameCacheMu.Lock()
	if cached, ok := runtimeClassNameCache[key]; ok {
		runtimeClassNameCacheMu.Unlock()
		return cached
	}
	runtimeClassNameCache[key] = qualified
	runtimeClassNameCacheMu.Unlock()
	return qualified
}

func (vm *VM) topLevelClassLookupIndex() map[string]topLevelClassLookup {
	if vm.topLevelClassLookup != nil {
		return vm.topLevelClassLookup
	}
	return vm.rebuildTopLevelClassLookup()
}

func (vm *VM) rebuildTopLevelClassLookup() map[string]topLevelClassLookup {
	index := make(map[string]topLevelClassLookup)
	for _, class := range vm.classEntriesRaw() {
		name := strings.TrimSpace(class.Name)
		if name == "" || strings.Contains(name, ".") {
			continue
		}
		nameKey := canonicalClassLookupKey(name)
		namespaceKey := canonicalClassLookupKey(class.Namespace)
		candidate := class.runtimeName()
		entry := index[nameKey]
		if entry.ByNamespace == nil {
			entry.ByNamespace = make(map[string]string)
		}
		if existing := entry.ByNamespace[namespaceKey]; existing == "" || strings.EqualFold(existing, candidate) {
			entry.ByNamespace[namespaceKey] = candidate
		}
		if entry.Unique == "" {
			entry.Unique = candidate
		} else if !strings.EqualFold(entry.Unique, candidate) {
			entry.Ambiguous = true
		}
		index[nameKey] = entry
	}
	vm.topLevelClassLookup = index
	return index
}

func (vm *VM) rebuildClassLookup() {
	vm.classLookupBuilds++
	vm.frozenClassLookup = nil
	vm.classOverlay = nil
	vm.sharedClassCopyPlan = nil
	vm.classLookupGeneration = nextClassLookupGeneration.Add(1)
	vm.resetClassAccessCaches()
	vm.classLookup = make(map[string]Class, len(vm.Classes))
	// The winning class already stores namespace and dependency. Only the
	// winners selected by a non-exact offer need a separate temporary bit.
	var inexact map[string]struct{}
	put := func(name string, class Class, exact bool) {
		key := canonicalClassLookupKey(name)
		if key == "" {
			return
		}
		if current, exists := vm.classLookup[key]; exists {
			_, indirect := inexact[key]
			if !classLookupKeyWins(classLookupKeyRank(class, exact), class.Namespace, classLookupKeyRank(current, !indirect), current.Namespace) {
				return
			}
		}
		vm.classLookup[key] = class
		if exact {
			delete(inexact, key)
		} else {
			if inexact == nil {
				inexact = make(map[string]struct{})
			}
			inexact[key] = struct{}{}
		}
	}
	for alias, class := range vm.classEntriesRaw() {
		put(alias, class, true)
		if class.Name != alias {
			put(class.Name, class, false)
		}
		if class.Namespace != "" {
			qualified := class.Namespace + "." + class.Name
			if qualified != alias {
				put(qualified, class, true)
			}
		}
	}
}
func (vm *VM) resetClassAccessCaches() {
	vm.namespaceClassLookup = make(map[string]map[string]namespaceClassLookup)
	vm.namespaceClassRawLookup = nil
	vm.dropTypeContexts()
	vm.classNamespaceCache = make(map[string]string)
	vm.execNamespaceMemo = execNamespaceMemo{}
	vm.classForAccessCache = make(map[classForAccessKey]classForAccessLookup)
	vm.accessScopeCache = nil
	vm.frameSymbolFirstKey = frameSymbolKey{}
	vm.frameSymbolFirstValue = ""
	vm.frameSymbolFirstValid = false
	vm.frameSymbolCache = nil
	vm.resetClassLookupNameCache()
	vm.nestedTypeHierarchyCache = nil
	vm.topLevelTypeCache = nil
	vm.topLevelClassLookup = nil
	vm.classNameSearchCache = nil
}
func canonicalClassLookupKey(name string) string {
	// Apex identifiers are ASCII. Avoid the strings.ToLower allocation
	// when no folding is required (most lookups in steady state).
	trimmed := strings.TrimSpace(name)
	needsFold := false
	for i := 0; i < len(trimmed); i++ {
		if c := trimmed[i]; c >= 'A' && c <= 'Z' {
			needsFold = true
			break
		}
	}
	if !needsFold {
		return trimmed
	}
	buf := make([]byte, len(trimmed))
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return string(buf)
}

// foldLookupStringMap probes m with the case-folded form of name without
// allocating. It relies on the Go compiler optimization that map indexing with
// string([]byte) does not allocate when the conversion is inline at the index
// expression. ASCII fold matches canonicalClassLookupKey for Apex identifiers.
func foldLookupStringMap(m map[string]string, name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	needsFold := false
	for i := 0; i < len(trimmed); i++ {
		if c := trimmed[i]; c >= 'A' && c <= 'Z' {
			needsFold = true
			break
		}
	}
	if !needsFold {
		v, ok := m[trimmed]
		return v, ok
	}
	if len(trimmed) <= foldClassKeyBuf {
		var buf [foldClassKeyBuf]byte
		for i := 0; i < len(trimmed); i++ {
			c := trimmed[i]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			buf[i] = c
		}
		v, ok := m[string(buf[:len(trimmed)])]
		return v, ok
	}
	v, ok := m[canonicalClassLookupKey(name)]
	return v, ok
}

// foldLookupClassMap is foldLookupStringMap for the Class-valued classLookup.
func foldLookupClassMap(m map[string]Class, name string) (Class, bool) {
	trimmed := strings.TrimSpace(name)
	needsFold := false
	for i := 0; i < len(trimmed); i++ {
		if c := trimmed[i]; c >= 'A' && c <= 'Z' {
			needsFold = true
			break
		}
	}
	if !needsFold {
		v, ok := m[trimmed]
		return v, ok
	}
	if len(trimmed) <= foldClassKeyBuf {
		var buf [foldClassKeyBuf]byte
		for i := 0; i < len(trimmed); i++ {
			c := trimmed[i]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			buf[i] = c
		}
		v, ok := m[string(buf[:len(trimmed)])]
		return v, ok
	}
	v, ok := m[canonicalClassLookupKey(name)]
	return v, ok
}
