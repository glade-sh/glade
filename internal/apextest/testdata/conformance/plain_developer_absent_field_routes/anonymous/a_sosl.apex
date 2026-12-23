List<List<SObject>> s = [FIND 'zzq' IN ALL FIELDS RETURNING UserRole(Id, PortalRole)];
System.debug('OBS ' + s.size());
