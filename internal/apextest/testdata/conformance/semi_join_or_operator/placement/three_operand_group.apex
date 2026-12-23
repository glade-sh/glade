List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won' OR Amount > 0) AND Name != null];
System.debug('R=pass');
