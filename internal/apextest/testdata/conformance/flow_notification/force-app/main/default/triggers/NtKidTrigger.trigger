trigger NtKidTrigger on NtKid__c (before insert) { for (NtKid__c k : Trigger.new) k.Seen__c = 'ran'; }
