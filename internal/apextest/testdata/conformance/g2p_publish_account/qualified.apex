Account row = new Account();
row.Name = 'Birch Lantern';
List<SObject> batch = new List<SObject>{row};
String observed;
try {
    Database.SaveResult[] results = System.EventBus.publish(batch);
    observed = 'returned=' + results[0].isSuccess();
    if (!results[0].isSuccess()) {
        observed += ':' + results[0].getErrors()[0].getStatusCode();
    }
} catch (Exception error) {
    observed = 'caught=' + error.getTypeName() + ': ' + error.getMessage();
}
