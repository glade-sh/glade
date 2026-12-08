@IsTest
private class Juniper35UserTargetallOrNoneTest {
    @IsTest static void observe() {
        List<String> outcome = new List<String>();
        try {
            Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
            msg.setSubject('Juniper'); msg.setPlainTextBody('Alder');
            msg.setTargetObjectId(UserInfo.getUserId());

            Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, true)[0];
            outcome.add('success=' + result.isSuccess());
            for (Messaging.SendEmailError err : result.getErrors()) {
                outcome.add('status=' + err.getStatusCode());
                List<String> fields = err.getFields();
                if (fields != null) {
                    for (Integer idx = 0; idx < fields.size(); idx++) {
                        if (fields[idx] != null && fields[idx].length() >= 15 && fields[idx].length() <= 18) {
                            try { Id fieldId = (Id)fields[idx]; fields[idx] = '<record-id>'; } catch (Exception ignored) {}
                        }
                    }
                }
                outcome.add('fields=' + String.valueOf(fields));
            }
        } catch (Exception fault) {
            outcome.add(fault.getTypeName() + ': ' + fault.getMessage());
        }
        System.assert(false, 'JUNIPER_OBSERVE|' + JSON.serialize(outcome));
    }
}
