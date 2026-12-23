trigger BlaAcctProbe on Account (after insert) {
  for (Account a : Trigger.new) {
    if (a.Name == null || !a.Name.startsWith('BLAPROBE_')) continue;
    String mode = a.Name.substringAfter('BLAPROBE_');
    String s;
    try {
      RegulatoryAuthorizationType t = new RegulatoryAuthorizationType(Name='t', RegulatoryAuthCategory='License'); insert t;
      Id rt = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      BusinessLicenseApplication b = new BusinessLicenseApplication(LicenseTypeId=t.Id, AppliedDate=DateTime.now());
      if (mode == 'rt') b.RecordTypeId = rt;
      if (mode == 'nortcat') b.Category = 'License';
      insert b;
      BusinessLicenseApplication q = [SELECT Category, RecordTypeId FROM BusinessLicenseApplication WHERE Id=:b.Id];
      String f; try { f = '[' + Database.query('SELECT RtDev__c FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'')[0].get('RtDev__c') + ']'; } catch (Exception fe) { f = 'EXC:' + fe.getMessage(); }
      SObject d = Database.query('SELECT RecordTypeId FROM BusinessLicenseApplication WHERE Id = \'' + b.Id + '\'');
      s = 'Category=' + q.Category + '|rtIsNull=' + (q.RecordTypeId == null) + '|rtIsRT=' + (q.RecordTypeId == rt)
        + '|dynRtIsNull=' + (d.get('RecordTypeId') == null) + '|formula=' + f;
    } catch (Exception e) { s = 'EXC|' + e.getMessage(); }
    BlaTrigOut.line = s;
  }
}
