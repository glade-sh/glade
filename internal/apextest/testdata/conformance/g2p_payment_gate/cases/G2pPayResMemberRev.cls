@IsTest private class G2pPayResMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalResponse original = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse response = original;
        Object observed = response;
        System.assert(observed instanceof commercepayments.GatewayResponse);
    }
}
