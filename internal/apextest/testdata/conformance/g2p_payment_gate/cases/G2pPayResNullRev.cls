@IsTest private class G2pPayResNullRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalResponse original = null;
        commercepayments.GatewayResponse response = original;
        System.assertEquals(null, response);
    }
}
