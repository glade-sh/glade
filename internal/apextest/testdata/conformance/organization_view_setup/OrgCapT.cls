@IsTest
private class OrgCapT {
    // The bare profile, with at most one permission set. A set that depends on
    // other permissions gets them too, and the row names what it ended with.
    static void probe(String permission) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = 'OrgCapBare' LIMIT 1].Id;
        User actor = new User(Username = 'orgcap' + Crypto.getRandomLong() + '@example.invalid', Alias = 'orgcap',
            Email = 'orgcap@example.invalid', LastName = 'Cap', ProfileId = profileId, TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        List<String> rows = new List<String>();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert actor;
            if (permission != null) {
                rows.add(grant(actor.Id, permission));
            }
        }
        System.runAs(actor) {
            for (String kind : new List<String>{ 'Organization', 'Profile', 'Holiday', 'Asset', 'Contract' }) {
                Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get(kind).getDescribe();
                String row = kind + ' d=' + bit(d.isAccessible()) + bit(d.isCreateable()) + bit(d.isUpdateable()) + bit(d.isDeletable());
                try {
                    row += ' q=' + Database.query('SELECT Id FROM ' + kind + ' WITH USER_MODE LIMIT 1').size();
                } catch (Exception e) {
                    row += ' q=' + e.getTypeName() + '|' + e.getMessage().replace('\n', ' ');
                }
                rows.add(row);
            }
        }
        System.assert(false, 'ORGCAP|' + String.join(rows, ';'));
    }

    static String grant(Id userId, String permission) {
        PermissionSet ps = new PermissionSet(Name = 'OrgCap' + permission, Label = 'OrgCap' + permission);
        List<String> held = new List<String>{ permission };
        ps.put('Permissions' + permission, true);
        String last = '';
        for (Integer i = 0; i < 8; i++) {
            try {
                insert ps;
                insert new PermissionSetAssignment(AssigneeId = userId, PermissionSetId = ps.Id);
                return 'set=' + String.join(held, '+');
            } catch (DmlException e) {
                last = e.getMessage();
                if (!last.contains('depends on permission(s): ')) {
                    break;
                }
                for (String name : last.substringAfter('depends on permission(s): ').substringBefore(': ').split(',')) {
                    try {
                        ps.put('Permissions' + name.trim(), true);
                        held.add(name.trim());
                    } catch (Exception unknown) {
                        last += ' / ' + unknown.getMessage();
                    }
                }
                ps.Id = null;
            }
        }
        return 'set=none: ' + last.replace('\n', ' ');
    }

    static String bit(Boolean value) {
        return value ? '1' : '0';
    }

    @IsTest static void bare() { probe(null); }
    @IsTest static void apiEnabled() { probe('ApiEnabled'); }
    @IsTest static void runReports() { probe('RunReports'); }
    @IsTest static void scheduleReports() { probe('ScheduleReports'); }
    @IsTest static void viewSetup() { probe('ViewSetup'); }
    @IsTest static void viewRoles() { probe('ViewRoles'); }
    @IsTest static void chatterInternalUser() { probe('ChatterInternalUser'); }
    @IsTest static void lightningExperience() { probe('LightningExperienceUser'); }
    @IsTest static void editTask() { probe('EditTask'); }
    @IsTest static void passwordNeverExpires() { probe('PasswordNeverExpires'); }
}
