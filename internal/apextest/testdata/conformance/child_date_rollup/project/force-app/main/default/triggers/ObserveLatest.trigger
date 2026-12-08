trigger ObserveLatest on ProbeChild__c (after update) {
    Id parentId = Trigger.new[0].ProbeParent__c;
    AggregateResult result = [
        SELECT MAX(Ready__c) latest FROM ProbeChild__c
        WHERE ProbeParent__c = :parentId AND Weight__c > 0
    ];
    update new ProbeParent__c(Id = parentId, ObservedLatest__c = (Datetime) result.get('latest'));
}
