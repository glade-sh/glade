Savepoint checkpoint = Database.setSavepoint();
User row = new User(Alias='citrine', LastName='Citrine', Email='citrine@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
    TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
    Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
Database.DMLOptions options = new Database.DMLOptions();
options.EmailHeader.triggerUserEmail = false;
options.EmailHeader.triggerOtherEmail = false;
String outcome;
try {
    Database.SaveResult result = Database.insert(new List<User>{row}, options)[0];
    outcome = result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode());
} catch (Exception problem) {
    outcome = problem.getTypeName();
}
Database.rollback(checkpoint);
System.debug('G5USER|' + outcome);
