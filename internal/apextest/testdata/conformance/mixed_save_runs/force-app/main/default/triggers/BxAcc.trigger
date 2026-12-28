trigger BxAcc on Account (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    Bx.run('A');
}
