@IsTest
private without sharing class ModeTest {
    static void probe(String name) {
        String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            LastName='Reader', Alias='read', Email=address, Username=address, TimeZoneSidKey='GMT',
            LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert actor;
        Account hidden = new Account(Name='Match', Phone='12345');
        Account own = new Account(Name='Match', OwnerId=actor.Id);
        insert new List<Account>{hidden,own};
        String answer;
        System.runAs(actor) {
            answer = ModeProbe.start(name);
        }
        answer += ' hidden ' + [SELECT count() FROM Account WHERE Id=:hidden.Id] +
            ' own ' + [SELECT count() FROM Account WHERE Id=:own.Id];
        System.assert(false, 'ROWS\n' + name + ': ' + answer);
    }
    @IsTest static void objects() { System.assert(false, 'ROWS' + ParcelProbe.observe()); }
    @IsTest static void direct() { probe('MatchUser'); }
    @IsTest static void inherited() { probe('UserToDefault'); }
    @IsTest static void sharedParent() { probe('SharedToDefault'); }
    @IsTest static void sharedApex() { probe('SharedCaller'); }
    @IsTest static void defaultParent() { probe('DefaultToUser'); }
    @IsTest static void systemParent() { probe('SystemToUser'); }
    @IsTest static void explicitSharing() { probe('UserToShared'); }
    @IsTest static void explicitSystem() { probe('UserToSystem'); }
    @IsTest static void explicitShared() { probe('SystemToShared'); }
    @IsTest static void fromRecord() { probe('RecordToUser'); }
    @IsTest static void fromRecordShared() { probe('RecordToShared'); }
    @IsTest static void fromRecordDefault() { probe('RecordToDefault'); }
    @IsTest static void fromScreen() { probe('ScreenToUser'); }
    @IsTest static void refusal() { ModeProbe.reject = true; probe('DefaultToUser'); }
}
