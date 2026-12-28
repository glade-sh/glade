trigger BxCon on Contact (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    Bx.run('C');
}
