@IsTest private class G2pPayLegacyDecimalSaleLegacy {
    static testMethod void probe() {
        Decimal amount = 2.75;
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(amount);
    }
}
