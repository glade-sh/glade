@IsTest
private class PrivateFileReadControl {
    @IsTest static void ownerReadsPrivateFile() {
        ContentVersion file = new ContentVersion(Title='Owned sample', PathOnClient='sample.txt',
            VersionData=Blob.valueOf('owned'), SharingPrivacy='P');
        insert file;
        Id documentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id=:file.Id].ContentDocumentId;
        System.assertEquals(1, [SELECT COUNT() FROM ContentDocument WHERE Id=:documentId WITH USER_MODE]);
    }
}
