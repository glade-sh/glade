List<String> labels = new List<String>{'null', 'Order', 'order', 'ORDER', 'unlisted', 'Other'};
List<String> values = new List<String>{null, 'Order', 'order', 'ORDER', 'Apricot Lantern', 'Other'};
for (Integer i = 0; i < values.size(); i++) {
    try {
        Database.SaveResult result = Database.insert(
            new FinanceTransaction(ReferenceEntityType = values[i]), false);
        if (result.isSuccess()) {
            System.debug('R5G2|12|' + labels[i] + '|success');
        }
        for (Database.Error error : result.getErrors()) {
            System.debug('R5G2|12|' + labels[i] + '|' + error.getStatusCode()
                + '|' + JSON.serialize(error.getFields()) + '|' + error.getMessage());
        }
    } catch (Exception error) {
        System.debug('R5G2|12|' + labels[i] + '|exception|' + error.getTypeName() + '|' + error.getMessage());
    }
}
Savepoint beforeControl = Database.setSavepoint();
try {
    Datetime atTime = Datetime.newInstanceGMT(2026, 1, 1, 0, 0, 0);
    Database.SaveResult result = Database.insert(new FinanceTransaction(
        ReferenceEntityType = 'Other', TotalAmountWithTax = 1,
        TransactionDate = atTime, EffectiveDate = atTime), false);
    if (result.isSuccess()) System.debug('R5G2|12|Other-complete|success');
    for (Database.Error error : result.getErrors()) {
        System.debug('R5G2|12|Other-complete|' + error.getStatusCode()
            + '|' + JSON.serialize(error.getFields()) + '|' + error.getMessage());
    }
} finally {
    Database.rollback(beforeControl);
}
