Integer created = [SELECT count() FROM User WHERE LastName='Citrine queue Version'];
System.debug('G5USER|' + (created == 1 ? 'ok' : 'no-user'));
