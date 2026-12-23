@IsTest
private class HeapEdgeTest {
    @IsTest static void listAdd() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(i)); }
    }
    @IsTest static void listAddMid() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 2000; i++) { l.add(HeapHolder.mid(i)); }
    }
    @IsTest static void mapPut() {
        Map<Integer, String> m = new Map<Integer, String>();
        for (Integer i = 0; i < 200; i++) { m.put(i, HeapHolder.big(i)); }
    }
    @IsTest static void mapPutStringKey() {
        Map<String, String> m = new Map<String, String>();
        for (Integer i = 0; i < 200; i++) { m.put('key' + i, HeapHolder.big(i)); }
    }
    @IsTest static void mapOverwrite() {
        Map<Integer, String> m = new Map<Integer, String>();
        for (Integer i = 0; i < 400; i++) { m.put(Math.mod(i, 3), HeapHolder.big(i)); }
        for (Integer i = 0; i < 200; i++) { m.put(i, HeapHolder.big(i)); }
    }
    @IsTest static void setAdd() {
        Set<String> s = new Set<String>();
        for (Integer i = 0; i < 200; i++) { s.add(HeapHolder.big(i)); }
    }
    @IsTest static void stringDouble() {
        String s = 'x'.repeat(100000);
        for (Integer i = 0; i < 20; i++) { s = s + s; }
    }
    @IsTest static void stringAppend() {
        String s = '';
        for (Integer i = 0; i < 200; i++) { s += HeapHolder.big(i); }
    }
    @IsTest static void objectField() {
        List<HeapHolder> hs = new List<HeapHolder>();
        for (Integer i = 0; i < 200; i++) { HeapHolder h = new HeapHolder(); hs.add(h); h.text = HeapHolder.big(i); }
    }
    @IsTest static void objectFieldAppend() {
        HeapHolder h = new HeapHolder('');
        for (Integer i = 0; i < 200; i++) { h.text += HeapHolder.big(i); }
    }
    @IsTest static void objectCtor() {
        List<HeapHolder> hs = new List<HeapHolder>();
        for (Integer i = 0; i < 200; i++) { hs.add(new HeapHolder(HeapHolder.big(i))); }
    }
    @IsTest static void objectMethod() {
        HeapHolder h = new HeapHolder();
        for (Integer i = 0; i < 200; i++) { h.push(HeapHolder.big(i)); }
    }
    @IsTest static void objectMapMethod() {
        HeapHolder h = new HeapHolder();
        for (Integer i = 0; i < 200; i++) { h.keep('k' + i, HeapHolder.big(i)); }
    }
    @IsTest static void objectNested() {
        HeapHolder root = new HeapHolder();
        HeapHolder cur = root;
        for (Integer i = 0; i < 200; i++) { cur.child = new HeapHolder(HeapHolder.big(i)); cur = cur.child; }
    }
    @IsTest static void nestedPath() {
        HeapHolder root = new HeapHolder();
        root.child = new HeapHolder();
        root.child.child = new HeapHolder();
        for (Integer i = 0; i < 200; i++) { root.child.child.items.add(HeapHolder.big(i)); }
    }
    @IsTest static void helperGrow() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 200; i++) { HeapHolder.grow(l, i); }
    }
    @IsTest static void addAllFresh() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 50; i++) { l.addAll(HeapHolder.fresh(7, i)); }
    }
    @IsTest static void addAllSet() {
        Set<String> s = new Set<String>();
        for (Integer i = 0; i < 50; i++) { s.addAll(HeapHolder.fresh(7, i)); }
    }
    @IsTest static void putAll() {
        Map<String, String> m = new Map<String, String>();
        for (Integer i = 0; i < 50; i++) {
            Map<String, String> part = new Map<String, String>();
            for (Integer j = 0; j < 7; j++) { part.put('k' + i + '_' + j, HeapHolder.big(i * 100 + j)); }
            m.putAll(part);
        }
    }
    @IsTest static void listOfLists() {
        List<List<String>> outerList = new List<List<String>>();
        for (Integer i = 0; i < 50; i++) {
            List<String> innerList = new List<String>();
            outerList.add(innerList);
            for (Integer j = 0; j < 7; j++) { innerList.add(HeapHolder.big(i * 100 + j)); }
        }
    }
    @IsTest static void listSet() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 200; i++) { l.add('s'); }
        for (Integer i = 0; i < 200; i++) { l.set(i, HeapHolder.big(i)); }
    }
    @IsTest static void listIndexAssign() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 200; i++) { l.add('s'); }
        for (Integer i = 0; i < 200; i++) { l[i] = HeapHolder.big(i); }
    }
    @IsTest static void listIndexAppend() {
        List<String> l = new List<String>{ '' , '' };
        for (Integer i = 0; i < 200; i++) { l[Math.mod(i, 2)] += HeapHolder.big(i); }
    }
    @IsTest static void staticList() {
        for (Integer i = 0; i < 200; i++) { HeapHolder.cache.add(HeapHolder.big(i)); }
    }
    @IsTest static void staticString() {
        HeapHolder.bigText = '';
        for (Integer i = 0; i < 200; i++) { HeapHolder.bigText += HeapHolder.big(i); }
    }
    @IsTest static void staticRegistry() {
        for (Integer i = 0; i < 200; i++) { HeapHolder.registry.put(i, new HeapHolder(HeapHolder.big(i))); }
    }
    @IsTest static void staticReassign() {
        for (Integer i = 0; i < 60; i++) { HeapHolder.cache = HeapHolder.fresh(3, i); }
        for (Integer i = 0; i < 60; i++) { List<String> more = HeapHolder.fresh(3, 1000 + i); HeapHolder.cache.addAll(more); }
    }
    @IsTest static void sobjectField() {
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 200; i++) { accts.add(new Account(Name = 'A' + i)); }
        for (Integer i = 0; i < 200; i++) { accts[i].Description = HeapHolder.big(i); }
    }
    @IsTest static void sobjectForEach() {
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 200; i++) { accts.add(new Account(Name = 'A' + i)); }
        Integer n = 0;
        for (Account a : accts) { a.Description = HeapHolder.big(n); n++; }
    }
    @IsTest static void sobjectPut() {
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 200; i++) { Account a = new Account(Name = 'A' + i); accts.add(a); a.put('Description', HeapHolder.big(i)); }
    }
    @IsTest static void sobjectCtor() {
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 200; i++) { accts.add(new Account(Name = 'A' + i, Description = HeapHolder.big(i))); }
    }
    @IsTest static void sobjectParent() {
        List<Contact> cs = new List<Contact>();
        for (Integer i = 0; i < 200; i++) { Contact c = new Contact(LastName = 'L' + i); c.Account = new Account(Name = 'P', Description = HeapHolder.big(i)); cs.add(c); }
    }
    @IsTest static void queryThenGrow() {
        List<Account> seed = new List<Account>();
        for (Integer i = 0; i < 50; i++) { seed.add(new Account(Name = 'Q' + i)); }
        insert seed;
        List<Account> got = [SELECT Id, Name, Description FROM Account];
        Integer n = 0;
        for (Integer r = 0; r < 4; r++) { for (Account a : got) { a.Description = (a.Description == null ? '' : a.Description) + HeapHolder.big(n); n++; } }
    }
    @IsTest static void queryMap() {
        List<Account> seed = new List<Account>();
        for (Integer i = 0; i < 50; i++) { seed.add(new Account(Name = 'Q' + i)); }
        insert seed;
        Map<Id, Account> byId = new Map<Id, Account>([SELECT Id, Name, Description FROM Account]);
        Integer n = 0;
        for (Integer r = 0; r < 4; r++) { for (Id k : byId.keySet()) { Account a = byId.get(k); a.Description = HeapHolder.big(n); n++; a.Name = a.Name + HeapHolder.mid(n); } }
        for (Integer r = 0; r < 4; r++) { for (Account a : byId.values()) { a.Description += HeapHolder.big(n); n++; } }
    }
    @IsTest static void keySetView() {
        Map<String, String> m = new Map<String, String>();
        Set<String> keys = m.keySet();
        for (Integer i = 0; i < 80; i++) { m.put(HeapHolder.big(i), 'v'); }
        System.assertEquals(80, keys.size());
    }
    @IsTest static void valuesCopy() {
        Map<Integer, List<String>> m = new Map<Integer, List<String>>();
        for (Integer i = 0; i < 10; i++) { m.put(i, new List<String>()); }
        Integer n = 0;
        for (Integer r = 0; r < 30; r++) { for (List<String> v : m.values()) { v.add(HeapHolder.big(n)); n++; } }
    }
    @IsTest static void mapGetAdd() {
        Map<Integer, List<String>> m = new Map<Integer, List<String>>();
        for (Integer i = 0; i < 300; i++) {
            Integer k = Math.mod(i, 5);
            if (!m.containsKey(k)) { m.put(k, new List<String>()); }
            m.get(k).add(HeapHolder.big(i));
        }
    }
    @IsTest static void splitJoin() {
        String row = 'abcdefghij'.repeat(100);
        List<String> rows = new List<String>();
        for (Integer i = 0; i < 400; i++) { rows.add(row + i); }
        String all = String.join(rows, ',');
        List<List<String>> keep = new List<List<String>>();
        for (Integer i = 0; i < 40; i++) { keep.add((all + i).split(',')); }
    }
    @IsTest static void jsonRoundTrip() {
        Map<String, Object> src = new Map<String, Object>();
        for (Integer i = 0; i < 20; i++) { src.put('k' + i, HeapHolder.big(i)); }
        String text = JSON.serialize(src);
        List<Object> keep = new List<Object>();
        for (Integer i = 0; i < 10; i++) { keep.add(JSON.deserializeUntyped(text)); }
    }
    @IsTest static void jsonTyped() {
        List<HeapHolder> keep = new List<HeapHolder>();
        for (Integer i = 0; i < 200; i++) {
            HeapHolder h = (HeapHolder) JSON.deserialize(JSON.serialize(new HeapHolder(HeapHolder.big(i))), HeapHolder.class);
            keep.add(h);
        }
    }
    @IsTest static void cloneGrow() {
        List<String> base = HeapHolder.fresh(5, 1);
        List<List<String>> keep = new List<List<String>>();
        for (Integer i = 0; i < 60; i++) { List<String> c = base.clone(); c.add(HeapHolder.big(5000 + i)); keep.add(c); }
    }
    @IsTest static void deepCloneGrow() {
        List<Account> base = new List<Account>();
        for (Integer i = 0; i < 5; i++) { base.add(new Account(Name = 'A', Description = HeapHolder.big(i))); }
        List<List<Account>> keep = new List<List<Account>>();
        for (Integer i = 0; i < 60; i++) { List<Account> c = base.deepClone(); c[0].Description = HeapHolder.big(100 + i); keep.add(c); }
    }
    @IsTest static void clearRefill() {
        List<String> l = new List<String>();
        for (Integer r = 0; r < 30; r++) { l.clear(); for (Integer i = 0; i < 10; i++) { l.add(HeapHolder.big(r * 100 + i)); } }
        for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(90000 + i)); }
    }
    @IsTest static void removeRefill() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 2000; i++) { l.add(HeapHolder.big(i)); if (Math.mod(i, 3) != 0) { l.remove(0); } }
    }
    @IsTest static void sortThenGrow() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 30; i++) { l.add(HeapHolder.big(i)); }
        l.sort();
        for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(1000 + i)); }
    }
    @IsTest static void tryCatch() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 200; i++) {
            try { l.add(HeapHolder.big(i)); if (Math.mod(i, 2) == 0) { Integer z = 1 / 0; } } catch (Exception e) { l.add(e.getMessage() + HeapHolder.mid(i)); }
        }
    }
    @IsTest static void ternaryCoalesce() {
        Map<Integer, String> m = new Map<Integer, String>();
        for (Integer i = 0; i < 200; i++) { String v = Math.mod(i, 2) == 0 ? HeapHolder.big(i) : null; m.put(i, v ?? HeapHolder.big(i + 5000)); }
    }
    @IsTest static void whileDo() {
        List<String> l = new List<String>();
        Integer i = 0;
        while (true) { l.add(HeapHolder.big(i)); i++; if (i > 500) { break; } }
    }
    @IsTest static void triggerGrow() {
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 100; i++) { accts.add(new Account(Name = 'T' + i, Description = HeapHolder.mid(i))); }
        insert accts;
        List<String> l = new List<String>();
        for (Integer r = 0; r < 20; r++) { update accts; for (Integer i = 0; i < 5; i++) { l.add(HeapHolder.big(r * 10 + i)); } }
    }
    @IsTest static void startStopTest() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 30; i++) { l.add(HeapHolder.big(i)); }
        Test.startTest();
        for (Integer i = 0; i < 20; i++) { l.add(HeapHolder.big(100 + i)); }
        Test.stopTest();
        for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(1000 + i)); }
    }
    @IsTest static void nearCapPasses() {
        List<String> l = new List<String>();
        for (Integer i = 0; i < 55; i++) { l.add(HeapHolder.big(i)); }
        Integer n = 0;
        for (Integer i = 0; i < 2000; i++) { n += l[Math.mod(i, 55)].length(); }
        System.assert(n > 0);
    }
    @IsTest static void probeFigure() {
        List<String> l = new List<String>();
        Map<String, List<Account>> m = new Map<String, List<Account>>();
        for (Integer i = 0; i < 300; i++) {
            l.add(HeapHolder.mid(i));
            String k = 'k' + Math.mod(i, 7);
            if (!m.containsKey(k)) { m.put(k, new List<Account>()); }
            m.get(k).add(new Account(Name = 'N' + i, Description = HeapHolder.mid(i)));
        }
        HeapHolder.cache.addAll(l);
        System.assertEquals(-1, Limits.getHeapSize(), 'heap figure');
    }
}
