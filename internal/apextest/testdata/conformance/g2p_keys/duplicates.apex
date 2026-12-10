List<String> outcomes = new List<String>();
for (String sizeCase : new List<String>{'different', 'equal', 'oversize'}) {
    RidgeProbeState.visits = 0;
    String first = sizeCase == 'different' ? 'one' : (sizeCase == 'equal' ? 'eq' : 'abcdef');
    String second = sizeCase == 'different' ? 'two' : first;
    Database.UpsertResult[] results = Database.upsert(new List<RidgeKey__c>{
        new RidgeKey__c(Name='First', Token__c=first),
        new RidgeKey__c(Name='Second', Token__c=second)
    }, RidgeKey__c.Token__c, false);
    for (Database.UpsertResult row : results) outcomes.add(sizeCase + ':' + RidgeProbeState.resultOf(row));
    outcomes.add('trigger=' + RidgeProbeState.visits);
}
outcomes.add('stored=' + [SELECT COUNT() FROM RidgeKey__c]);
System.assert(false, 'RIDGE|' + JSON.serialize(outcomes));
