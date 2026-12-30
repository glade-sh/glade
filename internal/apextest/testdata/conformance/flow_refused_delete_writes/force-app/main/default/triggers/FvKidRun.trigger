trigger FvKidRun on FvKid__c (before update, after update, before delete, after delete) {
    FvState.add(Trigger.isDelete ? 'KD' : 'KU', Trigger.isBefore, Trigger.size);
    if (Trigger.isDelete && Trigger.isBefore) for (FvKid__c k : Trigger.old) if (k.Name.startsWith('bad')) k.addError('trigger refuses the child');
}
