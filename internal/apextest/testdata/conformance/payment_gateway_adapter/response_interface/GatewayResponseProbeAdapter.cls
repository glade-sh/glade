global class GatewayResponseProbeAdapter implements CommercePayments.PaymentGatewayAdapter {
    private String kind;
    global GatewayResponseProbeAdapter(String kind) {
        this.kind = kind;
    }
    global CommercePayments.GatewayResponse processRequest(CommercePayments.PaymentGatewayContext context) {
        switch on kind {
            when 'sale' { return new CommercePayments.SaleResponse(); }
            when 'reversal' { return new CommercePayments.AuthorizationReversalResponse(); }
            when else { return new CommercePayments.CaptureResponse(); }
        }
    }
}
