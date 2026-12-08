String templateValue = 'bad';
String body = 'Example body';
Boolean conflicts = templateValue != null && body != null;
Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
message.setHtmlBody(body);
String stage = 'setTemplateId';
String outcome;
try {
    message.setTemplateId(templateValue);
    stage = 'getTemplateId';
    outcome = stage + '|' + message.getTemplateId();
} catch (Exception ex) {
    outcome = stage + '|' + ex.getTypeName() + '|' + ex.getMessage();
}
System.debug('OBS|guard=' + conflicts + '|' + outcome);
