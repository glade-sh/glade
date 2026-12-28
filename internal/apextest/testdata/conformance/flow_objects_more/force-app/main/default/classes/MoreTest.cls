@IsTest
private without sharing class MoreTest {
    static void probe(String name) {
        String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            LastName='Reader', Alias='read', Email=address, Username=address, TimeZoneSidKey='GMT',
            LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert actor;

        Account hidden = new Account(Name='Match');
        Account own = new Account(Name='Match', OwnerId=actor.Id);
        insert new List<Account>{hidden,own};
        String answer;
        System.runAs(actor) {
            Integer visible = [SELECT count() FROM Account WHERE Name='Match' WITH USER_MODE];
            answer = 'visible ' + visible + ' ' + SaveChecks.start(name,'Match',true);
        }
        answer += ' hidden ' + [SELECT Description FROM Account WHERE Id=:hidden.Id].Description +
            ' own ' + [SELECT Description FROM Account WHERE Id=:own.Id].Description;
        System.assert(false, 'ROWS\n' + name + ': ' + answer);
    }
    @IsTest static void startUserUpdate() { probe('UserUpdate'); }
    @IsTest static void startUserRelay() { probe('UserRelay'); }
    @IsTest static void startSharedRelay() { probe('SharedRelay'); }
    @IsTest static void startSystemRelay() { probe('SystemRelay'); }
    @IsTest static void startTryUpdate() { probe('TryUpdate'); }
    @IsTest static void checkAppendItem() { System.assert(false, 'ROWS' + ParcelChecks.observe('AppendItem')); }
    @IsTest static void checkPrependItem() { System.assert(false, 'ROWS' + ParcelChecks.observe('PrependItem')); }
    @IsTest static void checkDropItem() { System.assert(false, 'ROWS' + ParcelChecks.observe('DropItem')); }
    @IsTest static void checkCopyItems() { System.assert(false, 'ROWS' + ParcelChecks.observe('CopyItems')); }
    @IsTest static void checkKeepItems() { System.assert(false, 'ROWS' + ParcelChecks.observe('KeepItems')); }
    @IsTest static void checkCountBox() { System.assert(false, 'ROWS' + ParcelChecks.observe('CountBox')); }
    @IsTest static void checkWalkBox() { System.assert(false, 'ROWS' + ParcelChecks.observe('WalkBox')); }
    @IsTest static void checkAppendBox() { System.assert(false, 'ROWS' + ParcelChecks.observe('AppendBox')); }
    @IsTest static void checkReplaceBox() { System.assert(false, 'ROWS' + ParcelChecks.observe('ReplaceBox')); }
    @IsTest static void checkReadBox() { System.assert(false, 'ROWS' + ParcelChecks.observe('ReadBox')); }
    @IsTest static void actionCreateRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Create',true,true)); }
    @IsTest static void actionCreateAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Create',true,false)); }
    @IsTest static void directCreateRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Create',false,true)); }
    @IsTest static void directCreateAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Create',false,false)); }
    @IsTest static void actionUpdateRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Update',true,true)); }
    @IsTest static void actionUpdateAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Update',true,false)); }
    @IsTest static void directUpdateRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Update',false,true)); }
    @IsTest static void directUpdateAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Update',false,false)); }
    @IsTest static void actionDeleteRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Delete',true,true)); }
    @IsTest static void actionDeleteAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Delete',true,false)); }
    @IsTest static void directDeleteRefused() { System.assert(false, 'ROWS' + SaveChecks.observe('Delete',false,true)); }
    @IsTest static void directDeleteAllowed() { System.assert(false, 'ROWS' + SaveChecks.observe('Delete',false,false)); }
}
