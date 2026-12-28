@IsTest private class LinkedObjects {
    static String bit(Boolean v) { return v ? '1' : '0'; }
    static String probe(String spec) {
        List<String> parts=spec.split(' ');
        String name=parts[0];
        Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(name).getDescribe();
        String s=name+' '+bit(d.isAccessible())+bit(d.isCreateable())+bit(d.isUpdateable())+bit(d.isDeletable())+bit(d.isUndeletable());
        Map<String,Schema.SObjectField> fields=d.fields.getMap();
        for (Integer i=1;i<parts.size();i++) {
            if (!fields.containsKey(parts[i])) { s+=' -'; continue; }
            Schema.DescribeFieldResult f=fields.get(parts[i]).getDescribe();
            s+=' '+bit(f.isAccessible())+bit(f.isCreateable())+bit(f.isUpdateable())+bit(f.isPermissionable());
        }
        for (String mode:new List<String>{'USER_MODE','SECURITY_ENFORCED'}) {
            try { Database.query('SELECT Id,'+parts[1]+' FROM '+name+' WITH '+mode+' LIMIT 1'); s+=' ok'; }
            catch (Exception e) { s+=' '+e.getTypeName()+' '+e.getMessage().left(58); }
        }
        return s;
    }
    static void report(String profile,Boolean assigned) {
        String contact=String.valueOf(Crypto.getRandomLong())+'@example.invalid';
        User u=new User(ProfileId=[SELECT Id FROM Profile WHERE Name=:profile LIMIT 1].Id,
            Username=contact,Email=contact,LastName='Linked',Alias='linked',
            TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
        Database.insert(u,AccessLevel.SYSTEM_MODE);
        if (assigned) {
            Id ps=[SELECT Id FROM PermissionSet WHERE Name='AccountReader'].Id;
            Database.insert(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=ps),AccessLevel.SYSTEM_MODE);
        }
        List<String> out=new List<String>();
        System.runAs(u) {
            for (String spec:new List<String>{'Account Name','Contact LastName','AccountShare AccountId UserOrGroupId','ContactShare ContactId UserOrGroupId','Group Name DeveloperName','GroupMember GroupId UserOrGroupId','QueueSobject QueueId SobjectType','Attachment OwnerId Name','User Name','Task OwnerId','Profile Name','Organization Name'}) {
                out.add(probe(spec));
            }
        }
        System.assert(false,'grant '+String.join(out,' | '));
    }
    @IsTest static void bare() { report('Minimum Access - Salesforce',false); }
    @IsTest static void granted() { report('Minimum Access - Salesforce',true); }
    @IsTest static void stock() { report('Standard User',false); }
}
