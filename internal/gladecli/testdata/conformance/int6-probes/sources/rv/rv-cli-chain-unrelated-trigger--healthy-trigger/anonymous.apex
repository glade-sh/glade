Savepoint point = Database.setSavepoint();
try {
    Contact item = new Contact(LastName = 'RV fixture');
    Database.SaveResult outcome = Database.insert(item, false);
    if (outcome.isSuccess()) {
        item = [SELECT Description FROM Contact WHERE Id = :item.Id];
        System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-chain-unrelated-trigger|trigger|ok|' + item.Description);
    } else {
        Database.Error first = outcome.getErrors()[0];
        System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-chain-unrelated-trigger|trigger|failed|' + first.getStatusCode());
    }
} catch (Exception failure) {
    System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-chain-unrelated-trigger|trigger|exception|' + failure.getTypeName());
} finally {
    Database.rollback(point);
}
