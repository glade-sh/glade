List<String> outcomes = new List<String>();
for (String ref : new List<String>{'0Z4000000000001',null}) {
    Database.SaveResult r = Database.insert(new JuniperRow__c(Name='Visit probe',Parent__c=(Id)ref),false,AccessLevel.SYSTEM_MODE);
    if (r.isSuccess()) {
    outcomes.add('OK');
} else {
    Database.Error e = r.getErrors()[0];
    outcomes.add(e.getStatusCode()+'|'+JSON.serialize(e.getFields())+'|'+e.getMessage());
}
}