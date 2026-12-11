insert new DepthProbe__c(Level__c = 1, Target__c = 5);
System.assert(false, 'P|depth|trigger|5|' + [SELECT COUNT() FROM DepthProbe__c]);
