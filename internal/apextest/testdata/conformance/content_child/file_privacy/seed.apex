Account parent = new Account(Name='G5PrivacyParent');
insert parent;
List<ContentVersion> versions = new List<ContentVersion>();
for (String label : new List<String>{'Public', 'Private', 'Direct'}) {
    versions.add(new ContentVersion(Title='G5Privacy' + label, PathOnClient=label + '.txt',
        VersionData=Blob.valueOf(label), FirstPublishLocationId=parent.Id,
        SharingPrivacy=label == 'Public' ? 'N' : 'P'));
}
insert versions;
Set<Id> versionIds = new Map<Id,ContentVersion>(versions).keySet();
Map<String, Id> documents = new Map<String, Id>();
for (ContentVersion version : [SELECT Title, ContentDocumentId, SharingPrivacy FROM ContentVersion WHERE Id IN :versionIds]) {
    documents.put(version.Title, version.ContentDocumentId);
}
Id directDocument = documents.get('G5PrivacyDirect');
insert new ContentDocumentLink(ContentDocumentId=directDocument, LinkedEntityId=viewerId, ShareType='V', Visibility='AllUsers');
Set<Id> documentIds = new Set<Id>(documents.values());
