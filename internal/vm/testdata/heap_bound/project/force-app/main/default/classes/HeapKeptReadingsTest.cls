@IsTest
private class HeapKeptReadingsTest {
    // Every method changes something a reading may have kept a size for, reads
    // the heap before and after, and reports all its readings.
    private static List<Integer> readings = new List<Integer>();
    private static Map<String, Map<String, Schema.SObjectField>> fieldMaps = new Map<String, Map<String, Schema.SObjectField>>();
    private static Map<String, Schema.SObjectType> types;
    private static Map<String, Object> mixed = new Map<String, Object>();
    private static List<Object> held = new List<Object>();

    private static void read() { readings.add(Limits.getHeapSize()); }
    private static void report() { System.assert(false, 'readings ' + readings); }

    @IsTest static void fieldMapsHeld() {
        read(); read();
        fieldMaps.put('account', Schema.SObjectType.Account.fields.getMap());
        read(); read();
        fieldMaps.put('contact', Contact.SObjectType.getDescribe().fields.getMap());
        fieldMaps.put('again', Schema.SObjectType.Account.fields.getMap());
        read(); read();
        Map<String, Schema.SObjectField> alias = fieldMaps.get('account');
        read();
        fieldMaps.remove('account');
        read();
        alias = null;
        read();
        report();
    }
    @IsTest static void fieldMapCopies() {
        Map<String, Schema.SObjectField> all = Schema.SObjectType.Account.fields.getMap();
        read();
        Map<String, Schema.SObjectField> copy = all.clone();
        read();
        copy.put('zz' + copy.size(), Account.Name);
        read();
        Map<String, Schema.SObjectField> other = new Map<String, Schema.SObjectField>(all);
        read();
        other.remove('name');
        read();
        held.add(all.keySet());
        read();
        held.add(all.values());
        read(); read();
        report();
    }
    @IsTest static void fieldMapWritten() {
        Map<String, Schema.SObjectField> all = Schema.SObjectType.Account.fields.getMap();
        Map<String, Schema.SObjectField> second = Schema.SObjectType.Account.fields.getMap();
        Map<String, Schema.SObjectField> third = Schema.SObjectType.Account.fields.getMap();
        read();
        all.keySet().remove('name');
        read();
        held.add(second);
        read();
        second.keySet().clear();
        read();
        third.clear();
        read();
        held.add(Schema.SObjectType.Account.fields.getMap());
        read(); read();
        report();
    }
    @IsTest static void fieldMapsUnderOtherRights() {
        fieldMaps.put('before', Schema.SObjectType.Account.fields.getMap());
        read();
        User other = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()];
        System.runAs(other) {
            read();
            fieldMaps.put('during', Schema.SObjectType.Account.fields.getMap());
            read();
        }
        read();
        report();
    }
    @IsTest static void globalDescribe() {
        types = Schema.getGlobalDescribe();
        read(); read();
        Map<String, Schema.SObjectType> some = new Map<String, Schema.SObjectType>();
        for (String name : new List<String>{ 'contact', 'account', 'user', 'lead' }) { some.put(name, types.get(name)); read(); }
        held.add(some);
        types = null;
        read();
        report();
    }
    @IsTest static void describeResults() {
        Map<String, Schema.DescribeFieldResult> results = new Map<String, Schema.DescribeFieldResult>();
        for (String name : new List<String>{ 'website', 'name', 'phone', 'industry' }) {
            results.put(name, Schema.SObjectType.Account.fields.getMap().get(name).getDescribe());
            read();
        }
        Schema.DescribeFieldResult one = results.get('phone');
        Boolean known = one.isAccessible();
        read();
        Schema.DescribeSObjectResult whole = Account.SObjectType.getDescribe();
        mixed.put('b', whole);
        mixed.put('a', Contact.SObjectType.getDescribe());
        read();
        String name = whole.getName();
        read();
        held.add(whole.getName());
        held.add(name);
        read();
        name = null;
        read();
        report();
    }
    @IsTest static void picklists() {
        Map<String, Schema.PicklistEntry> entries = new Map<String, Schema.PicklistEntry>();
        for (Schema.PicklistEntry entry : Account.Industry.getDescribe().getPicklistValues()) { entries.put(entry.getValue(), entry); }
        read();
        for (Schema.PicklistEntry entry : entries.values()) { held.add(entry.getLabel()); }
        read(); read();
        report();
    }
    @IsTest static void recordsChanged() {
        String shared = 'text ' + readings.size();
        Account first = new Account(Name = shared, Phone = '1' + readings.size());
        read();
        List<String> later = new List<String>{ shared, first.Phone };
        read();
        first.Name = 'other ' + readings.size();
        read();
        first.Phone = null;
        read();
        insert first;
        read();
        held.add(first.Id);
        read();
        held.add('' + first.Id);
        read();
        mixed.put('record', first);
        mixed.put('text', later[1]);
        mixed.put('area', Account.SObjectType);
        mixed.put('field', Account.Name.getDescribe());
        read();
        first.put('Website', later[0]);
        read();
        later.clear();
        read();
        report();
    }
    @IsTest static void recordsQueried() {
        Account parent = new Account(Name = 'parent');
        insert parent;
        List<Contact> made = new List<Contact>();
        for (Integer i = 0; i < 4; i++) { made.add(new Contact(LastName = 'c' + i, AccountId = parent.Id)); }
        insert made;
        read();
        Map<Id, Contact> byId = new Map<Id, Contact>([SELECT LastName, Account.Name FROM Contact]);
        read();
        for (Contact row : byId.values()) { row.LastName = row.LastName + '!'; read(); }
        byId.values()[0].Account.Name = 'changed';
        read();
        byId.remove(made[1].Id);
        read();
        held.addAll(byId.values());
        read(); read();
        report();
    }
    @IsTest static void rolledBack() {
        fieldMaps.put('account', Schema.SObjectType.Account.fields.getMap());
        Account kept = new Account(Name = 'kept');
        insert kept;
        read();
        Savepoint before = Database.setSavepoint();
        kept.Name = 'changed';
        update kept;
        fieldMaps.put('contact', Schema.SObjectType.Contact.fields.getMap());
        read();
        Database.rollback(before);
        read();
        insert new Contact(LastName = 'after');
        fieldMaps.put('lead', Schema.SObjectType.Lead.fields.getMap());
        read(); read();
        report();
    }
}
