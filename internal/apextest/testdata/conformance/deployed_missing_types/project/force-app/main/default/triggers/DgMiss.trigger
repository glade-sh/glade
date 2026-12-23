trigger DgMiss on Zed__c (before insert) {
  for (Zed__c z : Trigger.new) { z.Name = 'a'; }
  Integer i = 'x';
}
