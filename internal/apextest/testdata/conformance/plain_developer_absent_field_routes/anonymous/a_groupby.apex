List<AggregateResult> a = [SELECT PortalRole, COUNT(Id) c FROM UserRole GROUP BY PortalRole];
System.debug('OBS ' + a.size());
