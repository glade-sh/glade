List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (AccountId IN (SELECT Id FROM Account WHERE Name != null) OR StageName = 'x') AND Name != null];
System.debug('OBS compiled rows=' + rows.size());
