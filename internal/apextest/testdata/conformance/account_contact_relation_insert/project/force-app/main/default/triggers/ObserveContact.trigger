trigger ObserveContact on Contact (after insert) {
    Integer n = [SELECT count() FROM AccountContactRelation WHERE ContactId IN :Trigger.newMap.keySet()];
    System.debug('OBS Contact ' + Trigger.size + ' ' + n);
}