public class RtMix49 {
  public static Boolean avail() {
    return Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').isAvailable();
  }
  public static String nort() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='mix49', RegulatoryAuthCategory='License'); insert t;
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      return 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
  public static String nullrt() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='null49', RegulatoryAuthCategory='License'); insert t;
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=null, Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      String f;
      try { f = '[' + Database.query('SELECT RtDev__c FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'')[0].get('RtDev__c') + ']'; } catch (Exception fe) { f = 'EXC:' + fe.getMessage(); }
      return 'rtIsNull=' + ([SELECT RecordTypeId FROM BusinessLicenseApplication WHERE Id=:b.Id].RecordTypeId == null) + '|formula=' + f;
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
}
