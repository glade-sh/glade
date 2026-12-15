@IsTest private class G2PPubList50 {

    private static String one(Database.SaveResult result) {
        List<String> errors = new List<String>();
        for (Database.Error problem : result.getErrors()) {
            errors.add(String.valueOf(problem.getStatusCode()) + '|' + problem.getMessage());
        }
        return String.valueOf(result.isSuccess()) + '|' +
            String.valueOf(result.getId() == null) + '|' + String.join(errors, ',');
    }

    private static String many(List<Database.SaveResult> results) {
        List<String> observed = new List<String>();
        for (Database.SaveResult result : results) observed.add(one(result));
        return String.join(observed, ' / ');
    }

    @IsTest static void probe() {
        Map<String,String> vals = new Map<String,String>();
        try {
            vals.put('emptyList', many(EventBus.publish(new List<BatchApexErrorEvent>())));
        } catch (Exception ex) {
            vals.put('emptyList', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('concreteList', many(EventBus.publish(new List<BatchApexErrorEvent>{new BatchApexErrorEvent(), new BatchApexErrorEvent(Message='synthetic failure', ExceptionType='Example.Failure')})));
        } catch (Exception ex) {
            vals.put('concreteList', ex.getTypeName() + '|' + ex.getMessage());
        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
