@IsTest
private class StandardInsertProbe {
    @IsTest static void probe() {
        SObject session = Schema.getGlobalDescribe().get('MessagingSession').newSObject();
        session.put('Status', 'Waiting');
        Database.SaveResult result = Database.insert(session, false);
        List<String> errors = new List<String>();
        for (Database.Error error : result.getErrors()) {
            errors.add(String.valueOf(error.getStatusCode()) + '[' + String.join(error.getFields(), ',') + ']');
        }
        Map<String,String> observations = new Map<String,String>{
            'status_waiting' => result.isSuccess() ? 'SUCCESS' : String.join(errors, '+')
        };
        System.assert(false, 'CAPTURE|' + JSON.serialize(observations));
    }
}
