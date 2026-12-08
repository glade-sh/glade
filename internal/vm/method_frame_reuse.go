package vm

import (
	"context"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/ir"
)

type reusableMethodFrame struct {
	values      map[string]Value
	types       map[string]string
	parameter   string
	hasReceiver bool
}

var methodFramePool = sync.Pool{New: func() any { return new(reusableMethodFrame) }}

func borrowMethodFrame(parameter string, hasReceiver bool) *reusableMethodFrame {
	frame := methodFramePool.Get().(*reusableMethodFrame)
	if frame.values == nil || frame.parameter != parameter || frame.hasReceiver != hasReceiver {
		frame.values = make(map[string]Value, 2)
		frame.types = make(map[string]string, 1)
		frame.parameter = parameter
		frame.hasReceiver = hasReceiver
	}
	return frame
}

func (frame *reusableMethodFrame) release() {
	// Keep the binding slots for the next invocation without retaining values
	// from the completed call.
	frame.values[frame.parameter] = Value{}
	if frame.hasReceiver {
		frame.values["this"] = Value{}
	}
	methodFramePool.Put(frame)
}

// A direct parameter return has a fixed binding layout throughout execution.
// A frame that debug, coverage, cancellation, or strict heap checks can
// observe needs its own binding maps.
func (vm *VM) canReuseMethodFrame(method *Method, result *Result) bool {
	body := method.Program.Instructions
	if len(body) != 1 || body[0].Op != ir.OpReturn || body[0].Expr.Kind != ir.ExprVariable ||
		body[0].Expr.Name != method.Params[0].Name || strings.EqualFold(method.Params[0].Name, "this") ||
		method.IsConstructor || methodHasModifier(method.Modifiers, "passive-generated") {
		return false
	}
	return vm.limitMode != LimitModeStrict && !vm.hasDebugHooks && vm.coverage == nil &&
		!traceIsEnabled(result) && vm.scopeAliasTraversalObserver == nil && vm.ctx == context.Background()
}

// Scalar returns do not enter collection conversion or object initialization
// while the reusable maps are installed.
func methodFrameScalar(kind ValueKind, ref uint64) bool {
	switch kind {
	case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		return ref == 0
	default:
		return false
	}
}
