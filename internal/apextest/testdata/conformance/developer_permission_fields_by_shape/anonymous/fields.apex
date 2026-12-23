Map<String, Map<String, Schema.SObjectField>> m = new Map<String, Map<String, Schema.SObjectField>>{
  'PermissionSet' => Schema.SObjectType.PermissionSet.fields.getMap(),
  'Profile' => Schema.SObjectType.Profile.fields.getMap(),
  'PermissionSetLicense' => Schema.SObjectType.PermissionSetLicense.fields.getMap(),
  'UserPermissionAccess' => Schema.getGlobalDescribe().get('UserPermissionAccess').getDescribe().fields.getMap()
};
List<String> o = new List<String>();
for (String n : new List<String>{'PermissionSet','Profile','UserPermissionAccess'}) o.add(n + '=' + m.get(n).containsKey('permissionsviewproductlimits'));
Schema.SObjectType mp = Schema.getGlobalDescribe().get('MutingPermissionSet');
o.add('MutingPermissionSet=' + (mp == null ? 'none' : String.valueOf(mp.getDescribe().fields.getMap().containsKey('permissionsviewproductlimits'))));
o.add('PermissionSetLicense=' + m.get('PermissionSetLicense').containsKey('maximumpermissionsviewproductlimits'));
o.add('UserSelfReg=' + Schema.SObjectType.User.fields.getMap().containsKey('isportalselfregistered'));
throw new IllegalArgumentException('OBS|' + String.join(o, '|'));
