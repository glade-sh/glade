String s;
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
  Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
  BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now());
  Database.SaveResult r = Database.insert(b, false);
  s = r.isSuccess() ? 'OK|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:r.getId()].Category
    : 'ERR|' + r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields();
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|dbins_rt|' + s);
