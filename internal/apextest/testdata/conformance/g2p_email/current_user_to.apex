Savepoint sp = Database.setSavepoint();
Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
m.setTargetObjectId(UserInfo.getUserId());
m.setToAddresses(new String[]{'probe@example.invalid'});
m.setSubject('Synthetic probe');
m.setPlainTextBody('Synthetic probe');
try {
    Messaging.SendEmailResult[] results = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false);
    System.debug('NEIGHBOR_RESULT=' + results[0].isSuccess() + ':' + (results[0].getErrors().isEmpty() ? 'NONE' : String.valueOf(results[0].getErrors()[0].getStatusCode())));
} catch (Exception e) { System.debug('NEIGHBOR_EXCEPTION=' + e.getTypeName()); }
Database.rollback(sp);
