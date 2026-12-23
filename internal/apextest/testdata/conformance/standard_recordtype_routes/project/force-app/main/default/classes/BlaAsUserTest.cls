@IsTest
private class BlaAsUserTest {
  @IsTest static void it_asuser_rt() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert as user b;
      s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|asuser_rt|' + s);
  }
  @IsTest static void it_asuser_nort() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert as user b;
      s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|asuser_nort|' + s);
  }
}
