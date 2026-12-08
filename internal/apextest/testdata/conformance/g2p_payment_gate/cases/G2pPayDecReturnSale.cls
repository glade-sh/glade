@IsTest private class G2pPayDecReturnSale {
    static commercepayments.SaleRequest makeRequest(Decimal amount) { return new commercepayments.SaleRequest(amount); }
    @IsTest static void probe() {
        System.assert(makeRequest(2.75) != null);
    }
}
