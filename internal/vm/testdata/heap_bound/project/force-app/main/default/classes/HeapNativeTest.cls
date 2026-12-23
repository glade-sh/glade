@IsTest
private class HeapNativeTest {
    @IsTest static void implicitNative() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 80; i++) { h.implicitNative(i); } }
    @IsTest static void explicitNative() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 80; i++) { h.explicitNative(i); } }
    @IsTest static void implicitCollections() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 80; i++) { h.implicitCollections(i); } }
    @IsTest static void explicitCollections() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 40; i++) { h.explicitCollections(i); } }
    @IsTest static void staticsFromInstance() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 80; i++) { h.staticsFromInstance(i); } }
    @IsTest static void staticsFromStatic() { for (Integer i = 0; i < 80; i++) { HeapNativeHolder.staticsFromStatic(i); } }
    @IsTest static void xml() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 60; i++) { h.xml(i); } }
    @IsTest static void controller() { HeapNativeHolder h = new HeapNativeHolder(); for (Integer i = 0; i < 12; i++) { h.controller(i); } }
    @IsTest static void innerClass() { HeapNativeHolder.Nested n = new HeapNativeHolder.Nested(); for (Integer i = 0; i < 80; i++) { n.grow(i); } }
    @IsTest static void inherited() { HeapBase b = new HeapDerived(); for (Integer i = 0; i < 80; i++) { b.note(HeapHolder.mid(i)); } }
    @IsTest static void mixedLocals() {
        HttpRequest r = new HttpRequest();
        Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
        List<Messaging.SingleEmailMessage> mails = new List<Messaging.SingleEmailMessage>();
        Map<String, HttpRequest> reqs = new Map<String, HttpRequest>();
        for (Integer i = 0; i < 80; i++) {
            r.setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 5)));
            m.setSubject(HeapHolder.mid(i));
            mails.add(m);
            mails[0].setPlainTextBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 5)));
            reqs.put('r' + Math.mod(i, 4), new HttpRequest());
            reqs.get('r' + Math.mod(i, 4)).setBody(HeapHolder.mid(i).repeat(1 + Math.mod(i, 6)));
        }
    }
    @IsTest static void jsonFields() {
        HeapNativeHolder h = new HeapNativeHolder();
        for (Integer i = 0; i < 40; i++) {
            h.items.add(HeapHolder.mid(i));
            String s = JSON.serialize(h.items);
            h.groups.put('j' + i, (List<String>) JSON.deserialize(s, List<String>.class));
            Map<String, Object> u = (Map<String, Object>) JSON.deserializeUntyped('{"a":' + s + '}');
            h.lazy.addAll((List<String>) JSON.deserialize(JSON.serialize(u.get('a')), List<String>.class));
        }
    }
}
