Savepoint sp = Database.setSavepoint(); try {
Account a = new Account(Name='INT6 alias parent', Industry='Technology');
insert a;
List<Schema.PicklistEntry> sources = Contact.LeadSource.getDescribe().getPicklistValues();
Contact child = new Contact(LastName='INT6 child', AccountId=a.Id);
for (Schema.PicklistEntry source : sources) { if (source.isActive()) { child.LeadSource = source.getValue(); break; } }
insert child;
String stageName = [SELECT MasterLabel FROM OpportunityStage WHERE IsActive = true ORDER BY SortOrder LIMIT 1].MasterLabel;
insert new Opportunity(Name='INT6 opportunity', AccountId=a.Id, StageName=stageName, CloseDate=Date.today());
Id parentId = a.Id;
try { List<SObject> rows = [SELECT Id,(SELECT Id,toLabel(Salutation) accountid FROM Contacts) FROM Account WHERE Id = :parentId WITH USER_MODE LIMIT 1];
System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-14|lowercase-Salutation|' + JSON.serialize(new List<Integer>{rows.size(), rows.isEmpty() ? 0 : rows[0].getSObjects('Contacts').size()})); } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-14|lowercase-Salutation|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
} finally { Database.rollback(sp); }