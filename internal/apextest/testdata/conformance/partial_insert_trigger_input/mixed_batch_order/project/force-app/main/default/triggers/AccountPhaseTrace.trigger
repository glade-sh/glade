trigger AccountPhaseTrace on Account (before insert, after insert) {
    PhaseTape.phases.add('Account.' + (Trigger.isBefore ? 'before' : 'after') + ':' + Trigger.size);
}
