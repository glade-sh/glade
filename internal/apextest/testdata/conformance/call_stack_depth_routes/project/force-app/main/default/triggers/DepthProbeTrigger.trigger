trigger DepthProbeTrigger on DepthProbe__c (after insert) {
    List<DepthProbe__c> next = new List<DepthProbe__c>();
    for (DepthProbe__c row : Trigger.new) {
        if (row.Level__c < row.Target__c) {
            next.add(new DepthProbe__c(Level__c = row.Level__c + 1, Target__c = row.Target__c));
        }
    }
    if (!next.isEmpty()) {
        insert next;
    }
}
