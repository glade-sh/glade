Account a = [SELECT Id, (SELECT Id FROM GladeMissingItems__r) FROM Account LIMIT 1];
System.debug(a.GladeMissingItems__r.size());
