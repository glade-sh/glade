String soql = 'SELECT Id, (SELECT Id FROM CombinedAttachments), (SELECT Id FROM NotesAndAttachments) FROM JuniperView__c WHERE Id = :parentId';
Id parentId = parent.Id;

String route = 'dynamic';
SObject record = Database.query(soql)[0];
