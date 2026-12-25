Set<Id> given = new Set<Id>();
Set<String> taken = new Set<String>();
List<Account> rows = [SELECT Id FROM Account WHERE Id IN :taken OR Name IN :given];
System.debug('got compiled');
