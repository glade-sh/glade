public class RvPeAlternateTestSupport {
    public static void triggerLog(String shape) {
        String flowKey = shape + '-flow';
        Integer visible = [SELECT COUNT() FROM RvPeLog__c WHERE Name = :flowKey];
        insert new RvPeLog__c(Name=shape + '-trigger-saw-flow-' + visible);
    }
}
