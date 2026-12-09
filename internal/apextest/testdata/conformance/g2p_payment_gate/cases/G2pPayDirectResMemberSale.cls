@IsTest private class G2pPayDirectResMemberSale {
    @IsTest static void probe() {
        commercepayments.SaleResponse original = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(response instanceof commercepayments.GatewayResponse);
    }
}
