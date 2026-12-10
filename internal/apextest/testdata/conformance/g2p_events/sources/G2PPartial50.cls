@IsTest private class G2PPartial50 {

    private static String one(Database.SaveResult result) {
        List<String> errors = new List<String>();
        for (Database.Error problem : result.getErrors()) {
            errors.add(String.valueOf(problem.getStatusCode()) + '|' + problem.getMessage());
        }
        return String.valueOf(result.isSuccess()) + '|' +
            String.valueOf(result.getId() == null) + '|' + String.join(errors, ',');
    }

    @IsTest static void probe() {
        Map<String,String> vals = new Map<String,String>();
        SObject blankEvent = new BatchApexErrorEvent();
        SObject filledEvent = new BatchApexErrorEvent(Message='synthetic failure', ExceptionType='Example.Failure');
        try {
            vals.put('empty', one(Database.insert(blankEvent, false)));
        } catch (Exception ex) {
            vals.put('empty', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('populated', one(Database.insert(filledEvent, false)));
        } catch (Exception ex) {
            vals.put('populated', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('invalidAccount', one(Database.insert(new Account(), false)));
        } catch (Exception ex) {
            vals.put('invalidAccount', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('validAccount', one(Database.insert(new Account(Name='G2P control'), false)));
        } catch (Exception ex) {
            vals.put('validAccount', ex.getTypeName() + '|' + ex.getMessage());
        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
