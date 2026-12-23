@IsTest private class CaseTieMatrixTest {
    static final String B = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY ';
    static String both(Set<Id> ids, String field) {
        return 'asc=' + CaseTieKit.run(B + field, ids) + ' desc=' + CaseTieKit.run(B + field + ' DESC', ids);
    }
    @IsTest static void size8() { System.assert(false, 'size8 ' + both(CaseTieKit.accounts(CaseTieKit.names(8), 'Name'), 'Name')); }
    @IsTest static void size12() { System.assert(false, 'size12 ' + both(CaseTieKit.accounts(CaseTieKit.names(12), 'Name'), 'Name')); }
    @IsTest static void size41() { System.assert(false, 'size41 ' + both(CaseTieKit.accounts(CaseTieKit.names(41), 'Name'), 'Name')); }
    @IsTest static void size60() { System.assert(false, 'size60 ' + both(CaseTieKit.accounts(CaseTieKit.names(60), 'Name'), 'Name')); }
    @IsTest static void windows() {
        Set<Id> ids = CaseTieKit.accounts(new List<String>{'b','B','a','A','SERVICE','Service','service'}, 'Name');
        Set<Id> twelve = new Set<Id>();
        String out = 'l2o1=' + CaseTieKit.run(B + 'Name LIMIT 2 OFFSET 1', ids)
            + ' l2o1d=' + CaseTieKit.run(B + 'Name DESC LIMIT 2 OFFSET 1', ids)
            + ' l4=' + CaseTieKit.run(B + 'Name LIMIT 4', ids)
            + ' l4d=' + CaseTieKit.run(B + 'Name DESC LIMIT 4', ids)
            + ' l1=' + CaseTieKit.run(B + 'Name LIMIT 1', ids)
            + ' l1d=' + CaseTieKit.run(B + 'Name DESC LIMIT 1', ids)
            + ' o2=' + CaseTieKit.run(B + 'Name LIMIT 100 OFFSET 2', ids);
        System.assert(false, 'windows ' + out);
    }
    @IsTest static void windows12() {
        Set<Id> ids = CaseTieKit.accounts(CaseTieKit.names(12), 'Name');
        System.assert(false, 'windows12 l3o2=' + CaseTieKit.run(B + 'Name LIMIT 3 OFFSET 2', ids) + ' l5=' + CaseTieKit.run(B + 'Name LIMIT 5', ids) + ' l5d=' + CaseTieKit.run(B + 'Name DESC LIMIT 5', ids));
    }
    @IsTest static void otherTextField() { System.assert(false, 'otherTextField ' + both(CaseTieKit.accounts(CaseTieKit.names(12), 'BillingCity'), 'BillingCity')); }
    @IsTest static void nullsMixed() {
        List<String> n = CaseTieKit.names(12); n[1] = null; n[6] = null; n[9] = null;
        Set<Id> ids = CaseTieKit.accounts(n, 'BillingCity');
        System.assert(false, 'nullsMixed ' + both(ids, 'BillingCity') + ' ascNF=' + CaseTieKit.run(B + 'BillingCity NULLS FIRST', ids) + ' descNL=' + CaseTieKit.run(B + 'BillingCity DESC NULLS LAST', ids));
    }
    @IsTest static void customField() {
        List<String> n = CaseTieKit.names(12);
        List<CaseTie__c> rows = new List<CaseTie__c>();
        for (Integer i = 0; i < n.size(); i++) rows.add(new CaseTie__c(Name = 'c' + i, Label__c = n[i]));
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) CaseTieKit.tag.put(rows[i].Id, n[i] + '#' + (i + 1));
        Set<Id> ids = new Map<Id, CaseTie__c>(rows).keySet();
        System.assert(false, 'customField asc=' + CaseTieKit.run('SELECT Id FROM CaseTie__c WHERE Id IN :ids ORDER BY Label__c', ids) + ' desc=' + CaseTieKit.run('SELECT Id FROM CaseTie__c WHERE Id IN :ids ORDER BY Label__c DESC', ids));
    }
    @IsTest static void noWhere() {
        CaseTieKit.accounts(CaseTieKit.names(12), 'Name');
        List<String> r = new List<String>();
        for (Account a : [SELECT Id FROM Account ORDER BY Name]) r.add(CaseTieKit.tag.get(a.Id));
        List<String> d = new List<String>();
        for (Account a : [SELECT Id FROM Account ORDER BY Name DESC]) d.add(CaseTieKit.tag.get(a.Id));
        System.assert(false, 'noWhere asc=' + String.join(r, '|') + ' desc=' + String.join(d, '|'));
    }
    @IsTest static void withSharing() { System.assert(false, 'withSharing asc=' + CaseTieShared.go(CaseTieKit.accounts(CaseTieKit.names(12), 'Name'))); }
    @IsTest static void withoutSharing() { System.assert(false, 'withoutSharing asc=' + CaseTieWithout.go(CaseTieKit.accounts(CaseTieKit.names(12), 'Name'))); }
    @IsTest static void runAsSelf() {
        Set<Id> ids = CaseTieKit.accounts(CaseTieKit.names(12), 'Name');
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) { out = CaseTieShared.go(ids); }
        System.assert(false, 'runAsSelf asc=' + out);
    }
    @IsTest static void relay50() { System.assert(false, 'relay50 asc=' + CaseTieRelay50.go(CaseTieKit.accounts(CaseTieKit.names(12), 'Name'))); }
    @IsTest static void triggerOrigin() {
        CaseTieTriggerState.ids = CaseTieKit.accounts(CaseTieKit.names(12), 'Name');
        insert new Contact(LastName = 'Tie origin');
        System.assert(false, 'triggerOrigin asc=' + CaseTieTriggerState.seen);
    }
}
