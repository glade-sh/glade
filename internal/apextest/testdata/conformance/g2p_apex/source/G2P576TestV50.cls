@IsTest private class G2P576TestV50 {  @IsTest static void probe() { Map<String,String> vals = new Map<String,String>();

Id profileId = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id;
String login = 'g2p.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid';
User subject = new User(ProfileId=profileId,Username=login,Email='g2p@example.invalid',LastName='Probe',Alias='g2p',
    TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
insert subject;
System.runAs(subject) {

Map<String,Schema.SObjectField> fields = Profile.SObjectType.getDescribe().fields.getMap();
for (String key : new List<String>{'Name','Description','PermissionsApiEnabled','UserLicenseId','UserType'}) {
    vals.put(key, String.valueOf(fields.get(key).getDescribe().isCreateable()));
}
vals.put('accountName',String.valueOf(Account.Name.getDescribe().isCreateable()));
}System.assert(false, 'G2P|' + JSON.serialize(vals)); } }
