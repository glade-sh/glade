@IsTest private with sharing class Int6StandardWrites_{apiMajor} {
static User makeUser(String alias, String profileName, Id roleId, Id contactId) {
    Id profileId = [SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id;
    String nonce = EncodingUtil.convertToHex(Crypto.generateAesKey(128));
    return new User(Alias=alias, Email=alias+'@example.invalid', EmailEncodingKey='UTF-8',
        LastName=alias, LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
        ProfileId=profileId, UserRoleId=roleId, ContactId=contactId, Username=alias+nonce+'@example.invalid');
}
@IsTest static void observe() {
User runner=makeUser('int6std','Standard User',null,null);
insert runner;
System.runAs(runner) {
    try { insert new Account(Name='INT6 std scalar',Int6Denied__c='v'); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|scalar|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|scalar|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|scalar|' + e.getTypeName() + '|' + e.getMessage()); }
    try { insert new List<Account>{new Account(Name='INT6 std list',Int6Denied__c='v')}; System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|list|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|list|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|list|' + e.getTypeName() + '|' + e.getMessage()); }
    try { Database.insert(new Account(Name='INT6 std atomic',Int6Denied__c='v'),true); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|all-or-none|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|all-or-none|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-07|all-or-none|' + e.getTypeName() + '|' + e.getMessage()); }
}
}
}