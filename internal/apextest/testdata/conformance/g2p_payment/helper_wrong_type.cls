@IsTest private class CLASS {
    static void verifyType() {
        String local = 'wrong type';
        commercepayments.GatewayResponse gateway = local;
    }
    @IsTest static void probe() { verifyType(); }
}
