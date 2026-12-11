trigger TT on Account (before update, after update) {
    List<LG__c> l = new List<LG__c>();
    for (Account a : Trigger.new) { if (a.Name == 'RA') { l.add(new LG__c(Name = 'x', Tag__c = (Trigger.isBefore ? 'B' : 'A') + Trigger.new.size())); } }
    if (Trigger.isAfter && !l.isEmpty() && l.size() < 0) { insert l; }
    if (!l.isEmpty()) { insert l; }
}
