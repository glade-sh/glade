Account foreign = new Account(Name='Juniper wrong type');
insert foreign;
Id knownForeign = '003000000000001AAA';
for (Id reference : new List<Id>{foreign.Id, knownForeign}) {
    Database.SaveResult result = Database.insert(new JuniperRow__c(Name='Juniper child', Parent__c=reference), false);
    System.debug('G5=reference:' + reference);
    System.debug('G5=error:' + (result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode()) + ':' + JSON.serialize(result.getErrors()[0].getFields()) + ':' + result.getErrors()[0].getMessage()));
}
