@IsTest private class G2pPayConcreteResMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalResponse original = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(original instanceof commercepayments.GatewayResponse);
    }
}
