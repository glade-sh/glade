@IsTest
private class BlaDmlTest {
  @IsTest static void it_dbins1_rt() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now()); Database.insert(b);
      s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|dbins1_rt|' + s);
  }
  @IsTest static void it_dbins1_nort() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now()); Database.insert(b);
      s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|dbins1_nort|' + s);
  }
  @IsTest static void it_rtcat() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
      s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|rtcat|' + s);
  }
}
