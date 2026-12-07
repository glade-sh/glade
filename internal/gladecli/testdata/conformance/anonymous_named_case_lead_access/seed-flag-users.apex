UserRole shelf = new UserRole(Name='Fir Oracle Shelf');
insert shelf;
for (String suffix : new List<String>{'Dormant','Standard'}) {
    String profileName = 'Standard User';
    List<Profile> profiles = [SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1];
    if (profiles.isEmpty()) continue;
    User person = new User(Alias='firprobe', Email='probe@example.invalid', LastName='FirOracle'+suffix,
        EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
        TimeZoneSidKey='America/Los_Angeles', ProfileId=profiles[0].Id,
        Username='fir-oracle.'+suffix+'.'+DateTime.now().getTime()+'.'+Math.abs(Crypto.getRandomInteger())+'@example.invalid',
        IsActive=suffix!='Dormant');
    insert person;
}
