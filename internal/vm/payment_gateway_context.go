package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

func (vm *VM) paymentRequestArgumentsMatch(args []ir.Expr) bool {
	amount := vm.paymentRequestArgumentType(args[0])
	if !strings.EqualFold(amount, "Double") && !strings.EqualFold(amount, "Integer") {
		return false
	}
	if len(args) == 1 {
		return true
	}
	// These constructors accept an implicit conversion from Id to String.
	reference := vm.paymentRequestArgumentType(args[1])
	return strings.EqualFold(reference, "String") || strings.EqualFold(reference, "Id")
}

// Request construction in anonymous Apex fails at the call, including when
// the result is discarded or passed as a context constructor argument.
func (vm *VM) paymentConstructorOutsideTestError(expr ir.Expr, args []Value) error {
	name, constructor := strings.CutPrefix(expr.Callee, "new:")
	if !constructor || !hasTypePrefixFold(name, "commercepayments") || vm.testContext != nil ||
		vm.currentTrigger || len(expr.NamedArgs) != 0 ||
		((vm.currentClass != "" || vm.currentMethod.ClassName != "") && !vm.currentMethod.anonymousLocal) ||
		!typesys.PaymentFlowCapturedVersion(vm.currentMethod.APIVersion) {
		return nil
	}
	if class, found := vm.lookupClassRaw(name); found && !class.PlatformType {
		return nil
	}
	canonical := paymentRequestConstructorName(name, len(args))
	if canonical == "" {
		const context = "commercepayments.PaymentGatewayContext"
		if !strings.EqualFold(name, context) || len(args) != 2 ||
			args[0].Kind != ValueNull || !matchingPaymentRequestKind(args[0].Static, args[1]) {
			return nil
		}
		canonical = context
	} else if !vm.paymentRequestArgumentsMatch(expr.Args) {
		return nil
	}
	return newExceptionError("System.UnsupportedOperationException", canonical+" cannot be constructed directly outside of a test")
}

func (vm *VM) paymentRequestArgumentType(arg ir.Expr) string {
	switch arg.Kind {
	case ir.ExprVariable:
		name, found := vm.lookupGlobalName(arg.Name)
		if !found {
			return ""
		}
		return canonicalRuntimePlatformType(vm.VarTypes[name])
	case ir.ExprBinary:
		if arg.Left == nil || arg.Right == nil {
			return ""
		}
		return ir.BinaryResultType(arg.Operator, vm.paymentRequestArgumentType(*arg.Left), vm.paymentRequestArgumentType(*arg.Right))
	default:
		return vm.declaredExpressionType(arg)
	}
}

func paymentRequestConstructorName(typeName string, arity int) string {
	names := map[string]struct {
		canonical string
		arity     int
	}{
		"commercepayments.authorizationrequest":         {"commercepayments.AuthorizationRequest", 1},
		"commercepayments.capturerequest":               {"commercepayments.CaptureRequest", 2},
		"commercepayments.salerequest":                  {"commercepayments.SaleRequest", 1},
		"commercepayments.referencedrefundrequest":      {"commercepayments.ReferencedRefundRequest", 2},
		"commercepayments.authorizationreversalrequest": {"commercepayments.AuthorizationReversalRequest", 2},
	}
	shape, ok := names[strings.ToLower(typeName)]
	if !ok || arity != shape.arity {
		return ""
	}
	return shape.canonical
}

// Native payment constructors expose some arguments under different property
// names. Retain the supplied identities rather than creating default DTOs.
func (vm *VM) bindPassivePaymentConstructor(object *Value, ctor Method, args []Value) {
	if !ctor.IsConstructor || len(ctor.Program.Instructions) != 0 {
		return
	}
	if class, found := vm.lookupClass(ctor.ClassName); found && !class.PlatformType {
		return
	}
	switch strings.ToLower(ctor.ClassName) {
	case "commercepayments.paymentgatewaycontext":
		if len(args) == 2 {
			object.Fields["paymentRequest"] = args[0]
			object.Fields["paymentRequestType"] = args[1]
		}
	case "commercepayments.paymentgatewaynotificationcontext":
		if len(args) == 1 {
			object.Fields["paymentGatewayNotificationRequest"] = args[0]
		}
	case "commercepayments.capturerequest", "commercepayments.authorizationreversalrequest":
		if len(args) == 2 {
			object.Fields["paymentAuthorizationId"] = args[1]
		}
	case "commercepayments.authapipaymentmethodrequest":
		if len(args) == 1 {
			object.Fields["cardPaymentMethod"] = args[0]
		}
	}
}
