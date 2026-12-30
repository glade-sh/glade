trigger FzKidRun on FzKid__c (before update, after update, before delete, after delete) {
    FzState.add(Trigger.isDelete ? 'KD' : 'KU', Trigger.isBefore, Trigger.size);
    if (Trigger.isBefore) for (FzKid__c k : Trigger.old) { if (k.Name.startsWith('boom')) throw new FzState.BoomException('trigger throws'); if (Trigger.isDelete && k.Name.startsWith('bad')) k.addError('trigger refuses the child'); }
}
