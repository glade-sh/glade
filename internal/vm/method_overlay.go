package vm

import (
	"maps"
	"strings"
	"sync/atomic"
)

// methodTableOverlay holds registrations made while the compiled method tables
// are shared. Each layer replaces entries by key. Its overload slices contain
// the full effective registration order for that key.
type methodTableOverlay struct {
	methods   map[string]Method
	overloads map[string][]Method
	folded    map[string][]Method
	parent    *methodTableOverlay
	depth     int
	published atomic.Bool
}

// A clone publishes the current layer unchanged. Both VMs add subsequent
// registrations in their own layer. Frozen sources can publish concurrently.
func (o *methodTableOverlay) clone() *methodTableOverlay {
	if o != nil {
		o.published.Store(true)
	}
	return o
}

const methodOverlayMaxDepth = 4

func newMethodTableOverlay(parent *methodTableOverlay) *methodTableOverlay {
	out := &methodTableOverlay{
		methods:   make(map[string]Method),
		overloads: make(map[string][]Method),
		folded:    make(map[string][]Method),
		depth:     1,
	}
	if parent != nil {
		if parent.depth == methodOverlayMaxDepth {
			// Bound lookup cost for repeated clone-and-register chains.
			parent.copyTo(out, false)
		} else {
			out.parent = parent
			out.depth = parent.depth + 1
		}
	}
	return out
}

// copyTo applies older layers first so the latest registration wins. A new
// overlay can share the slices, which are never appended to in place.
func (o *methodTableOverlay) copyTo(out *methodTableOverlay, cloneLists bool) {
	if o == nil {
		return
	}
	o.parent.copyTo(out, cloneLists)
	maps.Copy(out.methods, o.methods)
	if !cloneLists {
		maps.Copy(out.overloads, o.overloads)
		maps.Copy(out.folded, o.folded)
		return
	}
	for name, list := range o.overloads {
		out.overloads[name] = append([]Method(nil), list...)
	}
	for name, list := range o.folded {
		out.folded[name] = append([]Method(nil), list...)
	}
}

// registerSharedMethod is RegisterMethod for a VM whose method maps are shared.
// It records the registration in the overlay instead of copying every shared
// map, and leaves the same effective tables as the copy-then-append path.
func (vm *VM) registerSharedMethod(method Method) {
	overlay := vm.methodOverlay
	if overlay == nil || overlay.published.Load() {
		overlay = newMethodTableOverlay(overlay)
		vm.methodOverlay = overlay
	}
	overlay.methods[method.Name] = method
	overlay.overloads[method.Name] = appendMethodCopy(vm.registeredOverloads(method.Name), method)
	foldedName := strings.ToLower(method.Name)
	overlay.folded[foldedName] = appendMethodCopy(vm.registeredFolded(foldedName), method)
}

func appendMethodCopy(methods []Method, method Method) []Method {
	out := make([]Method, 0, len(methods)+1)
	out = append(out, methods...)
	return append(out, method)
}

// applyTo writes the overlay into private method maps. The owned registration
// path can append in place, so it receives independent overload slices.
func (o *methodTableOverlay) applyTo(methods map[string]Method, overloads, folded map[string][]Method) {
	o.copyTo(&methodTableOverlay{methods: methods, overloads: overloads, folded: folded}, true)
}

// RangeRegisteredMethods visits the effective method table, including methods
// registered on a clone. Each name appears once across the explicit tables.
func (vm *VM) RangeRegisteredMethods(visit func(Method)) {
	overlay := vm.methodOverlay
	for name, method := range vm.Methods {
		if _, owner := overlay.lookupMethod(name); owner == nil {
			visit(method)
		}
	}
	for layer := overlay; layer != nil; layer = layer.parent {
		for name, method := range layer.methods {
			if _, owner := overlay.lookupMethod(name); owner == layer {
				visit(method)
			}
		}
	}
	vm.rangeLazyMethods(visit)
}

// lookupMethod returns the newest overlay entry and the layer that owns it.
func (o *methodTableOverlay) lookupMethod(name string) (Method, *methodTableOverlay) {
	for layer := o; layer != nil; layer = layer.parent {
		if method, ok := layer.methods[name]; ok {
			return method, layer
		}
	}
	return Method{}, nil
}

// registeredMethod reads vm.Methods through the clone overlay.
func (vm *VM) registeredMethod(name string) (Method, bool) {
	if method, owner := vm.methodOverlay.lookupMethod(name); owner != nil {
		return method, true
	}
	if method, ok := vm.Methods[name]; ok {
		return method, true
	}
	return vm.lazyRegisteredMethod(name)
}

// registeredOverloads reads vm.MethodOverloads through the clone overlay.
func (vm *VM) registeredOverloads(name string) []Method {
	for layer := vm.methodOverlay; layer != nil; layer = layer.parent {
		if methods, ok := layer.overloads[name]; ok {
			return methods
		}
	}
	if methods, ok := vm.MethodOverloads[name]; ok {
		return methods
	}
	return vm.lazyRegisteredOverloads(name)
}

// registeredFolded reads vm.MethodFolded through the clone overlay. The name
// must already be lower case.
func (vm *VM) registeredFolded(foldedName string) []Method {
	for layer := vm.methodOverlay; layer != nil; layer = layer.parent {
		if methods, ok := layer.folded[foldedName]; ok {
			return methods
		}
	}
	if methods, ok := vm.MethodFolded[foldedName]; ok {
		return methods
	}
	return vm.lazyRegisteredFolded(foldedName)
}
