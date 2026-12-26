trigger TprDelChild on TprDelC__c (before delete, after delete, after undelete) {
    if (TprDel.active) TprLog.add('child ' + (Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isDelete ? 'delete' : 'undelete') + ' x' + Trigger.size);
}