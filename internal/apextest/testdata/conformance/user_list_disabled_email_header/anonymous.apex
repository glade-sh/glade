List<User> people = new List<User>();
for(Integer i=0; i<2; i++) {
  String alias = 'r4g1' + i;
  people.add(new User(IsActive=false, Alias=alias, Email='probe@example.invalid', EmailEncodingKey='UTF-8', LastName='Glade tester', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='GMT', ProfileId=UserInfo.getProfileId(), Username=alias + '-' + String.valueOf(Crypto.getRandomInteger()) + '@example.invalid'));
}
Database.DMLOptions options = new Database.DMLOptions();
options.EmailHeader.triggerUserEmail = false;
options.EmailHeader.triggerOtherEmail = false;
List<Database.SaveResult> rows = Database.insert(people, options);
System.debug( 'GLADE_R4G1|' + JSON.serialize(new List<Object>{rows.size(), rows[0].isSuccess(), rows[0].getId() == people[0].Id && people[0].Id != null, rows[1].isSuccess(), rows[1].getId() == people[1].Id && people[1].Id != null}));
