List<String> outcomes = new List<String>();
for (AccessLevel mode : new List<AccessLevel>{AccessLevel.USER_MODE, AccessLevel.SYSTEM_MODE}) {
    for (Boolean atomic : new List<Boolean>{true, false}) {
        for (String key : new List<String>{'short', 'abcdef'}) {
            RidgeProbeState.visits = 0;
            RidgeKey__c row = new RidgeKey__c(Name='accept', Token__c=key);
            if (key == 'abcdef') row.Name = null;
            String outcome;
            try {
                Database.UpsertResult[] results = Database.upsert(new List<RidgeKey__c>{row}, RidgeKey__c.Token__c, atomic, mode);
                outcome = RidgeProbeState.resultOf(results[0]);
            } catch (DmlException failure) {
                outcome = String.valueOf(failure.getDmlType(0)) + ':' + failure.getDmlMessage(0);
            } catch (Exception failure) {
                outcome = failure.getTypeName() + ':' + failure.getMessage();
            }
            outcomes.add('atomic=' + atomic + ':' + key + ':' + outcome + ':trigger=' + RidgeProbeState.visits);
        }
    }
}
outcomes.add('stored=' + [SELECT COUNT() FROM RidgeKey__c]);
System.assert(false, 'RIDGE|' + JSON.serialize(outcomes));
