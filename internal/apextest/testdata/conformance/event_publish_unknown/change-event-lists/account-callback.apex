String out;
try {
    List<Account> records = new List<Account>{new Account(Name='Cobalt')};
    List<Database.SaveResult> sent = EventBus.publish(records, new Callback());
    out = sent.isEmpty() ? 'empty result' : String.valueOf(sent[0].isSuccess()) + ':' +
        (sent[0].getErrors().isEmpty() ? 'NONE' : String.valueOf(sent[0].getErrors()[0].getStatusCode()));
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
