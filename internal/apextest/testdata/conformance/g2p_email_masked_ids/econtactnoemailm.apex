String out;
try {
    Contact c = new Contact(LastName='G2PSyn'); insert c;
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setToAddresses(new List<String>{c.Id});
    List<Messaging.SendEmailResult> rs = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, false);
    out = JSON.serialize(new Map<String,Object>{'success' => rs[0].isSuccess(), 'errors' => rs[0].getErrors()});
    out = out.replace(String.valueOf(c.Id), '<ID>');
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
