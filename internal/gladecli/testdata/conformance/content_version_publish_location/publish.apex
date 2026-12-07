Account target = new Account(Name = 'Publish target');
insert target;
Id targetId = target.Id;
ContentVersion first = new ContentVersion(
    Title = 'First', PathOnClient = 'probe.txt', VersionData = Blob.valueOf('first')
);
if (mode != 'private') {
    first.FirstPublishLocationId = targetId;
}
insert first;
Id documentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :first.Id].ContentDocumentId;
List<ContentDocumentLink> beforeLinks = [
    SELECT Id, ContentDocumentId FROM ContentDocumentLink WHERE LinkedEntityId = :targetId
];
ContentVersion second = new ContentVersion(
    Title = 'Second', PathOnClient = 'probe.txt', VersionData = Blob.valueOf('second')
);
if (mode.startsWith('version')) {
    second.ContentDocumentId = documentId;
}
if (mode == 'publish' || mode == 'version-location') {
    second.FirstPublishLocationId = targetId;
}
if (mode == 'version-other') {
    Account other = new Account(Name = 'Other publish target');
    insert other;
    second.FirstPublishLocationId = other.Id;
}
if (mode == 'version-null') {
    second.FirstPublishLocationId = null;
}
String outcome = 'ok';
try {
    insert second;
} catch (DmlException e) {
    outcome = e.getDmlType(0) + '/' + e.getDmlMessage(0) + '/' + String.join(e.getDmlFieldNames(0), ',');
}
Set<Id> versionIds = new Set<Id>{first.Id, second.Id};
Set<Id> docIds = new Set<Id>();
List<ContentVersion> versions = [SELECT Id, ContentDocumentId FROM ContentVersion WHERE Id IN :versionIds];
for (ContentVersion v : versions) {
    docIds.add(v.ContentDocumentId);
}
List<ContentDocumentLink> links = [
    SELECT Id, ContentDocumentId FROM ContentDocumentLink WHERE LinkedEntityId = :targetId
];
Boolean retained = false;
for (ContentDocumentLink link : links) {
    if (beforeLinks.size() == 1 && link.Id == beforeLinks[0].Id && link.ContentDocumentId == documentId) {
        retained = true;
    }
}
Integer versionCount = [SELECT COUNT() FROM ContentVersion WHERE ContentDocumentId IN :docIds];
String observation = outcome + '|' + versionCount + '|' + docIds.size() + '|' +
    beforeLinks.size() + '|' + links.size() + '|' + retained;
