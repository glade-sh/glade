List<Opportunity> rows = [SELECT Id FROM Opportunity WHERE Name != null AND (Amount > 0 AND (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = 'Closed Won'))];
System.debug('R=pass');
