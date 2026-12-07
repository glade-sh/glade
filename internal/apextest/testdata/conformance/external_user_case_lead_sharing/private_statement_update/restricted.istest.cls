@IsTest public class CLASS {
    @IsTest static void runProbe() {
        User actor = new User(Alias='fircase', Email='probe@example.invalid', LastName='Fir Case Actor',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles', ProfileId=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1].Id,
            Username='fir-case.'+DateTime.now().getTime()+'.'+Math.abs(Crypto.getRandomInteger())+'@example.invalid');
        insert actor;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            Case owned = new Case(Subject='Fir owned', OwnerId=actor.Id);
            Case hidden = new Case(Subject='Fir hidden');
            insert new List<Case>{owned, hidden};
            System.runAs(actor) {
                String result;
                try {
                    update as user new Case(Id=hidden.Id,Subject='Fir hidden edited');
                    result='ok';
                } catch (DmlException e) {
                    result=String.valueOf(e.getDmlStatusCode(0));
                }
                System.assert(false, 'ORACLE object='+Case.SObjectType.getDescribe().isUpdateable()
                    +' field='+Case.Subject.getDescribe().isUpdateable()+' dml='+result);
            }
        }
    }
}
