List<String> outcomes = new List<String>();
for (String route : new List<String>{'stmt', 'default', 'atomic'}) {
    for (String key : new List<String>{route.left(1), 'abcdef'}) {
        RidgeProbeState.visits = 0;
        RidgeKey__c row = new RidgeKey__c(Name='accept', Token__c=key);
        if (key == 'abcdef') row.Name = null;
        String outcome = 'ok';
        try {
            if (route == 'stmt') { upsert row RidgeKey__c.Token__c; }
            else if (route == 'default') { Database.upsert(row, RidgeKey__c.Token__c); }
            else { Database.upsert(row, RidgeKey__c.Token__c, true); }
        } catch (DmlException failure) {
            outcome = String.valueOf(failure.getDmlType(0)) + ':' + failure.getDmlMessage(0);
        } catch (Exception failure) {
            outcome = failure.getTypeName() + ':' + failure.getMessage();
        }
        outcomes.add(route + ':' + key + ':' + outcome + ':trigger=' + RidgeProbeState.visits);
    }
}
outcomes.add('stored=' + [SELECT COUNT() FROM RidgeKey__c]);
System.assert(false, 'RIDGE|' + JSON.serialize(outcomes));
