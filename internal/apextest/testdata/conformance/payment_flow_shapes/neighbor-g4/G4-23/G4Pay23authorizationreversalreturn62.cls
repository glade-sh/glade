@IsTest
private class G4Pay23authorizationreversalreturn62 {
static commercepayments.AuthorizationReversalRequest helper(Decimal amount) { return new commercepayments.AuthorizationReversalRequest(amount, 'G4 Lark'); }
    @IsTest static void probe() {
        commercepayments.AuthorizationReversalRequest sample = helper(3.25);
        System.assert(false, 'G4:completed');
    }
}
