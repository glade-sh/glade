insert new DepthProbe__c(Level__c = 1, Target__c = 15);
System.assert(false, 'P|depth|trigger|15|' + [SELECT COUNT() FROM DepthProbe__c]);
