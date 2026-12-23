List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id NOT IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'x') AND Name != null];
System.debug('OBS compiled rows=' + rows.size());
