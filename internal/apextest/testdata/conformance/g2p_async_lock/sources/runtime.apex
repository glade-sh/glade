Account draft = new Account(Name='Gate callback observation');
List<SObject> records = new List<SObject>{draft};
Integer statements = Limits.getDmlStatements();
Integer rows = Limits.getDmlRows();
List<String> facts = new List<String>();
try {
    List<Database.SaveResult> results = Database.insertAsync(records, new GateCallback(), AccessLevel.USER_MODE);
    facts.add('results=' + results.size());
    for (Database.SaveResult entry : results) {
        facts.add('success=' + entry.isSuccess());
        facts.add('resultId=' + (entry.getId() != null));
        facts.add('locator=' + (Database.getAsyncLocator(entry) != null));
        for (Database.Error problem : entry.getErrors()) {
            facts.add(String.valueOf(problem.getStatusCode()) + '/' + problem.getMessage() + '/' + problem.getFields().size());
        }
    }
} catch (Exception problem) {
    facts.add(problem.getTypeName() + '/' + problem.getMessage());
}
facts.add('statements=' + (Limits.getDmlStatements() - statements));
facts.add('rows=' + (Limits.getDmlRows() - rows));
facts.add('persisted=' + [SELECT COUNT() FROM Account WHERE Name='Gate callback observation']);
facts.add('assigned=' + (draft.Id != null));
facts.add('callbacks=' + GateCallback.calls);
System.assert(false, 'G244|' + String.join(facts, '|'));
