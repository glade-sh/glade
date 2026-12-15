@IsTest private class PrivateFileLinkProbe {
    private static void observe(String privacy, String visibility, Boolean direct, Boolean control) {
        Profile viewerProfile = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        User viewer = new User(Alias='g5view', Email='viewer' + '@' + 'example.invalid', EmailEncodingKey='UTF-8',
            LastName='Privacy reader', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            ProfileId=viewerProfile.Id, TimeZoneSidKey='America/Los_Angeles',
            Username='g5-privacy-' + DateTime.now().getTime() + '@example.invalid');
        System.runAs(new User(Id=UserInfo.getUserId())) { insert viewer; }
        Id viewerId = viewer.Id;
        
        Account parent=new Account(Name='File viewer parent');
        insert parent;
        Id pid=parent.Id;
        ContentVersion file=new ContentVersion(Title='File link sample',PathOnClient='file.txt',VersionData=Blob.valueOf('data'),SharingPrivacy=privacy);
        insert file;
        Id doc=[SELECT ContentDocumentId FROM ContentVersion WHERE Id=:file.Id].ContentDocumentId;
        ContentDocumentLink link=new ContentDocumentLink(ContentDocumentId=doc,LinkedEntityId=direct ? viewer.Id : pid,ShareType='V',Visibility=visibility);
        Database.SaveResult added=Database.insert(link,false);
        if (!added.isSuccess()) {
            Database.Error e=added.getErrors()[0];
            System.assert(false,'link:'+e.getStatusCode()+'|'+e.getMessage()+'|'+JSON.serialize(e.getFields()));
        }
        System.runAs(viewer) {
            Integer parentCount=Database.countQuery('SELECT COUNT() FROM Account WHERE Id=:pid',AccessLevel.USER_MODE);
            Integer count=Database.countQuery('SELECT COUNT() FROM ContentDocument WHERE Id=:doc',AccessLevel.USER_MODE);
            if (control) {
                System.assertEquals(1,parentCount);
                System.assertEquals(1,count);
            } else {
                System.assert(false,'parent='+parentCount+'|documents='+count);
            }
        }
    }
    @IsTest static void publicRecord() { observe('N','AllUsers',false,true); }
    @IsTest static void privateRecord() { observe('P','AllUsers',false,false); }
    @IsTest static void internalRecord() { observe('P','InternalUsers',false,false); }
    @IsTest static void directUser() { observe('P','AllUsers',true,false); }
    @IsTest static void internalDirect() { observe('P','InternalUsers',true,false); }
    @IsTest static void sharedDirect() { observe('P','SharedUsers',true,false); }
}
