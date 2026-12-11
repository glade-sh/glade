List<Contact> people = [SELECT Id, DoNotCall FROM Contact WHERE DoNotCall = true LIMIT 1];
System.debug('P|fls|donotcall_soql|' + people.size());
