@IsTest private class G2pPayDecCallRev {
    static void observe(commercepayments.AuthorizationReversalRequest request) { System.assert(request != null); }
    @IsTest static void probe() {
        Decimal amount = 2.75;
        observe(new commercepayments.AuthorizationReversalRequest(amount, 'synthetic'));
    }
}
