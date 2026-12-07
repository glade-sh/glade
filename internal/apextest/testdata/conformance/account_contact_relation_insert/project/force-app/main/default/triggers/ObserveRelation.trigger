trigger ObserveRelation on AccountContactRelation (before insert, after insert) {
    System.debug('OBS Relation ' + Trigger.isBefore + ' ' + Trigger.size + ' ' + Trigger.new[0].IsDirect);
}