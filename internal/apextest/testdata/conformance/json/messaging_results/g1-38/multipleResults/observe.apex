List<String> outcome = new List<String>();
try {
    Messaging.SingleEmailMessage first = new Messaging.SingleEmailMessage();
    first.setSubject('Juniper'); first.setPlainTextBody('Alder');
    first.setTargetObjectId(UserInfo.getUserId());
    Messaging.SingleEmailMessage second = new Messaging.SingleEmailMessage();
    second.setSubject('Alder'); second.setPlainTextBody('Juniper');
    second.setToAddresses(new List<String>{'not-an-email', null});
    Messaging.SendEmailResult[] results = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{first, second}, false);
    outcome.add(JSON.serialize(results));
} catch (Exception fault) {
    outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
}
System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
