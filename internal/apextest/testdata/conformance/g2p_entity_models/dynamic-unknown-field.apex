try { List<SObject> res = Database.query('SELECT NoSuchSharingControl__c FROM EntityDefinition LIMIT 1'); } catch (QueryException e) { System.assert(false,'G2MODEL|'+e.getTypeName()); }
