List<String> results = new List<String>();
List<SObject> records = new List<SObject>();
for (Integer i = 0; i < 1; i++) {
    SObject policy = Schema.getGlobalDescribe().get('PrivacyPolicyDefinition').newSObject();
    policy.put('DeveloperName', 'SyntheticPolicy' + i);
    policy.put('MasterLabel', 'Synthetic Policy ' + i);
    policy.put('Status', 'inactive');
    policy.put('Type', 'rtbf');
    policy.put('RunFrequency', 'none');
    records.add(policy);
}
records.add(new Account(Name='Synthetic Account'));
Integer statements = Limits.getDmlStatements();
Integer rows = Limits.getDmlRows();
try {
    for (Database.SaveResult outcome : Database.insert(records, false)) {
        results.add(outcome.isSuccess() ? 'OK' : String.valueOf(outcome.getErrors()[0].getStatusCode()));
    }
} catch (Exception e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
results.add('statements=' + (Limits.getDmlStatements() - statements));
results.add('rows=' + (Limits.getDmlRows() - rows));
System.assert(false, 'OBS|' + String.join(results, '|'));
