@IsTest private class G2pPayResOuterRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalResponse original = new commercepayments.AuthorizationReversalResponse();
        if (original != null) {
            commercepayments.GatewayResponse response = original;
        System.assert(response === original);
        }
    }
}
