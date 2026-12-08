trigger ContactPhaseTrace on Contact (before insert, after insert) {
    PhaseTape.phases.add('Contact.' + (Trigger.isBefore ? 'before' : 'after') + ':' + Trigger.size);
}
