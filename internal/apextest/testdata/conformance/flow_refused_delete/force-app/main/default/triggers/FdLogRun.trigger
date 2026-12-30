trigger FdLogRun on FdLog__c (before insert, after insert) {
    if (Trigger.isBefore) { FgState.log.add('B' + Trigger.size); Integer n = [SELECT COUNT() FROM FdLog__c WHERE Name = 'nobody']; for (FdLog__c l : Trigger.new) l.Count__c = FgState.counter; }
    else { FgState.log.add('A' + Trigger.size); FgState.counter += Trigger.size; }
}
