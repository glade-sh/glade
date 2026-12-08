Id parentId = parent.Id;
String route = 'static';
SObject record = [SELECT Id, (SELECT Id FROM CombinedAttachments), (SELECT Id FROM NotesAndAttachments) FROM JuniperView__c WHERE Id=:parentId];
