@IsTest private class G2pPayResFieldRev {
    class Holder { public commercepayments.AuthorizationReversalResponse item; }
    @IsTest static void probe() {
        Holder holder = new Holder();
        holder.item = new commercepayments.AuthorizationReversalResponse();
        commercepayments.GatewayResponse response = holder.item;
        System.assert(response === holder.item);
    }
}
