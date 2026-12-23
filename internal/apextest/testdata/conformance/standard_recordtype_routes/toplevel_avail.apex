String s;
try {
  Map<String, Schema.RecordTypeInfo> m = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName();
  s = 'RT.isAvailable=' + m.get('RT').isAvailable() + '|RT.isDefault=' + m.get('RT').isDefaultRecordTypeMapping()
    + '|Master.isAvailable=' + m.get('Master').isAvailable() + '|Master.isDefault=' + m.get('Master').isDefaultRecordTypeMapping();
} catch (Exception e) { s = 'EXC|' + e.getMessage(); }
System.debug('R5|avail|' + s);
