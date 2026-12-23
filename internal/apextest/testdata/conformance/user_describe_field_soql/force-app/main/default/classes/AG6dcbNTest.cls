@IsTest private class AG6dcbNTest {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id pid = UserInfo.getProfileId();
  List<String> z = new List<String>();
  Account acc = new Account(Name='ag6'); insert acc;
  insert new Contact(LastName='ag6', AccountId=acc.Id);
  insert new Opportunity(Name='ag6', AccountId=acc.Id, StageName='Prospecting', CloseDate=Date.today());
  try { List<SObject> r = Database.query('SELECT Id, Name, CreatedBy.FirstName, CreatedBy.UserPermissionsJigsawProspectingUser FROM Opportunity LIMIT 1'); z.add('cbN=' + 'ok:' + r[0].getSObject('CreatedBy').get('UserPermissionsJigsawProspectingUser')); } catch (Exception x) { z.add('cbN=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
