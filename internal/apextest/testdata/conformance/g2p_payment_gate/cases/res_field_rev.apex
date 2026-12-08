class Holder { public commercepayments.AuthorizationReversalResponse item; }
Holder holder = new Holder();
holder.item = new commercepayments.AuthorizationReversalResponse();
commercepayments.GatewayResponse response = holder.item;
System.assert(response === holder.item);
