Account row = new Account(Name='StandardSet Filter Scope');
Account excluded = new Account(Name='Unrelated Filter Scope');
insert new List<Account>{row, excluded};
String viewId = [SELECT Id FROM ListView WHERE SobjectType = 'Account' AND DeveloperName = 'GladeFilterIdProbe' LIMIT 1].Id;
Id filter = Id.valueOf(viewId.substring(0, 15));
Set<Id> seed = new Set<Id>{row.Id, excluded.Id};
ApexPages.StandardSetController sc = new ApexPages.StandardSetController(Database.getQueryLocator([SELECT Id, Name FROM Account WHERE Id IN :seed]));
sc.setFilterId(filter);
System.assert(false, 'R3G1=' + (sc.getFilterId().equals(viewId) ? 'canonical' : 'different') + ' / ' + sc.getResultSize());
