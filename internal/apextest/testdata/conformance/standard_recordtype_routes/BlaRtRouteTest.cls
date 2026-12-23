@IsTest
private class BlaRtRouteTest {
  @IsTest static void istest_bla_rt() {
    List<String> r5out = new List<String>();
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
  Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
  BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
  r5out.add('R5|bla_rt|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category);
} catch (Exception e) { r5out.add('R5|bla_rt|EXC|' + e.getMessage()); }

    System.assert(false, String.join(r5out, ';'));
  }
  @IsTest static void istest_bla_nort() {
    List<String> r5out = new List<String>();
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t2', RegulatoryAuthCategory='License'); insert t;
  BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
  r5out.add('R5|bla_nort|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category);
} catch (Exception e) { r5out.add('R5|bla_nort|EXC|' + e.getMessage()); }

    System.assert(false, String.join(r5out, ';'));
  }
}
