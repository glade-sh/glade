@IsTest
public without sharing class WispRunAsBody {
    public static String run() {
        List<SObject> parents = Database.query('SELECT Id FROM ApexClass ORDER BY Id LIMIT 2');
        List<SObject> rows = new List<SObject>();
        for (Id classId : new List<Id>{null, parents[0].Id, parents[1].Id}) {
            SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
            entry.put('ApexClassId', classId);
            rows.add(entry);
        }
        String outcome = 'SUCCESS';
        try {
            insert rows;
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0));
        }
        return outcome;
    }
}
