String key = 'TEST-FUTURE-2-__A__';
Test.startTest();
FutureEnqueue__A__.submit(key, 2);
Test.stopTest();
List<Account> parents = [SELECT Description FROM Account WHERE Name = :key];
String children = key + '-%';
obs = (parents.isEmpty() ? 'NOREC' : parents[0].Description) + '|' + [SELECT COUNT() FROM Account WHERE Name LIKE :children];
