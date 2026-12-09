@IsTest private class G2pPayLiteralIntegerSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(7);
        System.assert(request != null);
    }
}
