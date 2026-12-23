List<Account> rows = [SELECT Id, (SELECT Id FROM Opportunities WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole)) OR StageName = 'x') FROM Account];
System.debug('OBS compiled rows=' + rows.size());
