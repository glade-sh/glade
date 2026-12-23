List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) AND Amount > 0) OR Name = 'x'];
System.debug('OBS compiled rows=' + rows.size());
