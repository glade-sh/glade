@IsTest private class G2pPayLiteralDoubleRev {
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest((Double)7.25, 'synthetic');
        System.assert(request != null);
    }
}
