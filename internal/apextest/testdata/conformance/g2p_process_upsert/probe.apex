List<String> observations = new List<String>();
insert new List<AlderEntry__c>{
    new AlderEntry__c(Name='Seed A', Key__c='shared'),
    new AlderEntry__c(Name='Seed B', Key__c='shared')
};
for (String scenario : new List<String>{'accepted','process','ambiguous','missing'}) {
    Savepoint sp = Database.setSavepoint();
    List<AlderEntry__c> rows = new List<AlderEntry__c>();
    if (scenario == 'ambiguous' || scenario == 'missing') {
        rows.add(new AlderEntry__c(Name='First', Key__c=scenario == 'missing' ? null : 'shared'));
    }
    if (scenario != 'accepted') {
        rows.add(new AlderEntry__c(Name='Reject', Stage__c='bad', Key__c='bad'));
    }
    rows.add(new AlderEntry__c(Name='Keep', Key__c='good'));
    Database.UpsertResult[] results = Database.upsert(rows, AlderEntry__c.Fields.Key__c, false);
    List<String> persisted = new List<String>();
    Map<Id,String> names = new Map<Id,String>();
    for (AlderEntry__c saved : [SELECT Id, Name FROM AlderEntry__c ORDER BY Name]) {
        persisted.add(saved.Name);
        names.put(saved.Id, saved.Name);
    }
    List<String> outcomes = new List<String>();
    for (Database.UpsertResult item : results) {
        List<String> errors = new List<String>();
        for (Database.Error problem : item.getErrors()) {
            errors.add(String.valueOf(problem.getStatusCode()));
        }
        outcomes.add(item.isSuccess() + '/' + item.isCreated() + '/' + names.get(item.getId()) + '/' + String.join(errors,','));
    }
    observations.add(scenario + '=' + String.join(outcomes,'|') + '=' + String.join(persisted,','));
    Database.rollback(sp);
}
System.assert(false,'ALDER:' + String.join(observations,';'));
