class Holder { public commercepayments.SaleResponse item; }
Holder holder = new Holder();
holder.item = new commercepayments.SaleResponse();
commercepayments.GatewayResponse response = holder.item;
System.assert(response === holder.item);
