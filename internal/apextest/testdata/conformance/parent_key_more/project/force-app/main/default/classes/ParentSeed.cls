public class ParentSeed {
    public static void save(SObject row) { insert as system row; }
    public static User child() {
        return new User(LastName='Child', Alias='child', IsActive=false,
            ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='America/Los_Angeles',
            LocaleSidKey='en_US', LanguageLocaleKey='en_US', EmailEncodingKey='UTF-8',
            Email='child@example.invalid', Username='child'+String.valueOf(Crypto.getRandomLong())+'@example.invalid');
    }
}
