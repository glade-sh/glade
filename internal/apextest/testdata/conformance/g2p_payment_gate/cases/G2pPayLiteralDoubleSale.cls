@IsTest private class G2pPayLiteralDoubleSale {
    @IsTest static void probe() {
        commercepayments.SaleRequest request = new commercepayments.SaleRequest((Double)7.25);
        System.assert(request != null);
    }
}
