@IsTest private class G2pPayLiteralDecimalRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(7.25, 'synthetic');
        System.assert(request != null);
    }
}
