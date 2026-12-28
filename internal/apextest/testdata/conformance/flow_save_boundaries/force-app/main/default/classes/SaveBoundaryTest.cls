@IsTest
private without sharing class SaveBoundaryTest {
    static void probe(String name, Boolean owned) {
        String address = String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        User actor = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            LastName='Reader', Alias='read', Email=address, Username=address, TimeZoneSidKey='GMT',
            LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert actor;


        Account hidden = new Account(Name='candidate');
        Account own = new Account(Name='candidate', OwnerId=actor.Id);
        insert new List<Account>{hidden,own};
        Account chosen = new Account(Id=owned ? own.Id : hidden.Id);
        if (name.contains('Update')) chosen.Description = 'changed';
        Map<String,Object> inputs = new Map<String,Object>{'chosen'=>chosen};
        if (name.endsWith('Many')) inputs.put('chosen',new List<Account>{new Account(Id=own.Id, Description='changed'),chosen});
        String answer = 'done';
        SaveWatch.events = '';
        System.runAs(actor) {
            Integer visible = VisibleRows.countRows();
            Integer statements = Limits.getDmlStatements(), rows = Limits.getDmlRows();
            try {
                Flow.Interview.createInterview(name,inputs).start();
            } catch (Exception ex) {
                answer = ex.getTypeName();
            }
            answer = 'visible ' + visible + ' ' + answer + ' ' + SaveWatch.report(statements,rows);
        }
        for (Account a : [SELECT Id, Description FROM Account WHERE Name='candidate' ORDER BY Id]) {
            answer += (a.Id == hidden.Id ? ' hidden ' : ' own ') + a.Description;
        }
        System.assert(false, 'ROWS\n' + name + owned + ': ' + answer);
    }
    @IsTest static void parcel() { System.assert(false,'ROWS' + SaveWatch.parcel()); }
    @IsTest static void parents() { System.assert(false,'ROWS' + SaveWatch.parents(151,false)); }
    @IsTest static void checkSharedDeleteOnefalse() { probe('SharedDeleteOne',false); }
    @IsTest static void checkSharedUpdateOnefalse() { probe('SharedUpdateOne',false); }
    @IsTest static void checkSystemDeleteOnefalse() { probe('SystemDeleteOne',false); }
    @IsTest static void checkSystemUpdateOnefalse() { probe('SystemUpdateOne',false); }
    @IsTest static void checkUserDeleteOnefalse() { probe('UserDeleteOne',false); }
    @IsTest static void checkUserDeleteOnetrue() { probe('UserDeleteOne',true); }
    @IsTest static void checkUserUpdateOnefalse() { probe('UserUpdateOne',false); }
    @IsTest static void checkUserUpdateOnetrue() { probe('UserUpdateOne',true); }
    @IsTest static void checkUserDeleteManyfalse() { probe('UserDeleteMany',false); }
    @IsTest static void checkUserUpdateManyfalse() { probe('UserUpdateMany',false); }
}
