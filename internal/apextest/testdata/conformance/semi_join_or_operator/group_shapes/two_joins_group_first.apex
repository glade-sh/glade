List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'x') AND AccountId IN (SELECT Id FROM Account WHERE Name != null)];
System.debug('OBS compiled rows=' + rows.size());
