List<User> actors = new List<User>();
for(String role : new List<String>{'Incoming'}) {
    actors.add(new User(Alias=role.left(8), Email='probe@example.invalid', EmailEncodingKey='UTF-8',
        LastName='Transfer Probe '+role, LanguageLocaleKey='en_US', LocaleSidKey='en_US',
        ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='America/Los_Angeles',
        Username=role+'.'+UserInfo.getOrganizationId()+'.'+DateTime.now().getTime()+'@example.invalid'));
}
insert actors;
