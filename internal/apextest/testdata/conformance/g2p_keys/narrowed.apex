List<String> observed = new List<String>();
for (RidgeLegacy__c seed : [SELECT Id, Name, Token__c FROM RidgeLegacy__c ORDER BY Name]) {
    String key = seed.Name == 'ASCII' ? 'abcdef' : (seed.Name == 'Unicode' ? 'four🚀' : 'five5');
    observed.add('seed:' + seed.Name + ':' + seed.Token__c + ':length=' + seed.Token__c.length());
    Database.UpsertResult result = Database.upsert(new RidgeLegacy__c(Name='After', Token__c=key), RidgeLegacy__c.Token__c, false);
    observed.add('upsert:' + RidgeProbeState.resultOf(result));
    observed.add('stored:' + [SELECT Name FROM RidgeLegacy__c WHERE Id = :seed.Id].Name);
}
System.assert(false, 'RIDGE|' + JSON.serialize(observed));
