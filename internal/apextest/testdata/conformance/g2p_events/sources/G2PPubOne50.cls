@IsTest private class G2PPubOne50 {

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
        try {
            vals.put('empty', one(EventBus.publish(new BatchApexErrorEvent())));
        } catch (Exception ex) {
            vals.put('empty', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('populated', one(EventBus.publish(new BatchApexErrorEvent(Message='synthetic failure', ExceptionType='Example.Failure'))));
        } catch (Exception ex) {
            vals.put('populated', ex.getTypeName() + '|' + ex.getMessage());
        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
