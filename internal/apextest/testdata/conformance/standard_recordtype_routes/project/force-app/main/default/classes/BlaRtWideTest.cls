@IsTest
private class BlaRtWideTest {
  @IsTest static void it_avail() {
    String s;
    try {
      Map<String, Schema.RecordTypeInfo> m = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName();
      s = 'RT.isAvailable=' + m.get('RT').isAvailable() + '|RT.isDefault=' + m.get('RT').isDefaultRecordTypeMapping()
        + '|Master.isAvailable=' + m.get('Master').isAvailable() + '|Master.isDefault=' + m.get('Master').isDefaultRecordTypeMapping();
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|avail|' + s);
  }
  @IsTest static void it_dbins_rt() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(RecordTypeId=rt, LicenseTypeId=t.Id, AppliedDate=DateTime.now());
      Database.SaveResult r = Database.insert(b, false);
      s = r.isSuccess() ? 'OK|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:r.getId()].Category
        : 'ERR|' + r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields();
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|dbins_rt|' + s);
  }
  @IsTest static void it_dbins_nort() {
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now());
      Database.SaveResult r = Database.insert(b, false);
      s = r.isSuccess() ? 'OK|Category=' + [SELECT Category FROM BusinessLicenseApplication WHERE Id=:r.getId()].Category
        : 'ERR|' + r.getErrors()[0].getStatusCode() + '|' + r.getErrors()[0].getMessage() + '|' + r.getErrors()[0].getFields();
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|dbins_nort|' + s);
  }
  @IsTest static void it_nortcat() {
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
    System.assert(false, 'R5|nortcat|' + s);
  }
  @IsTest static void it_update() {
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
    System.assert(false, 'R5|update|' + s);
  }
  @IsTest static void it_trig_rt() {
    String s;
    try {
      insert new Account(Name='BLAPROBE_rt'); s = BlaTrigOut.line;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|trig_rt|' + s);
  }
  @IsTest static void it_trig_nort() {
    String s;
    try {
      insert new Account(Name='BLAPROBE_nort'); s = BlaTrigOut.line;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|trig_nort|' + s);
  }
  @IsTest static void it_trig_nortcat() {
    String s;
    try {
      insert new Account(Name='BLAPROBE_nortcat'); s = BlaTrigOut.line;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    System.assert(false, 'R5|trig_nortcat|' + s);
  }
}
