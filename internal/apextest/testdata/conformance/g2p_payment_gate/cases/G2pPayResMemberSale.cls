@IsTest private class G2pPayResMemberSale {
    @IsTest static void probe() {
        commercepayments.SaleResponse original = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse response = original;
        Object observed = response;
        System.assert(observed instanceof commercepayments.GatewayResponse);
    }
}
