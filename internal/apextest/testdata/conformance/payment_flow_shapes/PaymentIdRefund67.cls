@IsTest
private class PaymentIdRefund67 {
    @IsTest
    static void constructsRequest() {
        Double amount = 7.25;
        Id ref = '001' + '000000000001';
        commercepayments.ReferencedRefundRequest request = new commercepayments.ReferencedRefundRequest(amount, ref);
        System.assertEquals(amount, request.amount);
        System.assertEquals(String.valueOf(ref), request.PaymentId);
    }
}
