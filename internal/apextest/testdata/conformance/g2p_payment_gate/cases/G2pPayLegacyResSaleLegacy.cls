@IsTest private class G2pPayLegacyResSaleLegacy {
    static testMethod void probe() {
        commercepayments.SaleResponse original = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(response === original);
    }
}
