@IsTest private class G2pPayLiteralDecimalSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest(7.25);
        System.assert(request != null);
    }
}
