String out;
try {
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setToAddresses(new List<String>{'synthetic.g2p@example.com'});
    List<Messaging.SendEmailResult> rs = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, false);
    out = JSON.serialize(new Map<String,Object>{'k' => rs[0]});
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
