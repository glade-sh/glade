@IsTest private class G2pPayDecAssignSale {
    @IsTest static void probe() {
        Decimal amount = 2.75;
        commercepayments.SaleRequest request;
        request = new commercepayments.SaleRequest(amount);
    }
}
