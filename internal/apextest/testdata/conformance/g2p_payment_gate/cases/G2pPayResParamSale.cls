@IsTest private class G2pPayResParamSale {
    static void checkResponse(commercepayments.SaleResponse original) { commercepayments.GatewayResponse response = original;
    System.assert(response === original); }
    @IsTest static void probe() {
        checkResponse(new commercepayments.SaleResponse());
    }
}
