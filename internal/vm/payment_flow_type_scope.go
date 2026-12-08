package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

// Sale and reversal responses satisfy GatewayResponse in type tests and casts,
// including when the concrete platform object is held as Object.
func (vm *VM) paymentGatewayResponseInterfaceMatch(concreteType, targetType string) bool {
	if !strings.EqualFold(targetType, "commercepayments.GatewayResponse") ||
		!strings.EqualFold(typesys.PaymentAdapterInterface(concreteType), targetType) {
		return false
	}
	concrete, foundConcrete := vm.lookupClassRaw(concreteType)
	target, foundTarget := vm.lookupClassRaw(targetType)
	return (!foundConcrete || concrete.PlatformType) && (!foundTarget || target.PlatformType)
}

// These interface edges were captured in anonymous Apex and test classes.
// The request edge is used by constructors in direct test methods.
func (vm *VM) paymentFlowCapturedInterface(name string) string {
	if vm == nil || vm.currentTrigger {
		return ""
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	edge := typesys.PaymentFlowCapturedInterface(name, version)
	if edge == "" {
		return ""
	}
	if class, ok := vm.lookupClass(name); ok && !class.PlatformType {
		return ""
	}
	if vm.testContext == nil {
		if vm.currentClass == "" && vm.currentMethod.ClassName == "" {
			return edge
		}
		if vm.currentMethod.anonymousLocal && edge == "commercepayments.GatewayResponse" {
			return edge
		}
	}
	className := vm.currentMethod.ClassName
	if className == "" {
		className = vm.currentClass
	}
	class, ok := vm.lookupClass(className)
	if vm.testContext != nil && ok && class.IsTest && (edge == "commercepayments.GatewayResponse" || methodHasModifier(vm.currentMethod.Modifiers, "istest") || methodHasModifier(vm.currentMethod.Modifiers, "testmethod")) {
		return edge
	}
	return ""
}

// Convert just the constructor argument. The passive context stores the
// interface view so getPaymentRequest can return it with its concrete identity.
func (vm *VM) convertPaymentFlowContextRequest(args []Value) {
	const context = "commercepayments.PaymentGatewayContext"
	const requestInterface = "commercepayments.PaymentGatewayRequest"
	if vm.testContext == nil {
		return
	}
	if class, ok := vm.lookupClassRaw(context); ok && !class.PlatformType {
		return
	}
	request := args[0].Type
	if !strings.EqualFold(vm.paymentFlowCapturedInterface(request), requestInterface) {
		return
	}
	if !matchingPaymentRequestKind(request, args[1]) {
		return
	}
	if class, ok := vm.lookupClassRaw(requestInterface); ok && !class.PlatformType {
		return
	}
	args[0].Static = requestInterface
}

func matchingPaymentRequestKind(request string, kind Value) bool {
	if !strings.EqualFold(kind.Type, "commercepayments.RequestType") {
		return false
	}
	switch strings.ToLower(request) {
	case "commercepayments.salerequest":
		return strings.EqualFold(kind.Text, "Sale")
	case "commercepayments.authorizationreversalrequest":
		return strings.EqualFold(kind.Text, "AuthorizationReversal")
	}
	return false
}

// The context getter preserves the concrete request identity, including its
// PaymentGatewayRequest interface when the returned value is stored as Object.
func (vm *VM) paymentGatewayInterfaceInstanceOf(concreteType, target string) bool {
	if !strings.EqualFold(target, "commercepayments.PaymentGatewayRequest") {
		return vm.paymentGatewayResponseInterfaceMatch(concreteType, target)
	}
	if !strings.EqualFold(vm.paymentFlowCapturedInterface(concreteType), target) {
		return false
	}
	class, found := vm.lookupClassRaw(target)
	return !found || class.PlatformType
}

// A direct context assignment can pass a typed request to the constructor.
func paymentFlowContextInitializer(targetType string, e ir.Expr) bool {
	if !strings.EqualFold(targetType, "commercepayments.PaymentGatewayContext") || e.Kind != ir.ExprCall || !strings.EqualFold(e.Callee, "new:commercepayments.PaymentGatewayContext") || len(e.Args) != 2 || len(e.NamedArgs) != 0 {
		return false
	}
	if e.Args[1].Kind != ir.ExprVariable {
		return false
	}
	return strings.EqualFold(e.Args[1].Name, "commercepayments.RequestType.Sale") || strings.EqualFold(e.Args[1].Name, "commercepayments.RequestType.AuthorizationReversal")
}
