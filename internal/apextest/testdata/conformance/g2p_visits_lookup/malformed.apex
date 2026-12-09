List<String> outcomes = new List<String>();
for (String ref : new List<String>{'0Z4000000000001CAA','0Z4000000000001AAA','0Z4000100000001','0Z40000000000!1',null}) {
    try {
        Database.SaveResult r = Database.insert(new JuniperRow__c(Name='Visit validation',Parent__c=(Id)ref),false);
        if (r.isSuccess()) {
    outcomes.add('OK');
} else {
    Database.Error e = r.getErrors()[0];
    outcomes.add(e.getStatusCode()+'|'+JSON.serialize(e.getFields())+'|'+e.getMessage());
}
    } catch (Exception e) {
        outcomes.add(e.getTypeName()+'|'+e.getMessage());
    }
}