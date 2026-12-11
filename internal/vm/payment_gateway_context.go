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
// the result is discarded, stored as Object, or passed as a context
// constructor argument (g2p_payment_adapter_neighbors/org.tsv:97-115,135-153,192-210,268-286,306-324).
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
	const notification = "commercepayments.PaymentGatewayNotificationContext"
	if strings.EqualFold(name, notification) && vm.inTopLevelAnonymousSource() && len(args) == 1 &&
		args[0].Kind == ValueNull && vm.conversionScore("commercepayments.PaymentGatewayNotificationRequest", args[0]) >= 0 {
		return newExceptionError("System.UnsupportedOperationException", notification+" cannot be constructed directly outside of a test")
	}
	canonical := paymentRequestConstructorName(name, len(args))
	if canonical == "commercepayments.PostAuthorizationRequest" && (!vm.inTopLevelAnonymousSource() ||
		!strings.EqualFold(vm.paymentRequestArgumentType(expr.Args[0]), "Double")) {
		return nil
	}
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
	case ir.ExprCall:
		// Both captured reference calls have a single static signature at
		// this arity. Read its return type after resolving the Apex receiver.
		callee := arg.Callee
		if arg.Left != nil {
			callee = exprReceiverName(*arg.Left) + "." + callee
		}
		idFactory := strings.EqualFold(callee, "Id.valueOf") && len(arg.Args) == 1
		userID := strings.EqualFold(callee, "UserInfo.getUserId") && len(arg.Args) == 0
		if (idFactory || userID) && !vm.calleeStartsWithRuntimeReceiver(callee, nil) {
			owner, member, ok := vm.splitClassMember(callee)
			if class, found := vm.lookupClassRaw(owner); ok && (!found || class.PlatformType) {
				if method, found := vm.generatedPlatformStaticMethodByNameArity(owner, member, len(arg.Args)); found {
					return method.ReturnType
				}
			}
		}
	}
	return vm.declaredExpressionType(arg)
}

func paymentRequestConstructorName(typeName string, arity int) string {
	names := map[string]struct {
		canonical string
		arity     int
	}{
		"commercepayments.authorizationrequest":         {"commercepayments.AuthorizationRequest", 1},
		"commercepayments.capturerequest":               {"commercepayments.CaptureRequest", 2},
		"commercepayments.salerequest":                  {"commercepayments.SaleRequest", 1},
		"commercepayments.postauthorizationrequest":     {"commercepayments.PostAuthorizationRequest", 1},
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
