try { System.debug('OBS plain=' + Wc3Step.plainInsert('WorkCapacityLimit', 'NL')); } catch (Exception e) { System.debug('OBS plain=EXC ' + e.getTypeName() + ': ' + e.getMessage().left(120)); }
System.debug('OBS after=done');
