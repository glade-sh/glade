@IsTest private class G2pPayBareDecimalRev {
    @IsTest static void probe() {
        new commercepayments.AuthorizationReversalRequest(7.25, 'synthetic');
    }
}
