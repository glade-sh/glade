String out;
try {
    List<AccountChangeEvent> records = new List<AccountChangeEvent>{new AccountChangeEvent()};
    List<Database.SaveResult> sent = EventBus.publish(records, new Callback());
    Database.Error e = sent[0].getErrors()[0];
    out = String.valueOf(e.getStatusCode()) + '|' + e.getMessage() + '|' + JSON.serialize(e.getFields());
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
