@IsTest
private class G4Pay26authorizationreversalparameter67 {
static void helper(commercepayments.AuthorizationReversalResponse sample) {
    commercepayments.GatewayResponse gateway = sample;
    System.assert(false, 'G4:' + (gateway === sample));
}
    @IsTest static void probe() {
        helper(new commercepayments.AuthorizationReversalResponse());
    }
}
