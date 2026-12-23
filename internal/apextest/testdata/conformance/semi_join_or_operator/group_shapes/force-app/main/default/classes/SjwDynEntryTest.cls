@IsTest private class SjwDynEntryTest { @IsTest static void run() {
String outcome;
try { Integer n = Database.countQuery('SELECT COUNT() FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = \'x\') AND Name != null'); outcome = 'rows=' + n; } catch (QueryException e) { outcome = e.getMessage(); }
System.assertEquals('Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions.', outcome);
try { List<SObject> r = Database.query('SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole)) OR Name = \'x\''); outcome = 'rows=' + r.size(); } catch (QueryException e) { outcome = e.getMessage(); }
System.assertEquals('Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions.', outcome);
} }
