List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR AccountId IN (SELECT Id FROM Account WHERE Name != null)) AND Name != null];
System.debug('OBS compiled rows=' + rows.size());
