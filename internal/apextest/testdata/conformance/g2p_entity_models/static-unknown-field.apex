try { List<SObject> res = [SELECT NoSuchSharingControl__c FROM EntityDefinition LIMIT 1]; } catch (QueryException e) { System.assert(false,'G2MODEL|'+e.getTypeName()); }
