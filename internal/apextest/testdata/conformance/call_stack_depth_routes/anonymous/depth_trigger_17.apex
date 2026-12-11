insert new DepthProbe__c(Level__c = 1, Target__c = 17);
System.assert(false, 'P|depth|trigger|17|' + [SELECT COUNT() FROM DepthProbe__c]);
