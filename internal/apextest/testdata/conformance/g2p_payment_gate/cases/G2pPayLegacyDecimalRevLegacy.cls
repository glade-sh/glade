@IsTest private class G2pPayLegacyDecimalRevLegacy {
    static testMethod void probe() {
        Decimal amount = 2.75;
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(amount, 'synthetic');
    }
}
