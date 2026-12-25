class Holding { String take(Map<String, Integer> given) { return 'narrow'; } String take(Object given) { return 'object'; } }
System.debug('got ' + new Holding().take(new Map<String, Object>()));
System.debug('got compiled');
