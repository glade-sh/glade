@IsTest private class G2pPayConcreteResMemberSale {
    @IsTest static void probe() {
        commercepayments.SaleResponse original = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse response = original;
        System.assert(original instanceof commercepayments.GatewayResponse);
    }
}
