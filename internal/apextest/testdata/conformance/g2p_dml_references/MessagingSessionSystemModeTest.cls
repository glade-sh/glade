@IsTest
private class MessagingSessionSystemModeTest {
    private static String observe(SObject record) {
        Database.SaveResult result = Database.insert(record, false, AccessLevel.SYSTEM_MODE);
        if (result.isSuccess()) return 'SUCCESS';
        List<String> errors = new List<String>();
        for (Database.Error error : result.getErrors()) {
            List<String> fields = error.getFields();
            if (fields == null) fields = new List<String>();
            errors.add(String.valueOf(error.getStatusCode()) + '[' + String.join(fields, ',') + ']');
        }
        return String.join(errors, '+');
    }

    @IsTest static void emptySession() {
        System.assert(false, 'CAPTURE|' + observe(new MessagingSession()));
    }

    @IsTest static void statusOnly() {
        System.assert(false, 'CAPTURE|' + observe(new MessagingSession(Status='Waiting')));
    }

    @IsTest static void validAccount() {
        System.assert(false, 'CAPTURE|' + observe(new Account(Name='System mode control')));
    }
}
