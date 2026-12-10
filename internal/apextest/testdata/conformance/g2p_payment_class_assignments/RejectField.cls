@IsTest
private class CLASS {
    private class Target {
        public commercepayments.PaymentGatewayContext slot;
    }
    @IsTest static void probe() {
        Target holder = new Target();
        String candidate = 'g2-synthetic';
        holder.slot = new commercepayments.PaymentGatewayContext(candidate, commercepayments.RequestType.Sale);
    }
}
