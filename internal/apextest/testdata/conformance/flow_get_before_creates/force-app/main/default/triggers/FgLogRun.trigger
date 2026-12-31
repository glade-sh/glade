trigger FgLogRun on FgLog__c (before insert) {
    FgState.log.add('I' + Trigger.size + (Trigger.size == 0 ? '' : '(' + Trigger.new[0].Kind__c + ')'));
    Integer n = [SELECT COUNT() FROM FgLog__c WHERE Name = 'nobody'];
    for (FgLog__c l : Trigger.new) if (l.Name.startsWith('bad')) l.addError('refused by trigger');
}
