global class AcctDot68 {
    // Dotted and describe access to a packaged field that has a subscriber-local twin.
    global static String dotRead(Account a) { return 'R=' + a.Collide__c; }
    global static String dotReadQual(Account a) { return 'R=' + a.gladens004__Collide__c; }
    global static Account dotWrite(Account a, String v) { a.Collide__c = v; return a; }
    global static Account dotWriteQual(Account a, String v) { a.gladens004__Collide__c = v; return a; }
    global static String queriedRead() {
        Account q = [SELECT Collide__c FROM Account LIMIT 1];
        return 'R=' + q.Collide__c;
    }
    global static String mapKeys() {
        List<String> keys = new List<String>();
        for (String k : Schema.SObjectType.Account.fields.getMap().keySet()) {
            if (k.contains('collide')) { keys.add(k); }
        }
        keys.sort();
        return String.join(keys, ',');
    }
    global static String mapContains(String k) {
        return 'C=' + Schema.SObjectType.Account.fields.getMap().containsKey(k);
    }
    global static String describeInfo(String k) {
        Schema.SObjectField f = Schema.SObjectType.Account.fields.getMap().get(k);
        if (f == null) { return 'NULL'; }
        Schema.DescribeFieldResult d = f.getDescribe();
        return d.getName() + '|' + d.getLabel() + '|' + d.getLocalName();
    }
    global static String tokenInfo() {
        Schema.DescribeFieldResult d = Account.Collide__c.getDescribe();
        return d.getName() + '|' + d.getLabel();
    }
}
