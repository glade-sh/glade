@IsTest private class Int6UserModeUpdates_{apiMajor} {
static User makeUser(String alias, String profileName, Id roleId, Id contactId) {
    Id profileId = [SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id;
    String nonce = EncodingUtil.convertToHex(Crypto.generateAesKey(128));
    return new User(Alias=alias, Email=alias+'@example.invalid', EmailEncodingKey='UTF-8',
        LastName=alias, LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
        ProfileId=profileId, UserRoleId=roleId, ContactId=contactId, Username=alias+nonce+'@example.invalid');
}
@IsTest static void observe() {
    User runner=makeUser('int6opp','Minimum Access - Salesforce',null,null);
    insert runner;
    insert new PermissionSetAssignment(AssigneeId=runner.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='Int6ChildPartial'].Id);
    Account oldParent=new Account(Name='INT6 Parent',OwnerId=runner.Id);
    Account newParent=new Account(Name='INT6 Destination',OwnerId=runner.Id);
    insert as system new List<Account>{oldParent,newParent};
    OpportunityStage stage=[SELECT MasterLabel FROM OpportunityStage WHERE IsActive=true ORDER BY SortOrder LIMIT 1];
    Opportunity passive=new Opportunity(Name='Passive',AccountId=oldParent.Id,StageName=stage.MasterLabel,CloseDate=Date.today(),OwnerId=runner.Id);
    Opportunity explicitChange=new Opportunity(Name='Explicit',AccountId=oldParent.Id,StageName=stage.MasterLabel,CloseDate=Date.today(),OwnerId=runner.Id);
    insert as system new List<Opportunity>{passive,explicitChange};
    Contact contactRow=new Contact(LastName='Control',AccountId=newParent.Id,OwnerId=runner.Id);
    insert as system contactRow;
    Id parentId=oldParent.Id;
    System.runAs(runner) {
        Account parent=[SELECT Id,(SELECT Id FROM Opportunities) FROM Account WHERE Id=:parentId WITH USER_MODE];
        Map<Id,Opportunity> projected=new Map<Id,Opportunity>(parent.Opportunities);
        Opportunity stale=projected.get(passive.Id);
        Opportunity change=projected.get(explicitChange.Id);
        update as system new List<Opportunity>{new Opportunity(Id=passive.Id,AccountId=newParent.Id),new Opportunity(Id=explicitChange.Id,AccountId=newParent.Id)};
        stale.Name='Partial';
        change.Name='Lookup Edit';
        change.put('AccountId',oldParent.Id);
        try { Database.SaveResult[] results=Database.update(new List<Opportunity>{stale,change},false,AccessLevel.USER_MODE);
            for (Integer i=0; i<results.size(); i++) {
                List<Object> outcome=new List<Object>{i,results[i].isSuccess()};
                for (Database.Error e : results[i].getErrors()) outcome.add(new List<Object>{e.getStatusCode(),e.getFields(),e.getMessage()});
                System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|partial-row|' + JSON.serialize(outcome));
            } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|partial-update|' + e.getTypeName() + '|' + e.getMessage()); }
        stale.Name='Upserted';
        try { Database.UpsertResult[] results=Database.upsert(new List<SObject>{stale,new Contact(Id=contactRow.Id,LastName='Upserted Control')},false,AccessLevel.USER_MODE);
            for (Integer i=0; i<results.size(); i++) {
                List<Object> outcome=new List<Object>{i,results[i].isSuccess(),results[i].isCreated()};
                for (Database.Error e : results[i].getErrors()) outcome.add(new List<Object>{e.getStatusCode(),e.getFields(),e.getMessage()});
                System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|upsert-row|' + JSON.serialize(outcome));
            } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|mixed-upsert|' + e.getTypeName() + '|' + e.getMessage()); }
    }
    Set<Id> opportunityIds=new Set<Id>{passive.Id,explicitChange.Id};
    for (Opportunity row : [SELECT Id, Name, AccountId FROM Opportunity WHERE Id IN :opportunityIds WITH SYSTEM_MODE ORDER BY Name]) {
        System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|stored-opportunity|' + JSON.serialize(new List<Object>{row.Id==passive.Id ? 'passive' : 'explicit',row.Name,row.AccountId==newParent.Id}));
    }
    System.debug(LoggingLevel.ERROR,'INT6|rv-pfr5g7-16|stored-contact|' + [SELECT LastName FROM Contact WHERE Id=:contactRow.Id WITH SYSTEM_MODE].LastName);
}
}