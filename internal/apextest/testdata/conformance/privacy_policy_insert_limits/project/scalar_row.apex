SObject record = Schema.getGlobalDescribe().get('PrivacyPolicyDefinition').newSObject();
List<String> outcomes = new List<String>();
try {
    Database.SaveResult result = Database.insert(record, false);
    List<Database.SaveResult> results = new List<Database.SaveResult>{result};
    for (Database.SaveResult row : results) {
        outcomes.add(row.isSuccess() ? 'saved' : 'failed');
        for (Database.Error err : row.getErrors()) {
            outcomes.add(err.getStatusCode() + ':' + err.getMessage());
        }
    }
} catch (Exception e) {
    outcomes.add(e.getTypeName() + ':' + e.getMessage());
}
System.assert(false, 'OBS|' + String.join(outcomes, '|') +
    '|statements=' + Limits.getDmlStatements() + '|rows=' + Limits.getDmlRows());
