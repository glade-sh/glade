trigger G2P575TriggerV50 on Account (before insert) { for (Account rec:Trigger.new) { if(rec.Name=='G2P575V50') { Map<String,String> vals = new Map<String,String>();

Map<String,Schema.SObjectField> fields = Profile.SObjectType.getDescribe().fields.getMap();
for (String key : new List<String>{'Name','Description','PermissionsApiEnabled','UserLicenseId','UserType'}) {
    vals.put(key, String.valueOf(fields.get(key).getDescribe().isCreateable()));
}
vals.put('accountName',String.valueOf(Account.Name.getDescribe().isCreateable()));
rec.Description=JSON.serialize(vals); } } }
