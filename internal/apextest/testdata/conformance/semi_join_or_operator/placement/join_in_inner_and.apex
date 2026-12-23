List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE ((Id IN (SELECT OpportunityId FROM OpportunityContactRole) AND Amount > 0) OR StageName = 'Closed Won') AND Name != null];
System.debug('R=pass');
