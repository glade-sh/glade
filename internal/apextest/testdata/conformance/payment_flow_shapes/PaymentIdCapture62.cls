@IsTest
private class PaymentIdCapture62 {
    @IsTest
    static void constructsRequest() {
        Double amount = 7.25;
        Id ref = '001' + '000000000001';
        commercepayments.CaptureRequest request = new commercepayments.CaptureRequest(amount, ref);
        System.assertEquals(amount, request.amount);
        System.assertEquals(String.valueOf(ref), request.paymentAuthorizationId);
    }
}
