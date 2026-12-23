List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won') OR Name = 'x'];
System.debug('R=pass');
