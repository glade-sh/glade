String g = 'SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = \'x\') AND Name != null';
String c = 'SELECT COUNT() FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole) OR StageName = \'x\') AND Name != null';
String t = 'SELECT Id FROM Opportunity WHERE (Id IN (SELECT OpportunityId FROM OpportunityContactRole)) OR Name = \'x\'';
try { Integer n = Database.countQuery(c); System.debug('OBS countQuery rows=' + n); } catch (Exception e) { System.debug('OBS countQuery ' + e.getTypeName() + ': ' + e.getMessage()); }
try { Database.QueryLocator l = Database.getQueryLocator(g); System.debug('OBS getQueryLocator ok'); } catch (Exception e) { System.debug('OBS getQueryLocator ' + e.getTypeName() + ': ' + e.getMessage()); }
try { List<SObject> r = Database.query(t); System.debug('OBS queryTopOr rows=' + r.size()); } catch (Exception e) { System.debug('OBS queryTopOr ' + e.getTypeName() + ': ' + e.getMessage()); }
