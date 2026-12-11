List<String> outcomes = new List<String>();
for (String key : new List<String>{'five5', 'four🚀', 'abcdef'}) {
    RidgeKey__c seed = new RidgeKey__c(Name='Before', Token__c=key);
    Database.SaveResult seeded = Database.insert(seed, false);
    if (!seeded.isSuccess()) {
        outcomes.add('seed:' + key + ':' + seeded.getErrors()[0].getStatusCode());
        continue;
    }
    RidgeKey__c stored = [SELECT Token__c FROM RidgeKey__c WHERE Id = :seed.Id];
    outcomes.add('seed:' + key + ':' + stored.Token__c + ':' + stored.Token__c.length());
    RidgeProbeState.visits = 0;
    Database.UpsertResult result = Database.upsert(new RidgeKey__c(Name='After', Token__c=key), RidgeKey__c.Token__c, false);
    outcomes.add('upsert:' + RidgeProbeState.resultOf(result) + ':trigger=' + RidgeProbeState.visits);
    outcomes.add('name=' + [SELECT Name FROM RidgeKey__c WHERE Id = :seed.Id].Name);
}
System.assert(false, 'RIDGE|' + JSON.serialize(outcomes));
