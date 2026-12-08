@IsTest private class G2pPayResParamRev {
    static void checkResponse(commercepayments.AuthorizationReversalResponse original) { commercepayments.GatewayResponse response = original;
    System.assert(response === original); }
    @IsTest static void probe() {
        checkResponse(new commercepayments.AuthorizationReversalResponse());
    }
}
