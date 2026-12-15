public class G2P575HelperV50 { public static Map<String,String> observe() { Map<String,String> vals = new Map<String,String>();

Map<String,Schema.SObjectField> fields = Profile.SObjectType.getDescribe().fields.getMap();
for (String key : new List<String>{'Name','Description','PermissionsApiEnabled','UserLicenseId','UserType'}) {
    vals.put(key, String.valueOf(fields.get(key).getDescribe().isCreateable()));
}
vals.put('accountName',String.valueOf(Account.Name.getDescribe().isCreateable()));
 return vals; } }
