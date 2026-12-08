@IsTest private class G2pPayResFieldSale {
    class Holder { public commercepayments.SaleResponse item; }
    @IsTest static void probe() {
        Holder holder = new Holder();
        holder.item = new commercepayments.SaleResponse();
        commercepayments.GatewayResponse response = holder.item;
        System.assert(response === holder.item);
    }
}
