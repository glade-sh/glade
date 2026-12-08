@IsTest private class DuplicateSetProbe {
    @IsTest static void missingRule() {
        DuplicateRule rule = [SELECT Id FROM DuplicateRule LIMIT 1];
        Database.SaveResult result = Database.insert(new DuplicateRecordSet(), false);
        insert new DuplicateRecordSet(DuplicateRuleId = rule.Id);
        observe(result, true);
    }

    @IsTest static void clearedRule() {
        DuplicateRule rule = [SELECT Id FROM DuplicateRule LIMIT 1];
        DuplicateRecordSet records = new DuplicateRecordSet(DuplicateRuleId = rule.Id);
        insert records;
        observe(Database.update(new DuplicateRecordSet(Id = records.Id, DuplicateRuleId = null), false), false);
    }

    private static void observe(Database.SaveResult result, Boolean captureFields) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            if (captureFields) {
                observation.put('fields', err.getFields());
            }
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
