package apextest

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func runPaymentAdapterProject(t *testing.T, api string, classes map[string]string, body string) {
	t.Helper()
	classes["AdapterCallerTest"] = "@IsTest private class AdapterCallerTest { @IsTest static void exercise() {\n" + body + "\n} }"
	index := nativeBoundaryIndex(t, api, classes, nil)
	analysis := sema.Analyze(index)
	if index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("project diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	result := Run(index, Options{SelectedClasses: []string{"AdapterCallerTest"}, SelectedMethod: "exercise", NoDiskCache: true, Parallelism: 1})
	if s := result.Summary(); s.Total != 1 || s.Passed != 1 {
		details, _ := json.Marshal(result.Suites)
		t.Fatalf("adapter call: %s", details)
	}
}

// These casing, inheritance and reflection paths already dispatch on the base.
func TestPaymentGatewayAdapterProjectControls(t *testing.T) {
	const adapter = `global class XAdapter implements %s {
        global CommercePayments.GatewayResponse processRequest(CommercePayments.PaymentGatewayContext context) {
            return new CommercePayments.CaptureResponse();
        }
    }`
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, name := range []string{"CommercePayments.PaymentGatewayAdapter", "commercepayments.paymentgatewayadapter", "CoMmErCePaYmEnTs.PaYmEnTgAtEwAyAdApTeR"} {
			t.Run(api+"/"+name, func(t *testing.T) {
				runPaymentAdapterProject(t, api, map[string]string{"XAdapter": fmt.Sprintf(adapter, name)}, `
                    CommercePayments.PaymentGatewayAdapter adapter = new XAdapter();
                    System.assert(adapter.processRequest(null) instanceof CommercePayments.CaptureResponse);
                    System.assert(new XAdapter().processRequest(null) instanceof CommercePayments.CaptureResponse);`)
			})
		}
		t.Run(api+"/inheritance", func(t *testing.T) {
			runPaymentAdapterProject(t, api, map[string]string{
				"ParentAdapter": `global virtual class ParentAdapter implements CommercePayments.PaymentGatewayAdapter {
                    private String label;
                    global ParentAdapter() { label = 'constructed'; }
                    private class ResultBuilder {
                        public CommercePayments.CaptureResponse build() { return new CommercePayments.CaptureResponse(); }
                    }
                    private static ResultBuilder builder() { return new ResultBuilder(); }
                    private CommercePayments.GatewayResponse capture() {
                        System.assertEquals('constructed', label);
                        return builder().build();
                    }
                    global virtual CommercePayments.GatewayResponse processRequest(CommercePayments.PaymentGatewayContext context) { return capture(); }
                }`,
				"ChildAdapter": `global class ChildAdapter extends ParentAdapter {}`,
			}, `CommercePayments.PaymentGatewayAdapter direct = new ChildAdapter();
            System.assert(direct.processRequest(null) instanceof CommercePayments.CaptureResponse);
            CommercePayments.PaymentGatewayAdapter reflected = (CommercePayments.PaymentGatewayAdapter)Type.forName('ChildAdapter').newInstance();
            System.assert(reflected.processRequest(null) instanceof CommercePayments.CaptureResponse);`)
		})
		t.Run(api+"/reflection", func(t *testing.T) {
			runPaymentAdapterProject(t, api, map[string]string{"XAdapter": fmt.Sprintf(adapter, "CommercePayments.PaymentGatewayAdapter")}, `
                CommercePayments.PaymentGatewayAdapter adapter = (CommercePayments.PaymentGatewayAdapter)Type.forName('XAdapter').newInstance();
                System.assert(adapter.processRequest(null) instanceof CommercePayments.CaptureResponse);`)
		})
	}
}

// Salesforce's Core Payments Reference Gateway Integration Adapters exercise
// these conversions in both the adapter and its callers. SaleResponse is
// the modeled sale result; CommercePayments.SaleApiResponse is unsupported.
func TestPaymentGatewayAdapterDispatchProject(t *testing.T) {
	testPaymentGatewayAdapterDispatchProject(t, false)
}

func TestPaymentGatewayAdapterDispatchProjectControls(t *testing.T) {
	testPaymentGatewayAdapterDispatchProject(t, true)
}

func testPaymentGatewayAdapterDispatchProject(t *testing.T, controls bool) {
	t.Helper()
	cases := []struct {
		kind, request, args, response, setter, laterSetter string
		controlAtAPI62                                     bool
	}{
		{"Authorize", "AuthorizationRequest", "amount", "AuthorizationResponse", "setGatewayAuthCode('authorized')", "", true},
		{"Capture", "CaptureRequest", "amount, ref", "CaptureResponse", "setAsync(false)", "", true},
		{"Sale", "SaleRequest", "amount", "SaleResponse", "setGatewayResultCode('ok')", "setAsync(false)", false},
		{"ReferencedRefund", "ReferencedRefundRequest", "amount, ref", "ReferencedRefundResponse", "setGatewayResultCode('ok')", "setAsync(false)", true},
		{"AuthorizationReversal", "AuthorizationReversalRequest", "amount, ref", "AuthorizationReversalResponse", "setGatewayResultCode('ok')", "", false},
		{"PostAuth", "PostAuthorizationRequest", "amount", "PostAuthorizationResponse", "setGatewayAuthCode('posted')", "", false},
		{"Tokenize", "PaymentMethodTokenizationRequest", "", "PaymentMethodTokenizationResponse", "setGatewayToken('test-token')", "", false},
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, tc := range cases {
			isControl := api == "62.0" && tc.controlAtAPI62
			if isControl != controls {
				continue
			}
			t.Run(api+"/"+tc.kind, func(t *testing.T) {
				// Some response methods were added after API 62.
				setters := "response." + tc.setter + ";"
				if api != "62.0" || (tc.kind != "PostAuth" && tc.kind != "Tokenize") {
					setters += "\nresponse.setGatewayReferenceNumber('synthetic-ref');"
				}
				if api != "62.0" {
					setters += "\nresponse.setRetryDecision(CommercePayments.RetryDecision.NonRetriable);"
					if tc.laterSetter != "" {
						setters += "\nresponse." + tc.laterSetter + ";"
					}
				}
				source := fmt.Sprintf(`global class XAdapter implements CommercePayments.PaymentGatewayAdapter {
                    global CommercePayments.GatewayResponse processRequest(CommercePayments.PaymentGatewayContext ctx) {
                        switch on ctx.getPaymentRequestType() {
                            when %[1]s {
                                CommercePayments.%[2]s request = (CommercePayments.%[2]s)ctx.getPaymentRequest();
                                System.assertNotEquals(null, request);
                                CommercePayments.%[3]s response = new CommercePayments.%[3]s();
                                %[4]s
                                return response;
                            }
                            when else { return new CommercePayments.GatewayErrorResponse('400','unexpected request'); }
                        }
                    }
                }`, tc.kind, tc.request, tc.response, setters)
				caller := fmt.Sprintf(`Double amount = 7.25;
                    String ref = 'synthetic-ref';
                    CommercePayments.%[1]s req = new CommercePayments.%[1]s(%[2]s);
                    CommercePayments.PaymentGatewayContext ctx = new CommercePayments.PaymentGatewayContext(req, CommercePayments.RequestType.%[3]s);
                    System.assert(new XAdapter().processRequest(ctx) instanceof CommercePayments.%[4]s);
                    CommercePayments.PaymentGatewayContext empty = new CommercePayments.PaymentGatewayContext(null, null);
                    System.assert(new XAdapter().processRequest(empty) instanceof CommercePayments.GatewayErrorResponse);`, tc.request, tc.args, tc.kind, tc.response)
				runPaymentAdapterProject(t, api, map[string]string{"XAdapter": source}, caller)
			})
		}
		if controls {
			continue
		}
		t.Run(api+"/paymentMethodResponses", func(t *testing.T) {
			body := `CommercePayments.PaymentMethodDetailsResponse details = new CommercePayments.PaymentMethodDetailsResponse();
                CommercePayments.CardPaymentMethodResponse card = new CommercePayments.CardPaymentMethodResponse();
                card.setCardLastFour('1234');
                details.setCardPaymentMethod(card);
                try {
                    details.setCardPaymentMethod(null);
                    System.assert(false, 'expected the null payment method to be rejected');
                } catch (System.NullPointerException expected) {
                    System.assertNotEquals(null, expected);
                }
                CommercePayments.AlternativePaymentMethodResponse alternative = new CommercePayments.AlternativePaymentMethodResponse();
                alternative.setName('synthetic');
                details.setAlternativePaymentMethod(alternative);
                CommercePayments.ClientResponse client = new CommercePayments.ClientResponse('test', new Map<String,Object>());
                client.setGatewayToken('updated');
                System.assertEquals('updated', client.getGatewayToken());`
			if api != "62.0" { // BankPaymentMethodResponse was introduced in API 65.
				body += `CommercePayments.BankPaymentMethodResponse bank = new CommercePayments.BankPaymentMethodResponse();
                    bank.setBankName('synthetic');`
			}
			runPaymentAdapterProject(t, api, map[string]string{}, body)
		})
		t.Run(api+"/notification", func(t *testing.T) {
			body := `
                CommercePayments.PaymentGatewayNotificationRequest req = new CommercePayments.PaymentGatewayNotificationRequest(new Map<String,String>{'event' => 'capture'}, 'notice');
                CommercePayments.PaymentGatewayNotificationContext ctx = new CommercePayments.PaymentGatewayNotificationContext(req);
                System.assertEquals(req, ctx.getPaymentGatewayNotificationRequest());
                System.assertEquals('capture', ctx.getPaymentGatewayNotificationRequest().getHeaders().get('event'));
                CommercePayments.CaptureNotification capture = new CommercePayments.CaptureNotification();
                capture.setGatewayResultCode('ok');
                CommercePayments.ReferencedRefundNotification refund = new CommercePayments.ReferencedRefundNotification();
                refund.setGatewayResultCode('ok');
                CommercePayments.GatewayNotificationResponse response = new CommercePayments.GatewayNotificationResponse();
                response.setStatusCode(200);
                response.setResponseBody(Blob.valueOf('ok'));
            `
			if api != "62.0" { // SaleNotification and TokenizeNotification were introduced in API 65.
				body += `CommercePayments.SaleNotification sale = new CommercePayments.SaleNotification();
                    sale.setGatewayResultCode('ok');
                    CommercePayments.TokenizeNotification tokenize = new CommercePayments.TokenizeNotification();
                    tokenize.setGatewayToken('synthetic');`
			}
			runPaymentAdapterProject(t, api, map[string]string{}, body)
		})
	}
}

// Project classes that share a short name with the platform payment
// interfaces are unrelated types. The base already rejects these casts.
func TestPaymentGatewayAdapterSameNameProjectClassControls(t *testing.T) {
	const body = `Object request = new CommercePayments.PaymentMethodTokenizationRequest();
        Object response = new CommercePayments.PaymentMethodTokenizationResponse();
        System.assertEquals(new List<Boolean>{false, false, true, true}, new List<Boolean>{
            request instanceof PaymentGatewayRequest,
            response instanceof GatewayResponse,
            request instanceof CommercePayments.PaymentGatewayRequest,
            response instanceof CommercePayments.GatewayResponse
        }, 'type checks');
        Boolean requestRejected = false;
        Boolean responseRejected = false;
        try {
            PaymentGatewayRequest invalidRequest = (PaymentGatewayRequest) request;
        } catch (System.TypeException e) {
            requestRejected = true;
        }
        try {
            GatewayResponse invalidResponse = (GatewayResponse) response;
        } catch (System.TypeException e) {
            responseRejected = true;
        }
        System.assertEquals(new List<Boolean>{true, true}, new List<Boolean>{
            requestRejected, responseRejected
        }, 'project class casts');
        Object projectRequest = new PaymentGatewayRequest();
        Object projectResponse = new GatewayResponse();
        System.assertEquals(new List<Boolean>{true, true, false, false}, new List<Boolean>{
            ((PaymentGatewayRequest) projectRequest) === projectRequest,
            ((GatewayResponse) projectResponse) === projectResponse,
            projectRequest instanceof CommercePayments.PaymentGatewayRequest,
            projectResponse instanceof CommercePayments.GatewayResponse
        }, 'project instances');`
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, modifier := range []string{"", "virtual "} {
			classes := func() map[string]string {
				return map[string]string{
					"PaymentGatewayRequest": "public " + modifier + "class PaymentGatewayRequest {}",
					"GatewayResponse":       "public " + modifier + "class GatewayResponse {}",
				}
			}
			t.Run(api+"/"+modifier+"class/istest", func(t *testing.T) {
				runPaymentAdapterProject(t, api, classes(), body)
			})
			t.Run(api+"/"+modifier+"class/anonymous", func(t *testing.T) {
				index := nativeBoundaryIndex(t, api, classes(), nil)
				if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
					t.Fatalf("project diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
				}
				prepared := innerShapePrepareAnonymous(t, api, index, body)
				checkPaymentFlowCompilation(t, true, "", prepared.diagnostics)
				program, err := vm.CompileAnonymousWithOptions(prepared.body, vm.CompileOptions{
					APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.merged, prepared.body, api),
				})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				if _, err := runner.execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
