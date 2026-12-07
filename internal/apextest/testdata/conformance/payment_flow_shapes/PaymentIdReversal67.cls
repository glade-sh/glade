@IsTest
private class PaymentIdReversal67 {
    @IsTest
    static void constructsRequest() {
        Double amount = 7.25;
        Id ref = '001' + '000000000001';
        commercepayments.AuthorizationReversalRequest request = new commercepayments.AuthorizationReversalRequest(amount, ref);
        System.assertEquals(amount, request.amount);
        System.assertEquals(String.valueOf(ref), request.paymentAuthorizationId);
    }
}
