String s;
try {
  RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
  Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
  BusinessLicenseApplication b = new BusinessLicenseApplication(Category='License', LicenseTypeId=t.Id, AppliedDate=DateTime.now()); insert b;
  BusinessLicenseApplication q = [SELECT RecordTypeId, RecordType.DeveloperName FROM BusinessLicenseApplication WHERE Id=:b.Id];
  String f; try { f = '[' + Database.query('SELECT RtDev__c FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'')[0].get('RtDev__c') + ']'; } catch (Exception fe) { f = 'EXC:' + fe.getMessage(); }
  SObject d = Database.query('SELECT RecordTypeId FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'');
  s = 'rtIsNull=' + (q.RecordTypeId == null) + '|rtIsRT=' + (q.RecordTypeId == rt)
    + '|rtDev=' + (q.RecordTypeId == null ? 'null' : q.RecordType.DeveloperName)
    + '|dynRtIsNull=' + (d.get('RecordTypeId') == null) + '|formula=' + f;
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|nortcat|' + s);
