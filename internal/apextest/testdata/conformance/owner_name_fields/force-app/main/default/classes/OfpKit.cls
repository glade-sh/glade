public without sharing class OfpKit {
    static List<String> l = new List<String>(); static final String TAIL = ' If you are attempting to use a custom field, be sure to append the \'__c\' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.';
    public static final List<String> FIELDS = new List<String>{ 'Alias', 'IsActive', 'Title', 'Email', 'Phone', 'Username', 'NameOrAlias', 'FirstName', 'LastName', 'Name', 'Type', 'MiddleName', 'Suffix', 'UserRoleId', 'ProfileId', 'RecordTypeId', 'Profile.Name', 'Profile.UserLicense.Name', 'UserRole.Name', 'UserRole.DeveloperName', 'RecordType.Name', 'LastViewedDate', 'Department', 'Open__c', 'Secret__c' };
    static User make(String n, String profile, Id role) { return new User(FirstName = 'F' + n, LastName = 'of' + n, Alias = 'of' + n, Title = 't', Phone = '1', Department = 'd', Email = 'of@example.invalid', Username = n + Crypto.getRandomLong() + '@example.invalid', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id, UserRoleId = role, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); }
    // A: the administrator, B: Standard User, C: Minimum Access with OfpMin, D: Minimum Access with OfpLess. E, F, G: C with OfpExtraE (field access to WhoId, WhatId, Account.Phone, Contact.Title), OfpExtraF (View Setup), OfpExtraG (View Roles). The records belong to a user made here.
    public static User ready(String who) {
        User me = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()]; User own; User x;
        System.runAs(me) {
            own = make('own', 'Standard User', [SELECT Id FROM UserRole WHERE DeveloperName = 'OfpRole'].Id); Database.insert(own, AccessLevel.SYSTEM_MODE);
            if (who == 'A') x = me; else { x = make(who, who == 'B' ? 'Standard User' : 'Minimum Access - Salesforce', null); Database.insert(x, AccessLevel.SYSTEM_MODE); Set<String> p = new Set<String>{ who == 'B' ? 'OfpOwn' : who == 'D' ? 'OfpLess' : 'OfpMin', 'OfpExtra' + who }; List<PermissionSetAssignment> pa = new List<PermissionSetAssignment>(); for (PermissionSet z : [SELECT Id FROM PermissionSet WHERE Name IN :p WITH SYSTEM_MODE]) pa.add(new PermissionSetAssignment(AssigneeId = x.Id, PermissionSetId = z.Id)); Database.insert(pa, AccessLevel.SYSTEM_MODE); }
        }
        Account a = new Account(Name = 'a', Phone = '1', Open__c = 'o', Secret__c = 's', OwnerId = own.Id); Database.insert(a, AccessLevel.SYSTEM_MODE); Contact c = new Contact(FirstName = 'f', LastName = 'c', Title = 't', Phone = '1', Email = 'c@example.invalid', Open__c = 'o', Secret__c = 's', AccountId = a.Id, OwnerId = own.Id); Database.insert(c, AccessLevel.SYSTEM_MODE);
        Ofp__c p = new Ofp__c(Name = 'p', Open__c = 'o', Secret__c = 's', OwnerId = own.Id); Database.insert(p, AccessLevel.SYSTEM_MODE); Database.insert(new OfpKid__c(Name = 'k', Par__c = p.Id), AccessLevel.SYSTEM_MODE);
        Database.insert(new Case(Subject = 's', AccountId = a.Id, ContactId = c.Id, OwnerId = own.Id), AccessLevel.SYSTEM_MODE); Database.insert(new Lead(LastName = 'l', Company = 'c', OwnerId = own.Id), AccessLevel.SYSTEM_MODE);
        Id seer = who == 'A' ? own.Id : x.Id; // an activity is private to its owner, so the reader owns one himself
        if (who != 'A') Database.update(new Case(Id = [SELECT Id FROM Case WITH SYSTEM_MODE LIMIT 1].Id, OwnerId = x.Id), AccessLevel.SYSTEM_MODE); // in these orgs a Case is private too
        Database.insert(new Task(Subject = 's', OwnerId = seer, WhoId = c.Id, WhatId = a.Id), AccessLevel.SYSTEM_MODE); Database.insert(new Event(Subject = 's', OwnerId = seer, WhoId = c.Id, WhatId = a.Id, DurationInMinutes = 5, ActivityDateTime = Datetime.now()), AccessLevel.SYSTEM_MODE);
        return x;
    }
    static Map<String, List<String>> said = new Map<String, List<String>>();
    static void note(String what, String answer) { if (!said.containsKey(answer)) said.put(answer, new List<String>()); said.get(answer).add(what); }
    static String value(SObject r, String path) { List<String> p = path.split('\\.'); for (Integer i = 0; i < p.size() - 1; i++) { r = r.getSObject(p[i]); if (r == null) return p[i] + ' null'; } return r.get(p[p.size() - 1]) == null ? 'field null' : 'value'; }
    // mode: '' or ' WITH USER_MODE'. The name of the field is written {F} in an error, the common end of the text <TAIL>.
    public static void ask(String title, String q, String path, String child, String f) {
        String s; try { List<SObject> r = Database.query(q); if (r.isEmpty()) s = 'ok, no rows'; else if (child != null) { List<SObject> k = r[0].getSObjects(child); s = 'ok, ' + (k == null ? 'child list empty' : value(k[0], path)); } else s = 'ok, ' + value(r[0], path); }
        catch (Exception e) { s = '!' + e.getTypeName() + ' ' + e.getMessage().replace(TAIL, '<TAIL>'); for (String z : new List<String>{ '\'' + f + '\'' }) s = s.replace(z, '\'{F}\''); }
        note(title, s);
    }
    public static void root(String who, String mode, String o, String rel) {
        User x = ready(who); Test.startTest(); System.runAs(x) { for (String f : FIELDS) ask(f, 'SELECT ' + rel + '.' + f + ' FROM ' + o + mode + ' LIMIT 1', rel + '.' + f, null, f); } done();
    }
    public static void clauses(String who, String mode) {
        User x = ready(who); Test.startTest();
        System.runAs(x) {
            for (String p : new List<String>{ 'Owner.Alias', 'Owner.Profile.Name', 'Owner.UserRole.Name', 'Owner.Department', 'Owner.Secret__c', 'Who.Title', 'What.Phone', 'What.Secret__c' }) {
                String o = p.startsWith('Owner') ? 'Case' : 'Task'; String f = p.substringAfter('.');
                ask(p + ' WHERE', 'SELECT Id FROM ' + o + ' WHERE ' + p + ' != null' + mode + ' LIMIT 1', 'Id', null, f);
                ask(p + ' ORDER BY', 'SELECT Id FROM ' + o + mode + ' ORDER BY ' + p + ' LIMIT 1', 'Id', null, f);
                ask(p + ' child list', 'SELECT Id, (SELECT ' + p + ' FROM ' + o + 's) FROM Account' + mode + ' LIMIT 1', p, o + 's', f);
            }
        }
        done();
    }
    // Lookups to one object: here user mode must refuse what is not granted.
    public static void controls(String who, String mode) {
        User x = ready(who); Test.startTest();
        System.runAs(x) {
            for (String q : new List<String>{ 'OfpKid__c Par__r.Name', 'OfpKid__c Par__r.Open__c', 'OfpKid__c Par__r.Secret__c', 'OfpKid__c Par__r.Owner.Alias', 'Case Account.Name', 'Case Account.Phone', 'Case Account.Open__c', 'Case Account.Secret__c', 'Case Account.Owner.Alias', 'Case Account.Owner.Department', 'Case Account.Owner.Open__c', 'Case Account.Owner.Secret__c', 'Case Contact.Name', 'Case Contact.Title', 'Case Contact.Open__c', 'Case Contact.Secret__c', 'Case ContactId', 'Case AccountId', 'Case OwnerId', 'Case CreatedBy.Alias', 'Case CreatedBy.Email', 'Case CreatedBy.Department', 'Case CreatedBy.Profile.Name', 'Case CreatedBy.Open__c', 'Case CreatedBy.Secret__c', 'Task WhoId', 'Task WhatId', 'Task Account.Name', 'User Alias', 'User Department', 'User Secret__c' }) {
                String o = q.substringBefore(' '); String p = q.substringAfter(' '); ask(q, 'SELECT ' + p + ' FROM ' + o + (o == 'User' ? ' WHERE Alias = \'ofown\'' : '') + mode + ' LIMIT 1', p, null, p.substringAfterLast('.') == '' ? p : p.substringAfterLast('.'));
            }
            for (String q : new List<String>{ 'WHEN User THEN Alias', 'WHEN User THEN Department', 'WHEN User THEN Open__c', 'WHEN User THEN Secret__c' }) ask('Case TYPEOF Owner ' + q, 'SELECT TYPEOF Owner ' + q + ' END FROM Case' + mode + ' LIMIT 1', 'Owner.' + q.substringAfter('THEN '), null, q.substringAfter('THEN '));
        }
        done();
    }
    public static void inline1(String who) { User x = ready(who); Test.startTest(); System.runAs(x) { for (Integer i = 0; i < 2; i++) { String s; try { s = i == 0 ? OfpInline.plain() : OfpInline.userMode(); } catch (Exception e) { s = '!' + e.getTypeName() + ' ' + e.getMessage().replace(TAIL, '<TAIL>'); } note(i == 0 ? 'inline, no clause' : 'inline WITH USER_MODE', s); } } done(); }
    static void done() { List<String> o = new List<String>(); for (String k : said.keySet()) o.add(k + ' <= ' + String.join(said.get(k), ', ')); String s = String.join(o, '\n'); System.assert(false, 'OBS' + (s.length() > 3800 ? ' CUT' : '') + '\n' + s); }
}
