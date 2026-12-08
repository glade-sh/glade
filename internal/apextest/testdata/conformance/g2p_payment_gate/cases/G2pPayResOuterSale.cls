@IsTest private class G2pPayResOuterSale {
    @IsTest static void probe() {
        commercepayments.SaleResponse original = new commercepayments.SaleResponse();
        if (original != null) {
            commercepayments.GatewayResponse response = original;
        System.assert(response === original);
        }
    }
}
