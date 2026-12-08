@IsTest(SeeAllData=false)
private class EmailRecipientLookupTest {
    @IsTest static void computed() {
        Map<String, Object> request = new Map<String, Object>{'recipientPrimary' => UserInfo.getUserEmail()};
        String suffix = 'Primary';
        String selected = (String)request.get('recipient' + suffix);
        observe(selected);
    }

    @IsTest static void literal() {
        Map<String, Object> request = new Map<String, Object>{'recipientPrimary' => UserInfo.getUserEmail()};
        String selected = (String)request.get('recipientPrimary');
        observe(selected);
    }

    @IsTest static void missing() {
        Map<String, Object> request = new Map<String, Object>{'recipientPrimary' => UserInfo.getUserEmail()};
        String selected = (String)request.get('recipientMissing');
        observe(selected);
    }

    private static void observe(String selected) {
        String email = UserInfo.getUserEmail();
        List<String> row = new List<String>{
            'sourcePresent=' + !String.isBlank(email),
            'selectedNull=' + (selected == null),
            'selectedMatches=' + (selected == email)
        };

        Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
        message.setToAddresses(new String[]{selected});
        message.setSubject('Example');
        message.setPlainTextBody('Example');
        String[] recipients = message.getToAddresses();
        row.add('addresses=' + recipients.size());
        if (!recipients.isEmpty()) {
            row.add('addressNull=' + (recipients[0] == null));
            row.add('addressMatches=' + (recipients[0] == email));
        }

        Messaging.SendEmailResult[] outcomes = Messaging.sendEmail(
            new Messaging.SingleEmailMessage[]{message}, false);
        row.add('outcomes=' + outcomes.size());
        row.add('success=' + outcomes[0].isSuccess());
        Messaging.SendEmailError[] errors = outcomes[0].getErrors();
        row.add('errors=' + errors.size());
        for (Messaging.SendEmailError err : errors) {
            row.add('status=' + err.getStatusCode());
            row.add('message=' + err.getMessage());
            row.add('fields=' + String.valueOf(err.getFields()));
        }
        // Carry the staged observations out through the named test result.
        System.assert(false, 'RECIPIENT_ROW|' + String.join(row, '|'));
    }
}
