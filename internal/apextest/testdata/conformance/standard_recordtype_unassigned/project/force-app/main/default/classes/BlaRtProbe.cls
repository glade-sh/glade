public class BlaRtProbe {
  public static String bla_rt() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      return 'R5|bla_rt|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { return 'R5|bla_rt|EXC|' + e.getMessage(); }
  }
  public static String bla_nort() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t2', RegulatoryAuthCategory='License'); insert t;
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      return 'R5|bla_nort|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { return 'R5|bla_nort|EXC|' + e.getMessage(); }
  }
}
