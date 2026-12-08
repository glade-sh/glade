@IsTest private class G2pPayDecCallSale {
    static void observe(commercepayments.SaleRequest request) { System.assert(request != null); }
    @IsTest static void probe() {
        Decimal amount = 2.75;
        observe(new commercepayments.SaleRequest(amount));
    }
}
