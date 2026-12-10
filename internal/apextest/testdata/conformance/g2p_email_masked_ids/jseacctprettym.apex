String out;
try {
    Account a = new Account(Name='G2PSyn'); insert a;
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setToAddresses(new List<String>{a.Id});
    List<Messaging.SendEmailResult> rs = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, false);
    out = JSON.serializePretty(rs[0].getErrors()).replace(String.valueOf(a.Id), '<ID>');
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
