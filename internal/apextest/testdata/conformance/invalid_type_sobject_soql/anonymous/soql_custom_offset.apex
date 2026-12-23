Integer n =
    [SELECT COUNT() FROM Ghost__c WHERE Name = null];
System.debug(n);
