String r;
try { r = String.valueOf(Database.countQuery('SELECT COUNT() FROM Ghost__c')); } catch (Exception e) { r = e.getTypeName() + ':' + e.getMessage(); }
System.debug('OBS|dynamic|' + r);
