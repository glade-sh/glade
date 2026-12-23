@IsTest
private class PtrAdjacent {
    @IsTest static void probe() {
        Map<String, Object> m = PtrKit.loaded().getPopulatedFieldsAsMap();
        List<String> keys = new List<String>(m.keySet());
        keys.sort();
        List<String> parts = new List<String>();
        for (String k : keys) {
            if (k == 'IsProduct2Serialized' || k == 'ShipmentStatus' || k == 'Product2TransferRecordMode') {
                parts.add(k + '=' + String.valueOf(m.get(k)));
            }
        }
        parts.add(PtrKit.ins(PtrKit.loadedRows(2)));
        System.assertEquals('IsProduct2Serialized=false;Product2TransferRecordMode=SendAndReceive;ShipmentStatus=Shipped;ok', String.join(parts, ';'));
    }
}
