package vm

import "testing"

func TestGeneratedRuntimeDispositionRejectsNonDTOFallback(t *testing.T) {
	method := Method{
		Name:      "Ideas.findSimilar",
		ClassName: "Ideas",
		IsStatic:  true,
		Modifiers: []string{"passive-generated"},
	}

	if got := (New(nil)).generatedRuntimeDisposition(method, Null); got != generatedRuntimeUnsupported {
		t.Fatalf("Ideas.findSimilar disposition = %d, want unsupported", got)
	}
}

func TestGeneratedPlatformObjectMemberReceiverIncludesExplicitRuntimeHandlers(t *testing.T) {
	for _, typeName := range []string{
		"UserProvisioning.UserProvisioningProcessHandler",
		"UserProvisioning.DummyConnectorApexHandler",
		"workflow.Action",
		"workflow.ActionDml",
	} {
		if !generatedPlatformObjectMemberReceiver(typeName) {
			t.Fatalf("%s must route passive-generated methods through the platform handler", typeName)
		}
	}
}

func TestGeneratedPlatformMethodArgumentDispatch(t *testing.T) {
	machine := New(nil)
	for _, tc := range []struct {
		class, method string
		argument      Value
		static        bool
		wantException bool
	}{
		{"lxscheduler.SchedulerResources", "getAppointmentCandidates", Object("lxscheduler.GetAppointmentCandidatesInput"), true, true},
		{"lxscheduler.SchedulerResources", "getAppointmentSlots", Object("lxscheduler.GetAppointmentSlotsInput"), true, true},
		{"CommercePayments.PaymentMethodDetailsResponse", "setCardPaymentMethod", Object("CommercePayments.CardPaymentMethodResponse"), false, false},
		{"CommercePayments.PaymentMethodDetailsResponse", "setCardPaymentMethod", Null, false, true},
	} {
		t.Run(tc.class+"."+tc.method+"/"+string(tc.argument.Kind), func(t *testing.T) {
			args := []Value{tc.argument}
			method, ok := machine.generatedPlatformMethodForArgs(tc.class, tc.method, args, tc.static)
			if !ok {
				t.Fatalf("generated method not found: %s.%s", tc.class, tc.method)
			}
			err, handled := machine.generatedUnsupportedFamilyExplicitMethodError(method, Null, args)
			if !tc.wantException {
				if handled || err != nil {
					t.Fatalf("expected typed setter dispatch, got handled=%v, err=%v", handled, err)
				}
				return
			}
			thrown, ok := err.(*apexThrowError)
			if !handled || !ok || thrown.value.Type != "System.NullPointerException" || thrown.value.Fields["message"].Text != method.Name+" requires non-null arguments" {
				t.Fatalf("expected non-null argument exception, got handled=%v, err=%v", handled, err)
			}
		})
	}
}
