@IsTest
private class UserActiveProbe {
    private static User prepare(User candidate, Boolean assignFlag) {
        candidate.ProfileId = UserInfo.getProfileId();
        if (assignFlag) {
            candidate.IsActive = true;
        }
        return candidate;
    }

    @IsTest
    static void observe() {
        List<String> rows = new List<String>();
        User blank = new User();
        rows.add('blank.before=' + blank.IsActive);
        User returned = prepare(blank, false);
        rows.add('blank.returned=' + returned.IsActive);
        rows.add('blank.profileMatches=' + (returned.ProfileId == UserInfo.getProfileId()));
        rows.add('blank.missingContact=' + (returned.ContactId == null));

        User active = new User(IsActive = true);
        rows.add('explicit.before=' + active.IsActive);
        rows.add('explicit.returned=' + prepare(active, false).IsActive);

        User assigned = new User(IsActive = false);
        rows.add('assignment.before=' + assigned.IsActive);
        rows.add('assignment.returned=' + prepare(assigned, true).IsActive);

        User insertedUser = new User();
        rows.add('insert.new=' + insertedUser.IsActive);
        insertedUser.ProfileId = UserInfo.getProfileId();
        insertedUser.Alias = 'actprobe';
        insertedUser.LastName = 'Synthetic';
        insertedUser.Username = 'active.' + Datetime.now().getTime() + '@example.invalid';
        insertedUser.Email = insertedUser.Username;
        insertedUser.EmailEncodingKey = 'UTF-8';
        insertedUser.TimeZoneSidKey = 'America/Los_Angeles';
        insertedUser.LocaleSidKey = 'en_US';
        insertedUser.LanguageLocaleKey = 'en_US';
        rows.add('insert.before=' + insertedUser.IsActive);
        insert insertedUser;
        rows.add('insert.after=' + insertedUser.IsActive);
        User stored = [SELECT IsActive FROM User WHERE Id = :insertedUser.Id];
        rows.add('insert.queried=' + stored.IsActive);
        System.debug(String.join(rows, '|'));
        String expected =
            'blank.before=false|blank.returned=false|blank.profileMatches=true|blank.missingContact=true|' +
            'explicit.before=true|explicit.returned=true|' +
            'assignment.before=false|assignment.returned=true|' +
            'insert.new=false|insert.before=false|insert.after=false|insert.queried=true';
        System.assertEquals(expected, String.join(rows, '|'));
    }
}
