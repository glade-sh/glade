@IsTest private class AG6schildrelTest {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id pid = UserInfo.getProfileId();
  List<String> z = new List<String>();
  Account acc = new Account(Name='ag6'); insert acc;
  insert new Contact(LastName='ag6', AccountId=acc.Id);
  insert new Opportunity(Name='ag6', AccountId=acc.Id, StageName='Prospecting', CloseDate=Date.today());
  try { List<SObject> r = [SELECT Id, (SELECT Id, CreatedBy.UserPermissionsJigsawProspectingUser FROM Contacts) FROM Account LIMIT 1]; z.add('s_childrel=' + 'ok' + r.size()); } catch (Exception x) { z.add('s_childrel=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
