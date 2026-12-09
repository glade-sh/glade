@IsTest private class G2pPayDirectResMemberRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalResponse original = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(response instanceof commercepayments.GatewayResponse);
    }
}
