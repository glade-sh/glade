List<Contact> people = [SELECT Id, HasOptedOutOfEmail FROM Contact LIMIT 1];
System.debug('P|fls|optout_soql|' + people.size());
