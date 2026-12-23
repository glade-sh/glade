@IsTest
public class PtrBodies {
    public static String statements() {
        List<String> out = new List<String>();
        List<SObject> a = PtrKit.loadedRows(2);
        try { insert as user a; out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        List<SObject> b = PtrKit.loadedRows(2);
        try { Database.insert(b, AccessLevel.USER_MODE); out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        List<SObject> c = PtrKit.loadedRows(2);
        try { Database.insert(c); out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        List<SObject> d = PtrKit.loadedRows(2);
        try { Database.insert(d, true); out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        List<ProductTransfer> f = new List<ProductTransfer>();
        for (SObject s : PtrKit.loadedRows(2)) { f.add((ProductTransfer) s); }
        try { upsert f; out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        SObject g = PtrKit.loaded();
        try { insert g; out.add('ok'); } catch (Exception e) { out.add(PtrKit.err(e)); }
        SObject h = PtrKit.loaded();
        try { out.add(PtrKit.saveResults(new List<Database.SaveResult>{Database.insert(h, false)})); } catch (Exception e) { out.add(PtrKit.err(e)); }
        return String.join(out, ';');
    }
    static String put(String field, Object value) {
        try {
            SObject r = PtrKit.loaded();
            r.put(field, value);
            return PtrKit.one(r);
        } catch (Exception e) {
            return PtrKit.err(e);
        }
    }
    public static String explicit() {
        List<String> out = new List<String>();
        out.add(put('ShipmentStatus', null));
        out.add(put('ShipmentStatus', 'Shipped'));
        out.add(put('Product2TransferRecordMode', null));
        out.add(put('Product2TransferRecordMode', 'SendAndReceive'));
        out.add(put('IsProduct2Serialized', null));
        return String.join(out, ';');
    }
    static SObject qty(SObject r) {
        r.put('QuantitySent', 1);
        return r;
    }
    public static String provenance() {
        List<String> out = new List<String>();
        out.add(PtrKit.one(qty(ProductTransfer.SObjectType.newSObject(null, true))));
        out.add(PtrKit.one(qty(Schema.SObjectType.ProductTransfer.getSObjectType().newSObject(null, true))));
        out.add(PtrKit.one(qty(ProductTransfer.SObjectType.newSObject())));
        out.add(PtrKit.one(PtrKit.loaded().clone(false, true)));
        out.add(PtrKit.one((SObject) JSON.deserialize(JSON.serialize(PtrKit.loaded()), ProductTransfer.class)));
        return String.join(out, ';');
    }
    public static String mixedRows() {
        List<String> out = new List<String>();
        out.add(PtrKit.ins(new List<SObject>{new ProductTransfer(QuantitySent = 1), PtrKit.loaded()}));
        out.add(PtrKit.ins(new List<SObject>{PtrKit.loaded(), new ProductTransfer(QuantitySent = 1)}));
        out.add(PtrKit.saveResults(Database.insert(new List<SObject>{new ProductTransfer(QuantitySent = 1), PtrKit.loaded()}, false)));
        out.add(PtrKit.ins(PtrKit.loadedRows(201)));
        return String.join(out, ';');
    }
    public static String runAs() {
        List<String> out = new List<String>();
        User me = new User(Id = UserInfo.getUserId());
        List<SObject> pre = PtrKit.loadedRows(2);
        String a;
        System.runAs(me) { a = PtrKit.ins(pre); }
        out.add(a);
        List<SObject> built;
        System.runAs(me) { built = PtrKit.loadedRows(2); }
        out.add(PtrKit.ins(built));
        String c;
        System.runAs(me) { System.runAs(me) { c = PtrKit.ins(PtrKit.loadedRows(2)); } }
        out.add(c);
        String d;
        System.runAs(me) { Test.startTest(); d = PtrKit.ins(PtrKit.loadedRows(2)); Test.stopTest(); }
        out.add(d);
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator'];
        User other = new User(Alias = 'ptradm', Email = 'ptr@example.invalid', EmailEncodingKey = 'UTF-8',
            LastName = 'Ptr', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', UserName = 'ptr.' + System.now().getTime() + '@example.invalid');
        insert other;
        String e;
        System.runAs(other) { e = PtrKit.ins(PtrKit.loadedRows(2)); }
        out.add(e);
        return String.join(out, ';');
    }
    public static String customField() {
        return PtrKit.ins(PtrKit.loadedRows(2)) + ';' + String.valueOf(PtrKit.loaded().get('ShipmentStatus'));
    }
}
