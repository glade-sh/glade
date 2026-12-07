@IsTest private class G5UserCombinedVersion {
    private static String runAccess(AccessLevel mode) {
        User row = new User(Alias='citrine', LastName='Citrine', Email='citrine@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
            Username='citrine.' + Crypto.getRandomLong() + '@example.invalid');
        Database.DMLOptions options = new Database.DMLOptions();
        options.EmailHeader.triggerUserEmail = false;
        options.EmailHeader.triggerOtherEmail = false;
        try {
            Database.SaveResult result = Database.insert(new List<User>{row}, options, mode)[0];
            return result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode());
        } catch (Exception problem) {
            return problem.getTypeName();
        }
    }

    @IsTest static void systemMode() {
        System.assert(false, 'G5USER|' + runAccess(AccessLevel.SYSTEM_MODE));
    }

    @IsTest static void userMode() {
        System.assert(false, 'G5USER|' + runAccess(AccessLevel.USER_MODE));
    }
}
