String out;
try {
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setToAddresses(new List<String>{'bad-to'});
    List<Messaging.SendEmailResult> rs = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, false);
    Wrap w = new Wrap(); w.e = rs[0].getErrors()[0];
    out = JSON.serialize(w);
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
