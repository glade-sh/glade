@IsTest private class MuTest {
    static List<String> o = new List<String>();
    static String err(Exception e) { return '{' + e.getTypeName() + ': ' + e.getMessage().replace('\n', ' ').left(260) + '}'; }
    static String access(Id parent) { Map<Id, String> n = new Map<Id, String>(); for (String s : new List<String>{ 'MuSet__c', 'MuType__mdt' }) for (EntityDefinition d : [SELECT DurableId, QualifiedApiName FROM EntityDefinition WHERE QualifiedApiName = :s]) try { n.put((Id) d.DurableId, s); } catch (Exception e) { o.add('id ' + err(e)); } List<String> l = new List<String>(); for (SetupEntityAccess a : [SELECT SetupEntityType, SetupEntityId FROM SetupEntityAccess WHERE ParentId = :parent]) l.add(a.SetupEntityType + ' ' + n.get(a.SetupEntityId)); l.sort(); return l.isEmpty() ? 'none' : String.join(l, ', '); }
    static Id grp(String n) { return [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = :n].Id; }
    static void rows(String n) { Id g = grp(n); Test.calculatePermissionSetGroup(g); o.add('status ' + [SELECT Status FROM PermissionSetGroup WHERE Id = :g].Status); for (SObject s : Database.query('SELECT Id FROM PermissionSet WHERE PermissionSetGroupId = :g')) o.add('own set: ' + access(s.Id)); o.add('member: ' + access([SELECT Id FROM PermissionSet WHERE Name = 'MuMember'].Id)); for (SObject m : Database.query('SELECT Id FROM MutingPermissionSet WHERE DeveloperName = \'MuMute\'')) o.add('muting set: ' + access(m.Id)); System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static void asUser(String n) { User u = new User(LastName = 'u', Alias = 'muu', Email = 'u@example.invalid', Username = 'mu' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); insert new MuSet__c(SetupOwnerId = UserInfo.getOrganizationId(), Txt__c = 'org');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; if (n != null) { Id g = grp(n); Test.calculatePermissionSetGroup(g); insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetGroupId = g); } }
        System.runAs(u) { o.add('setting isAccessible ' + MuSet__c.SObjectType.getDescribe().isAccessible() + ', field ' + MuSet__c.Txt__c.getDescribe().isAccessible()); o.add('type isAccessible ' + MuType__mdt.SObjectType.getDescribe().isAccessible() + ', field ' + MuType__mdt.Txt__c.getDescribe().isAccessible());
            for (String q : new List<String>{ 'Id FROM MuSet__c', 'Txt__c FROM MuSet__c', 'Id FROM MuType__mdt', 'Txt__c FROM MuType__mdt' }) for (AccessLevel a : new List<AccessLevel>{ AccessLevel.USER_MODE, AccessLevel.SYSTEM_MODE }) try { o.add(q + (a == AccessLevel.USER_MODE ? ' user mode ' : ' system mode ') + Database.query('SELECT ' + q, a).size()); } catch (Exception e) { o.add(q + (a == AccessLevel.USER_MODE ? ' user mode ' : ' system mode ') + err(e)); }
            try { o.add('getInstance ' + MuSet__c.getInstance().Txt__c); } catch (Exception e) { o.add('getInstance ' + err(e)); } try { o.add('getAll ' + MuType__mdt.getAll().size()); } catch (Exception e) { o.add('getAll ' + err(e)); } }
        System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    @IsTest static void rows_MuOpen() { rows('MuOpen'); }
    @IsTest static void rows_MuShut() { rows('MuShut'); }
    @IsTest static void user_MuOpen() { asUser('MuOpen'); }
    @IsTest static void user_MuShut() { asUser('MuShut'); }
    @IsTest static void user_nobody() { asUser(null); }
}
