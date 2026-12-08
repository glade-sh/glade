package apextest

import (
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"weak"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// One immutable, registered platform prefix. Project declarations are linked
// into a frozen clone using the VM's existing method and static COW boundaries.
// A project that can shadow any prefix alias uses the original registration
// order instead; registration order is observable for overlapping declarations.
//
// Only compiled runtime cache entries hold the prefix strongly. When the last
// entry that uses it is invalidated, the prefix is collected and the next cold
// build registers a fresh one; retained heap returns to the pre-sharing level.
type standardRuntimePrefix struct {
	machine *vm.VM
	classes []vm.Class
	aliases map[string]bool
	// generation is the platform symbol view the prefix was built from. A
	// later ConnectApi shape request publishes a new view (typesys
	// RequestConnectAPIShape); a prefix from the stub-only view is stale.
	generation uint64
}

var standardRuntimeBase struct {
	used   atomic.Bool
	mu     sync.Mutex
	failed bool
	prefix weak.Pointer[standardRuntimePrefix]
}

// Drop the registered machine and the templates it came from together. A
// live owner of an older shell can safely retry its own failed initialization.
func resetFailedRuntimePlatform() {
	standardRuntimeBase.mu.Lock()
	defer standardRuntimeBase.mu.Unlock()
	standardRuntimeBase.prefix = weak.Pointer[standardRuntimePrefix]{}
	standardRuntimeBase.used.Store(false)
	standardRuntimeBase.failed = false
	passiveStandardRuntimeClassCache.templates.Reset()
	passiveStandardRuntimeClassCache.complete.Reset()
	vm.DiscardRuntimePlatformIndexes()
	projectReferencedStandardFieldCache.Clear()
	shapedStandardApexTestOrgCache.mu.Lock()
	shapedStandardApexTestOrgCache.key = ""
	shapedStandardApexTestOrgCache.org = storage.OrgState{}
	shapedStandardApexTestOrgCache.mu.Unlock()
	standardApexTestOrgCache.mu.Lock()
	standardApexTestOrgCache.built = false
	standardApexTestOrgCache.org = storage.OrgState{}
	standardApexTestOrgCache.mu.Unlock()
}

func sharedStandardRuntimePrefix() *standardRuntimePrefix {
	return (*runtimeBuildWork)(nil).sharedStandardRuntimePrefix()
}
func (work *runtimeBuildWork) sharedStandardRuntimePrefix() *standardRuntimePrefix {
	standardRuntimeBase.mu.Lock()
	defer standardRuntimeBase.mu.Unlock()
	generation := typesys.StandardPlatformSymbolGeneration()
	if prefix := standardRuntimeBase.prefix.Value(); prefix != nil && prefix.generation == generation {
		return prefix
	}
	if standardRuntimeBase.failed {
		return nil
	}
	machine := vm.New(nil)
	classes := work.passiveStandardRuntimeClasses(nil, nil)
	if err := work.registerBaseRuntime(machine, nil, classes, nil); err != nil {
		// Keep the legacy error path if the platform prefix cannot be
		// registered. No partially prepared prefix may be published.
		standardRuntimeBase.failed = true
		return nil
	}
	machine.FreezeClassLookup()
	aliases := make(map[string]bool, len(machine.Classes))
	for name := range machine.Classes {
		aliases[strings.ToLower(strings.TrimSpace(name))] = true
	}
	prefix := &standardRuntimePrefix{machine: machine, classes: classes, aliases: aliases, generation: generation}
	standardRuntimeBase.prefix = weak.Make(prefix)
	return prefix
}

type projectClassRuntime struct {
	classes      []vm.Class
	unregistered []vm.Class
	machine      *vm.VM
	// Keeps the shared prefix alive for as long as the caller's cache entry.
	prefix *standardRuntimePrefix
}

func prepareProjectClassRuntime(index typesys.Index, methods map[string]vm.Method, sources *sourceCache) projectClassRuntime {
	// A one-shot server/test invocation cannot amortize another frozen VM.
	// Own its passive declarations directly instead of retaining both pristine
	// templates and runtime copies. A later cold build establishes the cache and
	// prefix for repeated projects or source generations.
	if !standardRuntimeBase.used.Swap(true) {
		classes := compileProjectClassesWhere(index, methods, func(typesys.TypeSymbol) bool { return true }, sources)
		classes = append(classes, sources.build.ownedPassiveStandardRuntimeClasses(index.Types, classes)...)
		return projectClassRuntime{classes: classes, unregistered: classes}
	}
	prefix := sources.build.sharedStandardRuntimePrefix()
	canReuse := prefix != nil
	for _, typ := range index.Types {
		if !canReuse {
			// No shared prefix: use the legacy per-project registration.
			break
		}
		// RegisterClass publishes both the raw name and its namespace-qualified
		// alias, including nested names. typeSymbolRuntimeName alone treats a
		// dotted nested name as already qualified and cannot prove disjointness.
		name := strings.ToLower(strings.TrimSpace(typ.Name))
		namespace := strings.ToLower(strings.TrimSpace(typ.Namespace))
		if prefix.aliases[name] ||
			(namespace != "" && prefix.aliases[namespace+"."+name]) {
			canReuse = false
			break
		}
	}
	if !canReuse {
		classes := compileProjectClasses(index, methods, sources)
		return projectClassRuntime{classes: classes, unregistered: classes}
	}
	// A non-nil include predicate suppresses the implicit passive suffix while
	// preserving every indexed declaration (including artifacts and enums).
	private := compileProjectClassesWhere(index, methods, func(typesys.TypeSymbol) bool { return true }, sources)
	classes := make([]vm.Class, 0, len(private)+len(prefix.classes))
	classes = append(classes, private...)
	classes = append(classes, prefix.classes...)
	return projectClassRuntime{classes, private, prefix.machine.CloneRuntimeFrozenShared(nil), prefix}
}

// The first runtime takes ownership of freshly built passive declarations.
// Keep the same name exclusions and symbol-view order as the cached path, but
// do not publish or clone templates that a one-project process cannot reuse.
func (work *runtimeBuildWork) ownedPassiveStandardRuntimeClasses(indexTypes []typesys.TypeSymbol, existing []vm.Class) []vm.Class {
	seen := make(map[string]bool, len(indexTypes)+len(existing))
	for _, typ := range indexTypes {
		seen[strings.ToLower(typeSymbolRuntimeName(typ))] = true
	}
	for _, class := range existing {
		seen[strings.ToLower(class.Name)] = true
	}
	var out []vm.Class
	for _, template := range work.buildPassiveStandardRuntimeClassTemplates(typesys.StandardPlatformSymbolView()) {
		if !seen[template.key] {
			out = append(out, template.class)
		}
	}
	return out
}

// PersistableClasses returns classes in the form a startup cache stores: every
// lazy platform shell is replaced by a private copy of its full declaration. A
// shell holds no members and a cache payload cannot carry its build state. The
// input slice is not changed.
func PersistableClasses(classes []vm.Class) []vm.Class {
	var out []vm.Class
	for i, class := range classes {
		if !class.IsLazy() {
			if out != nil {
				out[i] = class
			}
			continue
		}
		if out == nil {
			out = make([]vm.Class, len(classes))
			copy(out, classes[:i])
		}
		out[i] = class.FreshClass()
	}
	if out == nil {
		return classes
	}
	return out
}

// RestoreLazyClasses is the inverse of PersistableClasses: a stored platform
// class that the standard symbol view still declares without static members
// is registered as the lazy shell again, so a restored runtime keeps no member
// maps for classes nothing has looked up. Other classes are kept as stored.
func RestoreLazyClasses(classes []vm.Class) []vm.Class {
	var shells map[string]vm.Class
	var out []vm.Class
	for i, class := range classes {
		if !class.PlatformType || class.IsLazy() || len(class.StaticFields) != 0 {
			if out != nil {
				out[i] = class
			}
			continue
		}
		if shells == nil {
			templates := templatesForStoredClasses(classes[i:])
			shells = make(map[string]vm.Class, len(templates))
			for _, template := range templates {
				if template.lazy {
					shells[template.class.Name] = template.class
				}
			}
		}
		shell, ok := shells[class.Name]
		// A gated stub can differ from a previously requested native shape.
		// Only substitute a stub that reconstructs the stored declaration.
		if !ok || shell.Namespace != class.Namespace || (typesys.IsGatedPlatformTypeName(class.Name) && !matchesStoredPassiveClass(shell, class)) {
			if out != nil {
				out[i] = class
			}
			continue
		}
		if out == nil {
			out = make([]vm.Class, len(classes))
			copy(out, classes[:i])
		}
		out[i] = shell
	}
	if out == nil {
		return classes
	}
	return out
}

// A VM registers lazy shells from a single LazyClassSet. If the saved
// registration extends beyond this process's view, use the complete set for
// every class in the payload without opening a namespace for other runtimes.
func templatesForStoredClasses(classes []vm.Class) []passiveStandardRuntimeClassTemplate {
	_, excluded := typesys.StandardPlatformSymbolViewWithExcluded()
	for _, class := range classes {
		if class.PlatformType && !class.IsLazy() && len(class.StaticFields) == 0 && excluded.ContainsRuntimeName(class.Name) {
			return passiveStandardRuntimeClassTemplates()
		}
	}
	return currentPassiveStandardRuntimeClassTemplates()
}

// A different process may have used the captured ConnectApi shape for the
// same name. Compare the whole declaration before replacing it with a stub.
// Gob decodes an empty parameter list as nil. Adjust only the private copy.
func matchesStoredPassiveClass(shell, stored vm.Class) bool {
	fresh := shell.FreshClass()
	for i, ctor := range fresh.Constructors {
		if len(ctor.Params) == 0 && i < len(stored.Constructors) && stored.Constructors[i].Params == nil {
			fresh.Constructors[i].Params = nil
		}
	}
	for name, method := range fresh.Methods {
		if len(method.Params) == 0 && stored.Methods[name].Params == nil {
			method.Params = nil
			fresh.Methods[name] = method
		}
	}
	return reflect.DeepEqual(fresh, stored)
}
