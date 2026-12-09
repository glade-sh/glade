@IsTest private class G2pPayResNullSale {
    @IsTest static void probe() {
        commercepayments.SaleResponse original = null;
        commercepayments.GatewayResponse response = original;
        System.assertEquals(null, response);
    }
}
