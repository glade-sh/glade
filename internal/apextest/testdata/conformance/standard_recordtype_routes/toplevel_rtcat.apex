String s;
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
  Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
  BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
  s = 'Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:b.Id].Category;
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|rtcat|' + s);
