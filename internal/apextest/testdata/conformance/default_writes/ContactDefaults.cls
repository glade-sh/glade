@IsTest private class ContactDefaults {
    static Contact loaded(String name) {
        Contact c = (Contact)Contact.SObjectType.newSObject(null,true);
        c.LastName = name;
        return c;
    }
    static String save(List<SObject> records) {
        List<String> replies = new List<String>();
        for (Database.SaveResult result : Database.insert(records,false,AccessLevel.USER_MODE)) {
            if (result.isSuccess()) replies.add('OK');
            else {
                Database.Error err = result.getErrors()[0];
                replies.add(err.getStatusCode()+':'+err.getFields());
            }
        }
        return String.join(replies,';');
    }
    @IsTest static void copies() {
        Contact c = loaded('Source');
        Contact copy = c.clone(false,true);
        ApexPages.StandardSetController sc = new ApexPages.StandardSetController(new List<Contact>{loaded('Controller')});
        System.assert(false,save(new List<SObject>{new Contact(LastName='Before'),c,copy,sc.getRecords()[0],new Contact(LastName='After')}));
    }
    @IsTest static void setup() {
        PermissionSet p = new PermissionSet(Name='DefaultProbe', Label='Default Probe');
        Database.SaveResult result = Database.insert(new List<PermissionSet>{p},false)[0];
        System.assert(false,result.isSuccess()+'|'+save(new List<SObject>{loaded('Following')}));
    }
}
