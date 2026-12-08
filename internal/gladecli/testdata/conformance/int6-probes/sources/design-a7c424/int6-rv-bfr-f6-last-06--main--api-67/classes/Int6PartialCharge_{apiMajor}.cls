@IsTest private with sharing class Int6PartialCharge_{apiMajor} {
static User makeUser(String alias, String profileName, Id roleId, Id contactId) {
    Id profileId = [SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id;
    String nonce = EncodingUtil.convertToHex(Crypto.generateAesKey(128));
    return new User(Alias=alias, Email=alias+'@example.invalid', EmailEncodingKey='UTF-8',
        LastName=alias, LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
        ProfileId=profileId, UserRoleId=roleId, ContactId=contactId, Username=alias+nonce+'@example.invalid');
}
@IsTest static void observe() {
User runner=makeUser('int6dml','Standard User',null,null);
insert runner;
insert new PermissionSetAssignment(AssigneeId=runner.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='Int6ChargeCreate'].Id);
System.runAs(runner) {
    Int6Charge__c good=new Int6Charge__c(Name='permitted');
    Int6Charge__c bad=new Int6Charge__c(Name='field-denied',Int6Denied__c='blocked');
    Integer startStatements=Limits.getDmlStatements();
    Integer startRows=Limits.getDmlRows();
    try {
        Database.SaveResult[] results=Database.insert(new List<Int6Charge__c>{good,bad},false);
        Integer statementDelta=Limits.getDmlStatements()-startStatements;
        Integer rowDelta=Limits.getDmlRows()-startRows;
        System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-06|limits|' + JSON.serialize(new List<Integer>{statementDelta,rowDelta}));
        for (Integer i=0; i<results.size(); i++) {
            List<Object> outcome=new List<Object>{i,results[i].isSuccess()};
            for (Database.Error e : results[i].getErrors()) {
                outcome.add(new List<Object>{e.getStatusCode(),e.getFields(),e.getMessage()});
            }
            System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-06|row|' + JSON.serialize(outcome));
        }
    } catch (Exception e) {
        System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-06|exception|' + JSON.serialize(new List<Object>{Limits.getDmlStatements()-startStatements,Limits.getDmlRows()-startRows,e.getTypeName(),e.getMessage()}));
    }
}
}
}