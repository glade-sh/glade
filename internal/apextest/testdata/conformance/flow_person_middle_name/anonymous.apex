Savepoint sp = Database.setSavepoint();
Case c = new Case(Subject='before', Origin='Phone', Status='New');
insert c;
c.Subject = 'probe';
Database.SaveResult r = Database.update(c, false);
List<Object> errors = new List<Object>();
for (Database.Error err : r.getErrors()) {
    errors.add(new Map<String,Object>{'statusCode'=>String.valueOf(err.getStatusCode()), 'message'=>err.getMessage(), 'fields'=>err.getFields()});
}
Map<String,Object> row = new Map<String,Object>{'success'=>r.isSuccess(), 'matchesInputId'=>r.getId()==c.Id, 'errors'=>errors};
Database.rollback(sp);
System.debug(LoggingLevel.ERROR,'PERSON_MIDDLE_ROW '+JSON.serialize(row));
