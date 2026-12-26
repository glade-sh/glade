@IsTest
public class RfMore {
    static List<String> r = new List<String>();
    static PermissionSet ps;
    static User me = new User(Id = UserInfo.getUserId());
    static User actor(String profile) {
        User u = new User(Username = 'probe.' + System.now().getTime() + '@example.invalid', Alias = 'probe', Email = 'probe@example.invalid', LastName = 'Probe', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        ps = new PermissionSet(Name = 'ProbeGrant', Label = 'Probe Grant');
        insert ps;
        return u;
    }
    static ObjectPermissions op(String name) {
        return new ObjectPermissions(ParentId = ps.Id, SObjectType = name, PermissionsRead = true);
    }
    static FieldPermissions fp(String name, String field) {
        return new FieldPermissions(ParentId = ps.Id, SObjectType = name, Field = name + '.' + field, PermissionsRead = true);
    }
    static void token(String at) {
        r.add(at + ' object: ' + ProbeItem__c.SObjectType.getDescribe().isAccessible());
    }
    static void fields(String at) {
        r.add(at + ': extra ' + ProbeItem__c.Extra__c.getDescribe().isAccessible() + ' other ' + ProbeItem__c.Other__c.getDescribe().isAccessible() + ' industry ' + Account.Industry.getDescribe().isAccessible());
    }
    static void done() {
        System.assert(false, 'ROWS\n' + String.join(r, '\n'));
    }
    public static void changed(String what, Boolean first) {
        User u = actor('Minimum Access - Salesforce');
        Id admin = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1].Id;
        PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps.Id);
        if (what != 'promote') {
            insert op('ProbeItem__c');
            insert op('Account');
            insert new List<FieldPermissions>{ fp('ProbeItem__c', 'Extra__c'), fp('ProbeItem__c', 'Other__c'), fp('Account', 'Industry') };
        }
        if (what == 'unassign') {
            insert a;
        }
        System.runAs(u) {
            if (first) {
                fields('before');
            }
            System.runAs(me) {
                if (what == 'assign') {
                    insert a;
                } else if (what == 'unassign') {
                    delete a;
                } else {
                    update new User(Id = u.Id, ProfileId = admin);
                }
            }
            fields('same');
            System.runAs(u) {
                fields('nested');
            }
            fields('back');
        }
        System.runAs(u) {
            fields('next');
        }
        done();
    }
    // gone: the rights are there from the start and are deleted, else they are new
    public static void later(String seen, Boolean gone) {
        User u = actor('Minimum Access - Salesforce');
        insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps.Id);
        if (seen != 'objectGrant') {
            insert op('ProbeItem__c');
        }
        List<FieldPermissions> rights = new List<FieldPermissions>{ fp('ProbeItem__c', 'Extra__c'), fp('ProbeItem__c', 'Other__c') };
        if (gone) {
            insert rights;
        }
        System.runAs(u) {
            if (seen == 'object' || seen == 'objectGrant') {
                token('before');
            }
            if (seen == 'otherField') {
                r.add('before: other ' + ProbeItem__c.Other__c.getDescribe().isAccessible());
            }
            if (seen == 'fields') {
                fields('before');
            }
            if (seen == 'fieldMap') {
                r.add('before: map ' + ProbeItem__c.SObjectType.getDescribe().fields.getMap().get('other__c').getDescribe().isAccessible());
            }
            System.runAs(me) {
                if (seen == 'objectGrant') {
                    insert op('ProbeItem__c');
                }
                if (gone) {
                    delete rights;
                } else {
                    insert rights;
                }
            }
            fields('same');
            token('same');
            System.runAs(u) {
                fields('nested');
                token('nested');
            }
            fields('back');
            token('back');
        }
        System.runAs(u) {
            fields('next');
            token('next');
        }
        done();
    }
}
