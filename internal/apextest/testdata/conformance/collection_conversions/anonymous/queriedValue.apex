Map<Id, Account> taken = new Map<Id, SObject>([SELECT Id FROM Account]);
System.debug('got compiled');
