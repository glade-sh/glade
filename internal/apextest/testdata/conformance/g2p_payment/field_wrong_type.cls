@IsTest private class CLASS {
    static commercepayments.PaymentGatewayContext held;
    @IsTest static void probe() {
        held = new commercepayments.PaymentGatewayContext('wrong type', commercepayments.RequestType.Sale);
    }
}
