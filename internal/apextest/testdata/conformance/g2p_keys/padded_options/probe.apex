List<String> observed = new List<String>();
for (String op : new List<String>{'inline', 'insert', 'partial', 'update', 'upsert'}) {
    RidgeLegacy__c seed = new RidgeLegacy__c(Name='Write');
    Database.DMLOptions options = new Database.DMLOptions();
    options.allowFieldTruncation = true;
    if (op == 'update') insert seed;
    seed.Token__c = ' one🚀';
    if (op == 'inline') {
        System.assert(Database.insert(seed, options).isSuccess());
    } else {
        seed.setOptions(options);
        if (op == 'insert') insert seed;
        if (op == 'partial') System.assert(Database.insert(seed, false).isSuccess());
        if (op == 'update') update seed;
        if (op == 'upsert') upsert seed;
    }
    observed.add([SELECT Token__c FROM RidgeLegacy__c WHERE Id=:seed.Id].Token__c);
}
System.debug('PADDED|' + JSON.serialize(observed));
