Map<String,String> vals = new Map<String,String>();

Map<String,Schema.SObjectField> fields = Profile.SObjectType.getDescribe().fields.getMap();
for (String key : new List<String>{'Name','Description','PermissionsApiEnabled','UserLicenseId','UserType'}) {
    vals.put(key, String.valueOf(fields.get(key).getDescribe().isCreateable()));
}
vals.put('accountName',String.valueOf(Account.Name.getDescribe().isCreateable()));
System.assert(false, 'G2P|' + JSON.serialize(vals));
