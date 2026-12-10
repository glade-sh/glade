@IsTest private class S060AccessChild {
    static void read(String key, String security) {
        String q='SELECT Id,(SELECT Id,LastName FROM S060People__r WHERE LastName LIKE \'JX%\') FROM Account WHERE Id=:parent';
        S060Prefix.observe(key, q+security, 'S060People__r',false);
    }
    @IsTest static void accessModes() {
        S060Prefix.seed('JX',false);
        S060LookupSeed.connect(S060Prefix.parent);
        read('initial','');
        read('system',' WITH SYSTEM_MODE');
        read('user',' WITH USER_MODE');
        PermissionSet permission = [SELECT Id FROM PermissionSet WHERE Name='S060LookupAccess'];
        User current = new User(Id=UserInfo.getUserId());
        System.runAs(current) {
            insert new PermissionSetAssignment(AssigneeId=current.Id,PermissionSetId=permission.Id);
        }
        read('after','');
        read('afterUser',' WITH USER_MODE');
        System.runAs(current) {
            read('fresh','');
            read('freshUser',' WITH USER_MODE');
            S060Prefix.results.put('readable',String.valueOf(Contact.S060Parent__c.getDescribe().isAccessible()));
        }
        System.assert(false, 'OUT:'+JSON.serialize(S060Prefix.results));
    }
}
