insert new DepthProbe__c(Level__c = 1, Target__c = 16);
System.assert(false, 'P|depth|trigger|16|' + [SELECT COUNT() FROM DepthProbe__c]);
