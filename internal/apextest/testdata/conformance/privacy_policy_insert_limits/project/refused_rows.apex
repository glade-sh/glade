Schema.SObjectType policy = Schema.getGlobalDescribe().get('PrivacyPolicyDefinition');
List<SObject> records = new List<SObject>{policy.newSObject(), policy.newSObject(), policy.newSObject()};
List<String> outcomes = new List<String>();
try {
    List<Database.SaveResult> results = Database.insert(records, false);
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
