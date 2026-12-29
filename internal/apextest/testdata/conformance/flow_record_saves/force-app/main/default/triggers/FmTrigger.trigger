trigger FmTrigger on FmTrig__c (before update, after update) {
    if (Trigger.isBefore) { FmLog.before++; List<String> o = new List<String>(); for (FmTrig__c r : Trigger.new) { FmTrig__c p = Trigger.oldMap.get(r.Id); r.Runs__c = (r.Runs__c == null ? 0 : r.Runs__c) + 1; o.add(r.Name + ' A ' + p.A__c + '>' + r.A__c + ' B ' + p.B__c + '>' + r.B__c); } FmLog.runs.add('{' + String.join(o, ', ') + '}'); }
    else FmLog.after++;
}
