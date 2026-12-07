trigger G5UserTriggerVersion on Account (before insert) {
    for (Account account : Trigger.new) {
        if (account.Name != 'Citrine trigger Version') {
            continue;
        }
        User row = new User(Alias='citrine', LastName='Citrine trigger Version',
            Email='citrine@example.invalid', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US',
            LocaleSidKey='en_US', TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
            Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        Database.SaveResult result = Database.insert(new List<User>{row}, options)[0];
        if (!result.isSuccess()) {
            account.addError('G5USER|' + result.getErrors()[0].getStatusCode());
        }
    }
}
