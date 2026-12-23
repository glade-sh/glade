public class AG6sanonSaved {
 public static String run() {
  Id me = UserInfo.getUserId();
  Id pid = UserInfo.getProfileId();
  List<String> z = new List<String>();
  Account acc = new Account(Name='ag6'); insert acc;
  insert new Contact(LastName='ag6', AccountId=acc.Id);
  insert new Opportunity(Name='ag6', AccountId=acc.Id, StageName='Prospecting', CloseDate=Date.today());
  try { List<SObject> r = [SELECT UserPermissionsJigsawProspectingUser FROM User LIMIT 1]; z.add('s_one=' + 'ok:' + r[0].get('UserPermissionsJigsawProspectingUser')); } catch (Exception x) { z.add('s_one=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = [SELECT Id FROM User WHERE UserPermissionsJigsawProspectingUser = false AND Id = :me]; z.add('s_where=' + 'ok' + r.size()); } catch (Exception x) { z.add('s_where=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = [SELECT Id, Name, CreatedBy.FirstName, CreatedBy.UserPermissionsJigsawProspectingUser FROM Opportunity LIMIT 1]; z.add('s_cbN=' + 'ok:' + r[0].getSObject('CreatedBy').get('UserPermissionsJigsawProspectingUser')); } catch (Exception x) { z.add('s_cbN=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = [SELECT Id, Owner.UserPermissionsJigsawProspectingUser FROM Account LIMIT 1]; z.add('s_owner=' + 'ok:' + r[0].getSObject('Owner').get('UserPermissionsJigsawProspectingUser')); } catch (Exception x) { z.add('s_owner=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = [SELECT Id, (SELECT Id, UserPermissionsJigsawProspectingUser FROM Users LIMIT 1) FROM Profile WHERE Id = :pid]; z.add('s_child=' + 'ok' + r.size()); } catch (Exception x) { z.add('s_child=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  return String.join(z, ';');
 }
}
