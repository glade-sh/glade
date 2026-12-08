Savepoint initial = Database.setSavepoint();
List<String> results = new List<String>();
for (String width : new List<String>{'0Z4000000000001', '0Z4000000000001CAA'}) {
    Id ref = (Id)width;
    Database.SaveResult sr = Database.insert(new JuniperRow__c(Name='single', Parent__c=ref), false);
    if (sr.isSuccess()) {
        results.add('db' + width.length() + ' OK');
    } else {
        Database.Error e = sr.getErrors()[0];
        results.add('db' + width.length() + ' ' + e.getStatusCode() + ' ' +
            JSON.serialize(e.getFields()) + ' ' + e.getMessage());
    }
    try {
        insert new JuniperRow__c(Name='statement', Parent__c=ref);
        results.add('stmt' + width.length() + ' OK');
    } catch (DmlException e) {
        results.add('stmt' + width.length() + ' ' + e.getDmlType(0) + ' ' +
            JSON.serialize(e.getDmlFieldNames(0)) + ' ' + e.getDmlMessage(0));
    }
}

Integer start = [SELECT COUNT() FROM JuniperRow__c];
for (Boolean allRows : new List<Boolean>{false, true}) {
    try {
        Database.SaveResult[] rows = Database.insert(new List<JuniperRow__c>{
            new JuniperRow__c(Name='valid'),
            new JuniperRow__c(Name='invalid', Parent__c='0Z4000000000001'),
            new JuniperRow__c(Name='valid2')
        }, allRows);
        for (Database.SaveResult r : rows) {
            results.add('bulk' + allRows + ' ' +
                (r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode())));
        }
    } catch (DmlException e) {
        results.add('bulk' + allRows + ' ' + e.getDmlIndex(0) + ' ' + e.getDmlType(0));
    }
    Integer nowCount = [SELECT COUNT() FROM JuniperRow__c];
    results.add('count' + allRows + ' ' + (nowCount - start));
    start = nowCount;
}
Database.rollback(initial);
System.debug('F22=' + JSON.serialize(results) + '=END');
