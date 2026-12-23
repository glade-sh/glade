@IsTest private class TieProbeLocaleTest {
    static User person(String locale, String tagText) {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        String key = tagText + String.valueOf(Crypto.getRandomInteger()).replace('-', 'n');
        User u = new User(ProfileId = p.Id, LastName = 'Probe ' + tagText, Alias = 'tp' + tagText.left(4),
            Email = key + '@example.invalid', Username = key + '@example.invalid', LocaleSidKey = locale,
            LanguageLocaleKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles', EmailEncodingKey = 'UTF-8');
        insert u;
        return u;
    }
    @IsTest static void englishOtherLocale() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        String out;
        System.runAs(person('en_GB', 'gb')) { out = TieProbeReader.both(ids); }
        TieProbeKit.check('englishOtherLocale', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', out);
    }
    @IsTest static void standardUserUs() {
        Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(12));
        String out;
        System.runAs(person('en_US', 'us')) { out = TieProbeReader.both(ids); }
        TieProbeKit.check('standardUserUs', 'asc=Q#12|Q#4|q#7|r#1|r#9|R#6|s#3|S#8|s#11|Ss#10|Ss#2|sS#5 desc=Ss#10|Ss#2|sS#5|S#8|s#3|s#11|r#9|R#6|r#1|Q#12|Q#4|q#7', out);
    }
}
