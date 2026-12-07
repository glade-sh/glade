public class NRvPrivacy implements Queueable, Schedulable, Database.Batchable<Integer> {
    public static void observe(String routeLabel) {
        Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();
        for (String objectName : new List<String>{'Account', 'AFixtureMissingObject__c', 'PrivacyRTBFRequest'}) {
            Schema.SObjectType objectType = objects.get(objectName);
            System.debug(LoggingLevel.ERROR, 'INT6|privacy|' + routeLabel + '|' + objectName
                + '|contains=' + objects.containsKey(objectName) + '|lookup=' + (objectType != null));
        }
    }
    @future public static void fromFuture() {
        observe('future');
    }
    public void execute(QueueableContext ctx) {
        observe('queueable');
    }
    public void execute(SchedulableContext ctx) {
        observe('scheduled');
    }
    public Iterable<Integer> start(Database.BatchableContext ctx) {
        observe('batch-start');
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext ctx, List<Integer> items) {
        observe('batch-execute');
    }
    public void finish(Database.BatchableContext ctx) {
        observe('batch-finish');
    }
}
