Integer q0 = Limits.getQueries();
Integer a0 = Limits.getAggregateQueries();
List<String> observed = new List<String>();
for (Integer i = 0; i < 2; i++) {
    List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null];
    observed.add((Limits.getQueries()-q0) + ',' + (Limits.getAggregateQueries()-a0));
}
String queryText = 'SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null';
for (Integer i = 0; i < 2; i++) {
    List<Account> rows = Database.query(queryText);
    observed.add((Limits.getQueries()-q0) + ',' + (Limits.getAggregateQueries()-a0));
}
System.assert(false, 'AGG_ANON|' + String.join(observed, '|'));
