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
records[0].put('DeveloperName', null);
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
