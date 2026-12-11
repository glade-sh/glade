String out;
try {
    Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
    m.setSubject('Synthetic'); m.setPlainTextBody('Synthetic');
    m.setTargetObjectId(UserInfo.getUserId()); m.setSaveAsActivity(false);
    List<Messaging.SendEmailResult> rs = Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{m}, false);
    out = String.valueOf(rs[0].isSuccess());
    for (Messaging.SendEmailError e : rs[0].getErrors()) { out += '|' + e.getStatusCode() + ':' + e.getMessage() + ':' + e.getFields(); }
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
