trigger RunItem on RunItem__c (before insert, before update) {
    for (RunItem__c item : Trigger.new) item.Code__c = item.Name;
}
