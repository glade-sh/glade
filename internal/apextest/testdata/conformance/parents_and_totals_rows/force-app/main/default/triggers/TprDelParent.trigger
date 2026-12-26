trigger TprDelParent on TprDelP__c (before update, after update, before delete, after delete, after undelete) {
    if (TprDel.active) {
        String s = 'parent ' + (Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isUpdate ? 'update' : Trigger.isDelete ? 'delete' : 'undelete') + ' x' + Trigger.size;
        if (Trigger.isUpdate) s += ' R ' + Trigger.old[0].get('R__c') + '>' + Trigger.new[0].get('R__c') + ' note ' + Trigger.old[0].get('Note__c') + '>' + Trigger.new[0].get('Note__c');
        TprLog.add(s);
        if (Trigger.isUpdate && Trigger.isBefore) for (TprDelP__c p : Trigger.new) { p.Note__c = 'changed'; if (TprDel.refuse) p.addError('refused'); }
    }
}