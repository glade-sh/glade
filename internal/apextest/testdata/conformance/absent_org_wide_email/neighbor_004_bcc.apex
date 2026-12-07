Savepoint sp = Database.setSavepoint();
Messaging.SingleEmailMessage m = new Messaging.SingleEmailMessage();
m.setOrgWideEmailAddressId('0D2' + '000000000001');
m.setToAddresses(new String[]{'probe@example.invalid'});
m.setBccAddresses(new String[]{'neighbor@example.invalid'});
m.setSubject('Synthetic probe');
m.setPlainTextBody('Synthetic probe');
try { Messaging.SendEmailResult[] r = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{m}, false); System.debug('NEIGHBOR_RESULT=' + r[0].isSuccess() + ':' + (r[0].getErrors().isEmpty() ? 'NONE' : String.valueOf(r[0].getErrors()[0].getStatusCode()))); } catch (Exception e) { System.debug('NEIGHBOR_EXCEPTION=' + e.getTypeName()); }
Database.rollback(sp);
