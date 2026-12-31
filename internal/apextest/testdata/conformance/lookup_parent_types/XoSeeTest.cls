@IsTest(SeeAllData=true)
private class XoSeeTest {
    static String show(String t, SObject r, String rel) { SObject p = r.getSObject(rel); return t + '=' + (p == null ? 'null' : p.getSObjectType() + ' ' + (p.isSet('Name') ? 'name' : '')); }
    @IsTest static void owner() {
        insert new Case(Subject = 's'); insert new XoRec__c(Name = 'r'); List<String> l = new List<String>();
        l.add(show('Case.Owner', [SELECT Owner.Name FROM Case WHERE Subject = 's' LIMIT 1], 'Owner')); l.add(show('XoRec__c.Owner', [SELECT Owner.Name FROM XoRec__c WHERE Name = 'r' LIMIT 1], 'Owner')); l.add(show('CreatedBy', [SELECT CreatedBy.Name FROM XoRec__c WHERE Name = 'r' LIMIT 1], 'CreatedBy'));
        l.add('filter Owner.Name=' + [SELECT COUNT() FROM XoRec__c WHERE Name = 'r' AND Owner.Name = :UserInfo.getName()]); l.add('filter Owner.Type=' + [SELECT COUNT() FROM XoRec__c WHERE Name = 'r' AND Owner.Type = 'User']);
        update new User(Id = UserInfo.getUserId(), Department = 'x'); l.add(show('after an update of the user', [SELECT Owner.Name FROM XoRec__c WHERE Name = 'r' LIMIT 1], 'Owner'));
        System.assert(false, 'OBS ' + String.join(l, ' ; '));
    }
    @IsTest static void license() {
        Integer h = Limits.getHeapSize(); List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet]; Integer n = Limits.getHeapSize(); Integer nul = 0; for (PermissionSet x : p) if (x.License == null) nul++; Integer h2 = Limits.getHeapSize(); List<PermissionSet> q = [SELECT Id FROM PermissionSet]; Integer n2 = Limits.getHeapSize();
        System.assert(false, 'OBS rows=' + p.size() + ' without License=' + nul + ' heap=' + (n - h) + ' Id only=' + (n2 - h2));
    }
}
