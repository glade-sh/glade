String o = '';
for (String t : new List<String>{'Account', 'User', 'Profile', 'UserLicense', 'RecordType', 'ApexClass', 'ApexTrigger', 'BatchApexErrorEvent', 'N1Ev__e', 'PermissionSet', 'Group', 'BusinessHours', 'Organization', 'UserRole', 'AsyncApexJob', 'CronTrigger', 'AccountHistory', 'ObjectPermissions', 'CustomPermission', 'PermissionSetLicense', 'OrgWideEmailAddress', 'N1Mdt__mdt'}) {
 String all = '';
 for (String m : new List<String>{'st','li','db','dbp','um','ump'}) {
  String r;
  Integer n = Limits.getDmlStatements();
  try {
   SObject s = (SObject) Type.forName(t).newInstance();
   List<SObject> l = new List<SObject>{s};
   if (m == 'st') { delete s; } else if (m == 'li') { delete l; } else if (m == 'db') { Database.delete(s); } else if (m == 'dbp') { r = 'R:' + Database.delete(l, false)[0].getErrors()[0].getMessage(); } else if (m == 'um') { Database.delete(l, AccessLevel.USER_MODE); } else { r = 'R:' + Database.delete(l, false, AccessLevel.USER_MODE)[0].getErrors()[0].getMessage(); }
   if (r == null) { r = 'ok'; }
  } catch (Exception e) { r = e.getTypeName() + ':' + e.getMessage().left(90).replace('\n', ' '); }
  all += m + '=' + r + '/' + (Limits.getDmlStatements() - n) + ';';
 }
 o += t + '|' + all + '#';
}
System.assert(false, 'OBS|' + o);
