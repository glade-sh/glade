public class ChildProbe {
 static String ex(Exception e) { return e.getTypeName() + ':' + e.getMessage(); }
 static Account load(Boolean um, Id pid) {
  if (um) {
   return [SELECT Name, Description, (SELECT Name FROM Opportunities), (SELECT Name FROM Kids__r) FROM Account WHERE Id = :pid WITH USER_MODE];
  }
  return [SELECT Name, Description, (SELECT Name FROM Opportunities), (SELECT Name FROM Kids__r) FROM Account WHERE Id = :pid];
 }
 static String upd(SObject s, Boolean userDml) {
  try {
   Database.SaveResult r = userDml ? Database.update(s, AccessLevel.USER_MODE) : Database.update(s, false);
   if (r.isSuccess()) { return 'ok'; }
   return r.getErrors()[0].getStatusCode() + ':' + r.getErrors()[0].getMessage();
  } catch (Exception e) { return 'EX ' + ex(e); }
 }
 public static String run(String mode) {
  List<String> o = new List<String>();
  Boolean um = mode == 'user';
  Account par = new Account(Name = 'Par');
  Account dst = new Account(Name = 'Dst');
  insert new List<Account>{par, dst};
  Opportunity op = new Opportunity(Name = 'Op', StageName = 'Prospecting', CloseDate = Date.today(), AccountId = par.Id);
  insert op;
  Kid__c kd = new Kid__c(Name = 'Kd', Par__c = par.Id);
  insert kd;
  for (Boolean userDml : new List<Boolean>{false, true}) {
   String d = userDml ? 'udml' : 'sdml';
   try {
    Account a = load(um, par.Id);
    Opportunity c = a.Opportunities[0];
    Kid__c k = a.Kids__r[0];
    o.add(d + ' load popAcct=' + c.getPopulatedFieldsAsMap().containsKey('AccountId') + ' popPar=' + k.getPopulatedFieldsAsMap().containsKey('Par__c'));
    update new Opportunity(Id = c.Id, AccountId = dst.Id);
    update new Kid__c(Id = k.Id, Par__c = dst.Id);
    c.Name = 'C' + d;
    k.Name = 'K' + d;
    o.add(d + ' opp ' + upd(c, userDml));
    o.add(d + ' kid ' + upd(k, userDml));
    Opportunity oc = [SELECT Name, AccountId FROM Opportunity WHERE Id = :c.Id];
    Kid__c kc = [SELECT Name, Par__c FROM Kid__c WHERE Id = :k.Id];
    o.add(d + ' oppRB name=' + oc.Name + ' backToPar=' + (oc.AccountId == par.Id) + ' atDst=' + (oc.AccountId == dst.Id) + ' null=' + (oc.AccountId == null));
    o.add(d + ' kidRB name=' + kc.Name + ' backToPar=' + (kc.Par__c == par.Id) + ' atDst=' + (kc.Par__c == dst.Id) + ' null=' + (kc.Par__c == null));
    update new Opportunity(Id = c.Id, AccountId = par.Id, Name = 'Op');
    update new Kid__c(Id = k.Id, Par__c = par.Id, Name = 'Kd');
   } catch (Exception e) { o.add(d + ' child EX ' + ex(e)); }
   try {
    Account a2 = load(um, par.Id);
    update new Account(Id = par.Id, Description = 'ext' + d);
    a2.Name = 'Par' + d;
    o.add(d + ' parent ' + upd(a2, userDml));
    Account pc = [SELECT Name, Description FROM Account WHERE Id = :par.Id];
    o.add(d + ' parentRB name=' + pc.Name + ' desc=' + pc.Description);
    update new Account(Id = par.Id, Name = 'Par', Description = null);
   } catch (Exception e) { o.add(d + ' parent EX ' + ex(e)); }
  }
  return String.join(o, '\n');
 }
 public static User mk(String profileName) {
  Profile p = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1];
  String salt = String.valueOf(Math.abs(Crypto.getRandomInteger()));
  User u = new User(Alias = 'cp' + salt.left(5), Email = 'probe@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Probe', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles', Username = 'synthetic' + salt + '@example.invalid', ProfileId = p.Id);
  insert u;
  return u;
 }
}
