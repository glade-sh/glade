@IsTest
private class G4Pay23salereturn67 {
static commercepayments.SaleRequest helper(Decimal amount) { return new commercepayments.SaleRequest(amount); }
    @IsTest static void probe() {
        commercepayments.SaleRequest sample = helper(3.25);
        System.assert(false, 'G4:completed');
    }
}
