String s;
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
  Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
  BusinessLicenseApplication b = new BusinessLicenseApplication(Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
  String pre = 'insertedRtIsNull=' + ([SELECT RecordTypeId FROM BusinessLicenseApplication WHERE Id=:b.Id].RecordTypeId == null);
  try {
    b.RecordTypeId = rt; update b;
    BusinessLicenseApplication q = [SELECT RecordTypeId, Category FROM BusinessLicenseApplication WHERE Id=:b.Id];
    String f; try { f = '[' + Database.query('SELECT RtDev__c FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'')[0].get('RtDev__c') + ']'; } catch (Exception fe) { f = 'EXC:' + fe.getMessage(); }
    s = pre + '|update=OK|rtIsRT=' + (q.RecordTypeId == rt) + '|Category=' + q.Category + '|formula=' + f;
  } catch (Exception e) { s = pre + '|update=EXC|' + e.getMessage(); }
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|update|' + s);
