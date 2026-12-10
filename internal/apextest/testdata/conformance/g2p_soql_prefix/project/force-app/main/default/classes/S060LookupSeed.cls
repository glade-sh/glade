public without sharing class S060LookupSeed {
    public static void connect(Id target) {
        List<Contact> rows=[SELECT Id FROM Contact WHERE AccountId=:target];
        for (Contact c : rows) c.S060Parent__c=target;
        update rows;
    }
}
