List<String> outcome = new List<String>();
try {
    Account row = new Account(Name='Juniper'); insert row; Id recipient = row.Id;
    Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
    msg.setSubject('Juniper'); msg.setPlainTextBody('Alder');
    msg.setToAddresses(new List<String>{String.valueOf(recipient)});

    Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, false)[0];
    for (Messaging.SendEmailError err : result.getErrors()) outcome.add(JSON.serializePretty(err, true));
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
