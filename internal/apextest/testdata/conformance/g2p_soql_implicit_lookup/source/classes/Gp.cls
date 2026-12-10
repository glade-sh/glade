public class Gp {
  static List<String> prefixes;
  public static String mask(String s) {
    if (s == null) return 'null';
    if (prefixes == null) {
      prefixes = new List<String>{'001','003','005','006','00Q','500','00e','0PS','00G','00D','01p','0Mq'};
      for (Schema.SObjectType t : new List<Schema.SObjectType>{Gp_Log__c.SObjectType, Gp_RO__c.SObjectType, Gp_RW__c.SObjectType}) { prefixes.add(t.getDescribe().getKeyPrefix()); }
    }
    for (String p : prefixes) { s = s.replaceAll('\\b' + p + '[A-Za-z0-9]{12}([A-Za-z0-9]{3})?\\b', '[ID]'); }
    return s;
  }
  public static String ex(Exception e) {
    String s = 'EX ' + e.getTypeName() + ': ' + e.getMessage();
    if (e instanceof DmlException) {
      DmlException d = (DmlException) e;
      s += ' | n=' + d.getNumDml();
      if (d.getNumDml() > 0) { s += ' st=' + String.valueOf(d.getDmlType(0)) + ' f=' + String.valueOf(d.getDmlFieldNames(0)); }
    }
    return mask(s);
  }
  static String errs(List<Database.Error> l) { String s = ''; for (Database.Error er : l) { s += ' ' + String.valueOf(er.getStatusCode()) + ':' + er.getMessage() + ':' + String.valueOf(er.getFields()); } return s; }
  public static String sr(List<Database.SaveResult> r) { String s = ''; for (Database.SaveResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static String ur(List<Database.UpsertResult> r) { String s = ''; for (Database.UpsertResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + (x.isCreated() ? ' created' : '') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static String udr(List<Database.UndeleteResult> r) { String s = ''; for (Database.UndeleteResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static String mr(List<Database.MergeResult> r) { String s = ''; for (Database.MergeResult x : r) { s += (x.isSuccess() ? 'ok' : 'FAIL') + errs(x.getErrors()) + ';'; } return mask(s); }
  public static User mk(String profile, List<String> sets, Id roleId) {
    Profile p = [SELECT Id FROM Profile WHERE Name = :profile LIMIT 1];
    String k = String.valueOf(Math.abs(Crypto.getRandomInteger()));
    User u = new User(Alias = 'gp' + k.left(5), Email = 'gp@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Gp', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', UserName = 'gp' + k + '@example.invalid.glade', UserRoleId = roleId);
    System.runAs(new User(Id = UserInfo.getUserId())) {
      insert u;
      for (String n : sets) { insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :n].Id); }
    }
    return u;
  }
  public static void fin(String s) { System.assert(false, 'RESULT => ' + mask(s)); }
}
