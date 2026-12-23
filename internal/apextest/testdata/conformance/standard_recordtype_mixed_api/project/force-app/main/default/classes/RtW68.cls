public class RtW68 {
  public static String rt() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='w68', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      return 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
  public static String upd() {
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='u68', RegulatoryAuthCategory='License'); insert t;
      BusinessLicenseApplication b = new BusinessLicenseApplication(Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      b.RecordTypeId = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      update b;
      return 'updated';
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
}
