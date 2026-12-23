List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE Name = 'x' OR (Amount > 0 AND Id IN (SELECT OpportunityId FROM OpportunityContactRole))];
System.debug('OBS compiled rows=' + rows.size());
