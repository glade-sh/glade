List<SObject> batch = new List<SObject>{new Account(Name='Alder Lattice')};
String observed;
try {
    Database.SaveResult[] results = EventBus.publish(batch);
    observed = 'returned=' + results[0].isSuccess();
    if (!results[0].isSuccess()) {
        observed += ':' + results[0].getErrors()[0].getStatusCode();
    }
} catch (Exception error) {
    observed = 'caught=' + error.getTypeName() + ': ' + error.getMessage();
}
