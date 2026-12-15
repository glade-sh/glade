@IsTest private class G2UserDelete50 {
    @IsTest static void atomicDelete() {
        User subject = new User(
            Alias='g2del', LastName='Delete fixture', Email='fixture@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles',
            Username='g2del.' + DateTime.now().getTime() + '.' + Crypto.getRandomInteger() + '@example.invalid',
            ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,
            IsActive=false
        );
        insert subject;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            SObject control = new Account(Name='Delete fixture');
            insert control;
            Database.DeleteResult accepted = Database.delete(control, true);
            SObject target = subject;
            String observed;
            try {
                Database.DeleteResult result = Database.delete(target, true);
                observed = 'returned ' + result.isSuccess();
            } catch (Exception e) {
                observed = e.getTypeName() + ' ' + e.getMessage();
            }
            System.assert(false, 'G2DELETE ' + accepted.isSuccess() + ' | ' + observed);
        }
    }
}
