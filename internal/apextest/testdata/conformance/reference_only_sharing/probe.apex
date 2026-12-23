  public static String one(String k) {
    if (k == 'tf') { return String.valueOf(Type.forName('FieldServiceMobileExtension') == null); }
    if (k == 'tfs') { return String.valueOf(Type.forName('Schema.FieldServiceMobileExtension') == null); }
    if (k == 'ns') { return String.valueOf(Type.forName('Schema', 'FieldServiceMobileExtension') == null); }
    if (k == 'fm') { return String.valueOf(FieldServiceMobileExtension.SObjectType.getDescribe().fields.getMap().size()); }
    if (k == 'sq') { return String.valueOf([select Id from FieldServiceMobileExtension].size()); }
    if (k == 'sc') { return String.valueOf([select count() from FieldServiceMobileExtension]); }
    if (k == 'dq') { return String.valueOf(Database.query('select Id from FieldServiceMobileExtension').size()); }
    if (k == 'dc') { return String.valueOf(Database.countQuery('select count() from FieldServiceMobileExtension')); }
    if (k == 'dqs') { return String.valueOf(Database.query('select Id from FieldServiceMobileExtension', AccessLevel.SYSTEM_MODE).size()); }
    if (k == 'dqu') { return String.valueOf(Database.query('select Id from FieldServiceMobileExtension', AccessLevel.USER_MODE).size()); }
    return 'NOPROBE';
  }
  public static String run() { String o = ''; for (String k : new List<String>{'tf','tfs','ns','fm','sq','sc','dq','dc','dqs','dqu'}) { try { o += k + '=' + one(k) + ';'; } catch (Exception e) { String msg = e.getMessage(); o += k + '=' + e.getTypeName() + ': ' + msg.replace('If you are attempting to use a custom object, be sure to append the \'__c\' after the entity name. Please reference your WSDL or the describe call for the appropriate names.', 'LONG') + ';'; } } return o; }
