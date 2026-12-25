class Holding { String take(List<String> given) { return 'narrow'; } String take(Object given) { return 'object'; } }
System.debug('got ' + new Holding().take(new List<Object>()));
System.debug('got compiled');
