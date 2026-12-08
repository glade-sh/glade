@IsTest private class G2pPayLiteralIntegerRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(7, 'synthetic');
        System.assert(request != null);
    }
}
