@IsTest private with sharing class Int6AdministratorWrites_{apiMajor} {

@IsTest static void observe() {
insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(),PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='Int6AccountGrant'].Id);
try { insert new Account(Name='INT6 admin scalar',Int6Denied__c='v'); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-insert|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-insert|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-insert|' + e.getTypeName() + '|' + e.getMessage()); }
try { Database.insert(new Account(Name='INT6 admin atomic',Int6Denied__c='v'),true); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-insert|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-insert|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-insert|' + e.getTypeName() + '|' + e.getMessage()); }
Account scalar=new Account(Name='INT6 admin scalar update');
Account atomic=new Account(Name='INT6 admin atomic update');
insert as system new List<Account>{scalar,atomic};
scalar.Int6Denied__c='v';
atomic.Int6Denied__c='v';
try { update scalar; System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-update|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-update|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-update|' + e.getTypeName() + '|' + e.getMessage()); }
try { Database.update(atomic,true); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-update|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-update|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-database-update|' + e.getTypeName() + '|' + e.getMessage()); }
Set<Id> updatedIds=new Set<Id>{scalar.Id,atomic.Id};
for (Account row : [SELECT Name,Int6Denied__c FROM Account WHERE Id IN :updatedIds WITH SYSTEM_MODE ORDER BY Name]) {
    System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|in-test-assignment-persisted|' + JSON.serialize(new List<Object>{row.Name,row.Int6Denied__c}));
}
}
}