@IsTest private class Int6BindChildTest_{apiMajor} { @IsTest static void observe() {
List<Account> parents = new List<Account>{new Account(Name='INT6 original'), new Account(Name='INT6 current')};
insert parents;
Id oldId = parents[0].Id;
Id currentId = parents[1].Id;
Contact c = new Contact(LastName='INT6 child', AccountId=oldId);
insert c;
OpportunityStage stage = [SELECT MasterLabel FROM OpportunityStage WHERE IsActive = true ORDER BY SortOrder LIMIT 1];
Opportunity o = new Opportunity(Name='INT6 child', AccountId=oldId, StageName=stage.MasterLabel, CloseDate=Date.today());
insert o;
try { String queryText = 'SELECT Id,(SELECT Id FROM Contacts),(SELECT Id FROM Opportunities) FROM Account WHERE Id = :parentId';
Map<String,Object> binds = new Map<String,Object>{'parentId' => oldId};
Database.QueryLocatorIterator cursor = Database.getQueryLocatorWithBinds(queryText, binds, AccessLevel.SYSTEM_MODE).iterator();
Account snapshot = (Account)cursor.next();
{ Contact child = snapshot.Contacts[0];
 System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Contact-populated|' + JSON.serialize(child.getPopulatedFieldsAsMap().containsKey('AccountId')));
 try { Id implicitParent = child.AccountId; System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Contact-implicit|' + JSON.serialize(implicitParent == null ? 'null' : (implicitParent == oldId ? 'original' : 'other'))); } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Contact-implicit|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
 update new Contact(Id=c.Id, AccountId=currentId);
 child.Description = 'INT6 stale edit';
 Database.SaveResult result = Database.update(child, false);
 List<Object> errors = new List<Object>();
 for (Database.Error err : result.getErrors()) {
  errors.add(new List<Object>{err.getStatusCode(), err.getMessage(), err.getFields()});
 }
 Id storedParent = [SELECT AccountId FROM Contact WHERE Id = :c.Id].AccountId;
 System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Contact-persisted|' + JSON.serialize(new List<Object>{result.isSuccess(), errors, storedParent == currentId ? 'current' : (storedParent == oldId ? 'original' : 'other')})); }
{ Opportunity child = snapshot.Opportunities[0];
 System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Opportunity-populated|' + JSON.serialize(child.getPopulatedFieldsAsMap().containsKey('AccountId')));
 try { Id implicitParent = child.AccountId; System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Opportunity-implicit|' + JSON.serialize(implicitParent == null ? 'null' : (implicitParent == oldId ? 'original' : 'other'))); } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Opportunity-implicit|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
 update new Opportunity(Id=o.Id, AccountId=currentId);
 child.Description = 'INT6 stale edit';
 Database.SaveResult result = Database.update(child, false);
 List<Object> errors = new List<Object>();
 for (Database.Error err : result.getErrors()) {
  errors.add(new List<Object>{err.getStatusCode(), err.getMessage(), err.getFields()});
 }
 Id storedParent = [SELECT AccountId FROM Opportunity WHERE Id = :o.Id].AccountId;
 System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-Opportunity-persisted|' + JSON.serialize(new List<Object>{result.isSuccess(), errors, storedParent == currentId ? 'current' : (storedParent == oldId ? 'original' : 'other')})); } } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-pfr5g7-11|getQueryLocatorWithBinds-SYSTEM_MODE-query|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
} }