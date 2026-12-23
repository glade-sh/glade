Integer n = [SELECT COUNT() FROM Widget__c];
Integer s = [SELECT COUNT() FROM Widget__Share];
System.debug('OBS|declared|' + n + '|' + s);
