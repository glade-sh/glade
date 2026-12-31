trigger FmDetRun on FmDet__c (before insert, before update, after insert, after update) {
    if (!FmState.active) return;
    List<String> s = new List<String>();
    for (Integer i = 0; i < Trigger.size; i++) s.add(Trigger.isInsert ? '' + Trigger.new[i].Amount__c : Trigger.old[i].Amount__c + '>' + Trigger.new[i].Amount__c);
    String q = Trigger.isAfter ? '{' + FmState.stored() + '}' : '';
    FmState.log.add('Det' + (Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : 'U') + '[' + String.join(s, ' ') + ']' + q);
}
