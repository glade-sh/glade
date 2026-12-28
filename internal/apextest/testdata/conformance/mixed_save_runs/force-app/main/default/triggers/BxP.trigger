trigger BxP on Bx_P__c (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    Bx.run('P');
}
