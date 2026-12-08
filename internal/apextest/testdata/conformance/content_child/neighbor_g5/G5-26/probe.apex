String soql = 'SELECT Id, (SELECT Id FROM CombinedAttachments), (SELECT Id FROM NotesAndAttachments) FROM JuniperView__c WHERE Id = :parentId';
Id parentId = parent.Id;

noteTwo.IsPrivate = true;
update as system noteTwo;
Profile viewerProfile = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
String uniqueMarker = String.valueOf(DateTime.now().getTime());
User viewer = new User(Alias='g5view', Email='viewer@example.invalid',
    EmailEncodingKey='UTF-8', LastName='Juniper viewer', LanguageLocaleKey='en_US',
    LocaleSidKey='en_US', ProfileId=viewerProfile.Id, TimeZoneSidKey='America/Los_Angeles',
    Username='g5-viewer-' + uniqueMarker + '@example.invalid');
System.runAs(new User(Id=UserInfo.getUserId())) {
    insert viewer;
    PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name='JuniperViewAccess' LIMIT 1];
    insert new PermissionSetAssignment(AssigneeId=viewer.Id, PermissionSetId=access.Id);
}
System.runAs(viewer) {
    for (String route : new List<String>{'system','user'}) {
        try {
            SObject record = Database.query(soql, route == 'user' ? AccessLevel.USER_MODE : AccessLevel.SYSTEM_MODE)[0];
            // @REPORT_VIEWS@
        } catch (Exception e) {
            System.debug('G5=' + route + ':' + e.getTypeName() + ':' + e.getMessage());
        }
    }
    for (String backingType : new List<String>{'Note','Attachment','ContentDocument'}) {
        try {
            Set<Id> ids = backing.keySet();
            List<SObject> hits = Database.query('SELECT Id FROM ' + backingType + ' WHERE Id IN :ids', AccessLevel.USER_MODE);
            List<String> labels = new List<String>();
            for (SObject hit : hits) labels.add(backing.get((Id)hit.get('Id')));
            labels.sort();
            System.debug('G5=backing-' + backingType + ':' + JSON.serialize(labels));
        } catch (Exception e) {
            System.debug('G5=backing-' + backingType + ':' + e.getTypeName() + ':' + e.getMessage());
        }
    }

}

Id documentId = fileVersion.ContentDocumentId;
ContentVersion other = new ContentVersion(Title='OtherFern', PathOnClient='otherfern.txt',
    VersionData=Blob.valueOf('other'), FirstPublishLocationId=parent.Id);
insert other;
Id otherDocumentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :other.Id].ContentDocumentId;
Set<Id> documentIds = new Set<Id>{documentId, otherDocumentId};

System.runAs(viewer) {
    ContentVersion owned = new ContentVersion(Title='OwnedFern', PathOnClient='ownedfern.txt',
        VersionData=Blob.valueOf('owned'));
    insert owned;
    Id ownedDocumentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :owned.Id].ContentDocumentId;
    List<String> scopes = new List<String>{
        'all|',
        'title| WHERE Title = \'Fern\'',
        'id| WHERE Id = :documentId',
        'ids| WHERE Id IN :documentIds',
        'and| WHERE Id = :documentId AND Title = \'Fern\'',
        'or| WHERE Id = :documentId OR Title = \'OtherFern\'',
        'or-ids| WHERE Id = :documentId OR Id = :otherDocumentId',
        'window| LIMIT 100'
    };
    for (String scope : scopes) {
        Integer separator = scope.indexOf('|');
        String label = scope.substring(0, separator);
        String clause = scope.substring(separator + 1);
        List<String> visible = new List<String>();
        try {
            for (SObject file : Database.query('SELECT Id FROM ContentDocument' + clause, AccessLevel.USER_MODE)) {
                Id id = (Id)file.get('Id');
                if (id == documentId) visible.add('file');
                if (id == otherDocumentId) visible.add('other');
                if (id == ownedDocumentId) visible.add('owned');
            }
            visible.sort();
            System.debug('G5=' + label + ':' + JSON.serialize(visible));
        } catch (Exception e) {
            System.debug('G5=' + label + ':' + e.getTypeName());
        }
    }
    System.debug('G5=count-all:' + Database.countQuery('SELECT COUNT() FROM ContentDocument', AccessLevel.USER_MODE));
    System.debug('G5=count-id:' + Database.countQuery('SELECT COUNT() FROM ContentDocument WHERE Id = :documentId', AccessLevel.USER_MODE));
}
