for (String name : new List<String>{'F6 Probe Blocked','F6 Probe Allowed','F6 Probe Empty'}) {
    Account change = [SELECT Id, IsPartner FROM Account WHERE Name=:name LIMIT 1];
    Id accountId = change.Id;
    Savepoint before = Database.setSavepoint();
    change.IsPartner = true;
    String outcome = 'saved';
    try {
        update change;
    } catch (DmlException e) {
        outcome = e.getTypeName() + '/' + e.getDmlStatusCode(0);
    }
    System.debug('F6ANON|' + name + '|' + outcome + '/' + [SELECT IsPartner FROM Account WHERE Id=:accountId].IsPartner);
    Database.rollback(before);
}
