@IsTest
private without sharing class QuartzMixedCaller implements System.Callable {
    public Object call(String action, Map<String, Object> args) {
        List<SObject> parents = Database.query('SELECT Id FROM ApexClass ORDER BY Id LIMIT 2');
        List<SObject> rows = new List<SObject>();
        for (Id classId : new List<Id>{null, parents[0].Id, parents[1].Id}) {
            SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
            entry.put('ApexClassId', classId);
            rows.add(entry);
        }
        insert rows;
        return null;
    }

    @IsTest static void probe() {
        String outcome = 'SUCCESS';
        try {
            QuartzRelay.relay(new QuartzMixedCaller());
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0));
        }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', outcome);
    }
}
