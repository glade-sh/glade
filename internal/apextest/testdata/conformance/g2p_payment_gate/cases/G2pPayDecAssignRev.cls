@IsTest private class G2pPayDecAssignRev {
    @IsTest static void probe() {
        Decimal amount = 2.75;
        commercepayments.AuthorizationReversalRequest request;
        request = new commercepayments.AuthorizationReversalRequest(amount, 'synthetic');
    }
}
