@IsTest
private class G4Pay26saleparameter62 {
static void helper(commercepayments.SaleResponse sample) {
    commercepayments.GatewayResponse gateway = sample;
    System.assert(false, 'G4:' + (gateway === sample));
}
    @IsTest static void probe() {
        helper(new commercepayments.SaleResponse());
    }
}
