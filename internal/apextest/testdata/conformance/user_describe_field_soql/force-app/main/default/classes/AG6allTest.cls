@IsTest private class AG6allTest {
 @IsTest static void run() {
  Id me = UserInfo.getUserId();
  Id pid = UserInfo.getProfileId();
  List<String> z = new List<String>();
  Account acc = new Account(Name='ag6'); insert acc;
  insert new Contact(LastName='ag6', AccountId=acc.Id);
  insert new Opportunity(Name='ag6', AccountId=acc.Id, StageName='Prospecting', CloseDate=Date.today());
  Map<String,Schema.SObjectField> m = Schema.SObjectType.User.fields.getMap();
  List<String> n = new List<String>(); for (Schema.SObjectField t : m.values()) n.add(t.getDescribe().getName()); n.sort();
  z.add('describeSize=' + n.size());
  try { List<SObject> r = Database.query('SELECT ' + String.join(n, ',') + ' FROM User WHERE Id = :me'); z.add('all=ok' + r.size()); } catch (Exception x) { z.add('all=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = Database.query('SELECT Owner.' + String.join(n, ', Owner.') + ' FROM Account LIMIT 1'); z.add('allOwner=ok' + r.size()); } catch (Exception x) { z.add('allOwner=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  try { List<SObject> r = Database.query('SELECT CreatedBy.' + String.join(n, ', CreatedBy.') + ' FROM Opportunity LIMIT 1'); z.add('allCreatedBy=ok' + r.size()); } catch (Exception x) { z.add('allCreatedBy=' + x.getTypeName() + ':' + x.getMessage().replaceAll('\\s+', ' ').right(150)); }
  z.add('names=' + String.join(n, ','));
  System.assert(false, 'OBS|' + String.join(z, ';'));
 }
}
