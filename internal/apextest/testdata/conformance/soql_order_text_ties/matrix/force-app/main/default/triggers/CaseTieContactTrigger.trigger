trigger CaseTieContactTrigger on Contact (after insert) {
    if (CaseTieTriggerState.ids != null) {
        CaseTieTriggerState.seen = CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name', CaseTieTriggerState.ids)
            + ' desc=' + CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC', CaseTieTriggerState.ids);
    }
}
