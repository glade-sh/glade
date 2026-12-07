Integer castCount = 0;
for (Object response : new List<Object>{sale, reversal, capture}) {
    if (response instanceof CommercePayments.GatewayResponse) {
        CommercePayments.GatewayResponse gateway = (CommercePayments.GatewayResponse)response;
        Object roundTrip = gateway;
        System.assert(response === roundTrip, 'cast preserved response identity');
        castCount++;
    }
}
System.assertEquals(3, castCount, 'all three responses passed the guard and cast');
