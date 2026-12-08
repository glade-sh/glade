@IsTest private class G2pPayDecReturnRev {
    static commercepayments.AuthorizationReversalRequest makeRequest(Decimal amount) { return new commercepayments.AuthorizationReversalRequest(amount, 'synthetic'); }
    @IsTest static void probe() {
        System.assert(makeRequest(2.75) != null);
    }
}
