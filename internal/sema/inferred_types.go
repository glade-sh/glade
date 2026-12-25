package sema

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// The checks of one call infer the types of its receiver and its arguments
// several times over, and each link of a chain of calls infers the links before
// it. So the types a body's expressions have are kept while they can not change.
//
// An inference reads five things, and an answer is kept for exactly them:
//   - the text: the key, trimmed as the inference trims it;
//   - the bindings: only those that were frozen, one map with its own answers;
//   - the types: one view, the one that froze the bindings. A copy of the view
//     that differs in anything gets no kept answer and gives none;
//   - the platform types and fields made visible so far: the answers go when the
//     view's hydration epoch moves, also if that happens while one is worked out;
//   - the inferences around it, by the limit on their depth and by the rule that
//     an expression inside itself has no type: an answer either of them had a
//     part in is not kept, and a kept one is not given where the limit would
//     have cut it.

// semaInferenceDepth bounds how deep inferences nest.
const semaInferenceDepth = 64

// semaInference is what the text inferences of one body share.
type semaInference struct {
	// scopes holds the bindings of the running inferences and of the last few
	// that were frozen.
	scopes []*semaInferenceScope
	// running holds the running inferences of all bindings, outermost first.
	running []semaRunningInference
	// open is raised when an answer depends on the inferences around it: it is
	// empty because the expression is being inferred already, or because the
	// nesting is too deep.
	open bool
}

type semaRunningInference struct {
	scope *semaInferenceScope
	view  *semaTypeMemberView
}

type semaInferenceScope struct {
	// bindings and view are told from others by their address. The scope holds
	// both, so nothing else can get it while there are answers for them.
	bindings map[string]string
	view     *semaTypeMemberView
	// active holds the running inferences, outermost first, and deepest the
	// greatest number of them that was around one since it was last reset.
	active  []string
	depth   int
	deepest int
	// known is nil unless the bindings are frozen. It holds for epoch.
	known map[string]semaInferredType
	epoch uint64
	// frozen is what the frozen bindings held, for semaRepeatInferences.
	frozen map[string]string
}

type semaInferredType struct {
	typeName string
	// height is how many inferences the deepest one below this was nested in.
	height int
}

// semaRepeatInferences infers every kept type again and compares. The tests of
// this package set it.
var semaRepeatInferences bool

const semaFrozenScopes = 4

func semaSameBindings(a, b map[string]string) bool {
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

// frozen returns bindings that nobody writes to any more, and lets inferences
// under them keep their answers.
func (v *semaTypeMemberView) frozen(bindings map[string]string) map[string]string {
	if v == nil {
		// Without a view an inference notes its state in the bindings.
		return maps.Clone(bindings)
	}
	if v.inference == nil {
		v.inference = &semaInference{}
	}
	scope := v.inference.scope(bindings)
	if scope == nil {
		scope = &semaInferenceScope{bindings: bindings, view: v}
		v.inference.add(scope)
	}
	if scope.known == nil {
		scope.known, scope.epoch = make(map[string]semaInferredType), *v.fieldHydrationEpoch()
		if semaRepeatInferences {
			scope.frozen = maps.Clone(bindings)
		}
	}
	return bindings
}

func (n *semaInference) scope(bindings map[string]string) *semaInferenceScope {
	for i := len(n.scopes) - 1; i >= 0; i-- {
		if semaSameBindings(n.scopes[i].bindings, bindings) {
			return n.scopes[i]
		}
	}
	return nil
}

// add keeps scope and drops the oldest that no inference runs in.
func (n *semaInference) add(scope *semaInferenceScope) {
	if len(n.scopes) >= semaFrozenScopes {
		if idle := slices.IndexFunc(n.scopes, func(s *semaInferenceScope) bool { return s.depth == 0 }); idle >= 0 {
			n.scopes = slices.Delete(n.scopes, idle, idle+1)
		}
	}
	n.scopes = append(n.scopes, scope)
}

func (v *semaTypeMemberView) inferArgType(arg string, bindings map[string]string) string {
	if v.inference == nil {
		v.inference = &semaInference{}
	}
	n := v.inference
	scope := n.scope(bindings)
	if scope == nil {
		scope = &semaInferenceScope{bindings: bindings, view: v}
		n.add(scope)
	}
	if scope.depth > semaInferenceDepth {
		n.open = true
		return ""
	}
	scope.deepest = max(scope.deepest, scope.depth)
	arg = semaTrimSafeNavigationReceiverSuffix(strings.TrimSpace(arg))
	tracked := semaInferenceTrackableArg(arg)
	kept := tracked && scope.known != nil && scope.view == v
	repeat, wanted := false, ""
	if tracked {
		if kept {
			if epoch := *v.fieldHydrationEpoch(); epoch != scope.epoch {
				clear(scope.known)
				scope.epoch = epoch
			}
			if semaRepeatInferences && !maps.Equal(scope.frozen, bindings) {
				panic("bindings changed after they were frozen")
			}
			if known, ok := scope.known[arg]; ok && scope.depth+known.height <= semaInferenceDepth {
				if !semaRepeatInferences {
					scope.deepest = max(scope.deepest, scope.depth+known.height)
					return known.typeName
				}
				repeat, wanted = true, known.typeName
			}
		}
		if slices.Contains(scope.active, arg) {
			n.open = true
			return ""
		}
		scope.active = append(scope.active, arg)
	}
	openBefore, deepestBefore := n.open, scope.deepest
	n.open, scope.deepest = false, scope.depth
	scope.depth++
	n.running = append(n.running, semaRunningInference{scope, v})
	visible := *v.fieldHydrationEpoch()
	typeName := inferSemaArgTypeWithModelUncached(arg, bindings, v)
	n.running = n.running[:len(n.running)-1]
	scope.depth--
	if tracked {
		scope.active = scope.active[:len(scope.active)-1]
	}
	if repeat && typeName != wanted {
		panic(fmt.Sprintf("the inferred type of %q changed from %q to %q", arg, wanted, typeName))
	}
	if kept && !n.open && *v.fieldHydrationEpoch() == visible {
		scope.known[arg] = semaInferredType{typeName: typeName, height: scope.deepest - scope.depth}
	}
	n.open = n.open || openBefore
	if around := len(n.running) - 1; around >= 0 && n.running[around] != (semaRunningInference{scope, v}) {
		// Under other bindings or in another view the nesting is counted apart.
		n.open = true
	}
	scope.deepest = max(scope.deepest, deepestBefore)
	if scope.depth == 0 && scope.known == nil {
		n.scopes = slices.DeleteFunc(n.scopes, func(s *semaInferenceScope) bool { return s == scope })
	}
	return typeName
}
