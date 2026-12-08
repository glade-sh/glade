@IsTest private class G2pPayLegacyResRevLegacy {
    static testMethod void probe() {
        commercepayments.AuthorizationReversalResponse original = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(response === original);
    }
}
