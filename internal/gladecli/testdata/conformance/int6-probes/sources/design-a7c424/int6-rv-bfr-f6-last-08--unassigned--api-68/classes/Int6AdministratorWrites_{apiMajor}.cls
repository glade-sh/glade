@IsTest private with sharing class Int6AdministratorWrites_{apiMajor} {

@IsTest static void observe() {

try { insert new Account(Name='INT6 admin scalar',Int6Denied__c='v'); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-insert|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-insert|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-insert|' + e.getTypeName() + '|' + e.getMessage()); }
try { Database.insert(new Account(Name='INT6 admin atomic',Int6Denied__c='v'),true); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-insert|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-insert|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-insert|' + e.getTypeName() + '|' + e.getMessage()); }
Account scalar=new Account(Name='INT6 admin scalar update');
Account atomic=new Account(Name='INT6 admin atomic update');
insert as system new List<Account>{scalar,atomic};
scalar.Int6Denied__c='v';
atomic.Int6Denied__c='v';
try { update scalar; System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-update|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-update|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-update|' + e.getTypeName() + '|' + e.getMessage()); }
try { Database.update(atomic,true); System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-update|' + 'SAVED'); } catch (DmlException e) { for (Integer i=0; i<e.getNumDml(); i++) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-update|' + JSON.serialize(new List<Object>{e.getDmlIndex(i), e.getDmlStatusCode(i), e.getDmlFieldNames(i), e.getDmlMessage(i)})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-database-update|' + e.getTypeName() + '|' + e.getMessage()); }
Set<Id> updatedIds=new Set<Id>{scalar.Id,atomic.Id};
for (Account row : [SELECT Name,Int6Denied__c FROM Account WHERE Id IN :updatedIds WITH SYSTEM_MODE ORDER BY Name]) {
    System.debug(LoggingLevel.ERROR,'INT6|rv-bfr-f6-last-08|unassigned-persisted|' + JSON.serialize(new List<Object>{row.Name,row.Int6Denied__c}));
}
}
}