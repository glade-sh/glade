trigger BxRel on AccountContactRelation (before insert, before update, before delete, after insert, after update, after delete, after undelete) {
    Bx.run('R');
}
