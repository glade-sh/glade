@IsTest
private class HeapMiscTest {
    static List<Account> kept = new List<Account>();
    static Dom.Document sdoc;
    static Matcher sm;
    static HttpResponse sres;
    static Map<String, Object> smap;

    @IsTest static void rollbackKeepsRecords() {
        Integer n = 0;
        n++;
        Savepoint sp = Database.setSavepoint();
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 20; i++) {
            accts.add(new Account(Name = 'rb' + i, Description = 'x'.repeat(300)));
        }
        n++;
        insert accts;
        kept.addAll(accts);
        n++;
        n++;
        Database.rollback(sp);
        n++;
        n++;
        accts[0].Description = 'd'.repeat(4000);
        n++;
        Database.releaseSavepoint(sp);
        n++;
    }

    @IsTest static void partialInsert() {
        Integer n = 0;
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 10; i++) {
            accts.add(new Account(Name = (Math.mod(i, 2) == 0 ? 'ok' + i : null)));
        }
        n++;
        n++;
        List<Database.SaveResult> res = Database.insert(accts, false);
        n++;
        n++;
        kept.addAll(accts);
        n++;
        try {
            insert new List<Account>{ new Account(Name = 'fine', Description = 'z'.repeat(500)), new Account() };
        } catch (DmlException e) {
            n++;
        }
        n++;
        n++;
    }

    @IsTest static void domDocument() {
        Integer n = 0;
        n++;
        Dom.Document doc = new Dom.Document();
        Dom.XmlNode root = doc.createRootElement('root', null, null);
        n++;
        n++;
        for (Integer i = 0; i < 8; i++) {
            Dom.XmlNode child = root.addChildElement('c' + i, null, null);
            child.addTextNode('t'.repeat(700));
            child.setAttribute('a', 'v'.repeat(300));
            n++;
        }
        n++;
        sdoc = doc;
        n++;
        sdoc.getRootElement().addChildElement('late', null, null).addTextNode('L'.repeat(3000));
        n++;
        n++;
        String xml = doc.toXmlString();
        n++;
        Dom.Document again = new Dom.Document();
        n++;
        again.load(xml);
        n++;
        n++;
    }

    @IsTest static void patternMatcher() {
        Integer n = 0;
        n++;
        Pattern p = Pattern.compile('(a+)(b+)');
        Matcher m = p.matcher('aaabbb'.repeat(600));
        n++;
        n++;
        Integer hits = 0;
        while (m.find()) {
            hits++;
        }
        n++;
        sm = m;
        n++;
        sm.reset('ab'.repeat(2500));
        n++;
        n++;
        sm.find();
        String g = sm.group();
        n++;
        n++;
    }

    @IsTest static void comparatorWrites() {
        Integer n = 0;
        List<String> items = new List<String>();
        for (Integer i = 0; i < 12; i++) {
            items.add('k' + Math.mod(i * 7, 12));
        }
        n++;
        n++;
        HeapMiscSorter s = new HeapMiscSorter();
        n++;
        items.sort(s);
        n++;
        n++;
        items.sort(new HeapMiscSorter());
        n++;
        n++;
    }

    @IsTest static void calloutMock() {
        Integer n = 0;
        n++;
        Test.setMock(HttpCalloutMock.class, new HeapMiscMock(3000));
        n++;
        HttpRequest req = new HttpRequest();
        req.setEndpoint('https://example.invalid/x');
        req.setMethod('POST');
        req.setBody('q'.repeat(2000));
        n++;
        n++;
        HttpResponse res = new Http().send(req);
        n++;
        n++;
        sres = res;
        n++;
        sres.setBody('s'.repeat(5000));
        n++;
        n++;
        String b = res.getBody();
        n++;
    }

    @IsTest static void populatedAndJson() {
        Integer n = 0;
        Account a = new Account(Name = 'pop', Description = 'd'.repeat(1800));
        n++;
        n++;
        Map<String, Object> fields = a.getPopulatedFieldsAsMap();
        n++;
        n++;
        smap = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(fields));
        n++;
        n++;
        smap.put('more', JSON.deserializeUntyped('{"a":["' + 'j'.repeat(2000) + '"]}'));
        n++;
        n++;
        Account b = (Account) JSON.deserialize(JSON.serialize(a), Account.class);
        kept.add(b);
        n++;
        n++;
        String enc = EncodingUtil.base64Encode(Blob.valueOf('e'.repeat(3000)));
        n++;
        String dec = EncodingUtil.base64Decode(enc).toString();
        n++;
        String f = String.format('{0}-{1}', new List<Object>{ enc, dec });
        n++;
        n++;
    }

    @IsTest static void emailAndQueryBinds() {
        Integer n = 0;
        List<Account> accts = new List<Account>();
        for (Integer i = 0; i < 15; i++) {
            accts.add(new Account(Name = 'qb' + i));
        }
        insert accts;
        n++;
        n++;
        Set<Id> ids = new Map<Id, Account>(accts).keySet();
        n++;
        n++;
        List<Account> back = Database.query('SELECT Id, Name FROM Account WHERE Id IN :ids');
        n++;
        n++;
        kept = back;
        n++;
        Messaging.SingleEmailMessage mail = new Messaging.SingleEmailMessage();
        mail.setToAddresses(new List<String>{ 'a@example.invalid' });
        mail.setSubject('s'.repeat(500));
        mail.setPlainTextBody('b'.repeat(4000));
        n++;
        n++;
        List<Messaging.SendEmailResult> sent = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{ mail }, false);
        n++;
        n++;
    }
}
