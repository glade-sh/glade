List<String> results = new List<String>();
List<SObject> records = new List<SObject>();
records.add(new Account(Name='Synthetic Account'));
Integer statements = Limits.getDmlStatements();
Integer rows = Limits.getDmlRows();
try {
    SObject record = records[0];
    insert record;
    results.add('OK');
} catch (DmlException e) {
    results.add(String.valueOf(e.getDmlStatusCode(0)));
    results.add(e.getDmlMessage(0));
}
results.add('statements=' + (Limits.getDmlStatements() - statements));
results.add('rows=' + (Limits.getDmlRows() - rows));
System.assert(false, 'OBS|' + String.join(results, '|'));
