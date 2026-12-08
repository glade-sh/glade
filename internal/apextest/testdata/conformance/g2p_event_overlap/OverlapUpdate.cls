public without sharing class OverlapUpdate {
    public static void publish(String tag) {
        insert new Probe__c(Name = tag);
        System.assert(EventBus.publish(new Evt__e(Note__c = tag)).isSuccess());
    }

    @future public static void run(String tag) {
        Probe__c row = [SELECT Id FROM Probe__c WHERE Name = :tag];
        Long selectedAt = DateTime.now().getTime();
        while (DateTime.now().getTime() - selectedAt < 8000) {}
        Long updateAt = DateTime.now().getTime();
        String outcome = 'success';
        try {
            Database.update(new Probe__c(Id = row.Id, Name = 'n2'), AccessLevel.USER_MODE);
        } catch (DmlException e) {
            outcome = e.getTypeName() + '|' + e.getMessage().replace(String.valueOf(row.Id), '<recordId>');
        }
        insert new Account(Name = 'future-' + tag, Description = JSON.serialize(new Map<String,Object>{
            'selected' => selectedAt, 'attempt' => updateAt, 'complete' => DateTime.now().getTime(),
            'user' => UserInfo.getUserType(), 'future' => System.isFuture(), 'outcome' => outcome
        }));
    }

    public static void cleanup(String tag, String mode) {
        Probe__c row = [SELECT Id FROM Probe__c WHERE Name = :tag];
        Savepoint sp = Database.setSavepoint();
        delete row;
        if (mode == 'purge') { System.assert(Database.emptyRecycleBin(row).isSuccess()); }
        Long afterDelete = DateTime.now().getTime();
        while (DateTime.now().getTime() - afterDelete < 6000) {}
        if (mode == 'rollback') { Database.rollback(sp); }
        insert new Account(Name = 'cleanup-' + tag, Description = JSON.serialize(new Map<String,Object>{
            'deleted' => afterDelete, 'finish' => DateTime.now().getTime()
        }));
    }
}
