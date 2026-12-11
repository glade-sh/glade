Map<String, Schema.SObjectField> fields = Schema.SObjectType.Contact.fields.getMap();
System.debug('P|fls|describe|optout=' + fields.containsKey('hasoptedoutofemail') + '|donotcall=' + fields.containsKey('donotcall') + '|email=' + fields.containsKey('email'));
