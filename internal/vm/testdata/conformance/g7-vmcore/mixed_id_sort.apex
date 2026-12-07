User u = new User(
    Alias='g7sort', LastName='Lookup', Email='g7sort@example.invalid',
    EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
    TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(),
    Username='g7sort.' + UserInfo.getOrganizationId() + '@example.invalid'
);
System.runAs(new User(Id=UserInfo.getUserId())) {
    insert as system u;
}
List<Id> ids = new List<Id>{UserInfo.getUserId()};
ids.add(u.Id);
List<String> expected = new List<String>{String.valueOf(ids[1]), String.valueOf(ids[0])};
expected.sort();
ids.sort();
System.assertEquals(expected[0], String.valueOf(ids[0]));
System.assertEquals(expected[1], String.valueOf(ids[1]));
String observation = 'created';
