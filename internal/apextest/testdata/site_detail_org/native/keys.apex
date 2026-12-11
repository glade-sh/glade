Site root = [SELECT Id FROM Site WHERE Name = 'SyntheticRoot'];
String fullId = String.valueOf(root.Id);
String shortId = fullId.substring(0, 15);
String fakeId = '0DM000000000000';
List<SiteDetail> shortKey = [SELECT DurableId FROM SiteDetail WHERE DurableId = :shortId];
List<SiteDetail> fullKey = [SELECT DurableId FROM SiteDetail WHERE DurableId = :fullId];
List<SiteDetail> missing = [SELECT DurableId FROM SiteDetail WHERE DurableId = :fakeId];
System.debug('GLADEKEY|' + shortKey.size() + '|' + fullKey.size() + '|' + missing.size());
