Id me = UserInfo.getUserId();
User principal = [SELECT Profile.Name, Profile.PermissionsModifyAllData FROM User WHERE Id = :me];
System.assertEquals('System Administrator', principal.Profile.Name);
System.assertEquals(true, principal.Profile.PermissionsModifyAllData);
String observedType = UserInfo.getUserType();
String result;
try {
    result = 'ok|' + User.SObjectType.getDescribe().isAccessible() + '|' + Contact.SObjectType.getDescribe().isAccessible();
} catch (Exception e) {
    result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
}
System.assert(false, 'OBS|C125R3_008A|' + observedType + '|' + result);
