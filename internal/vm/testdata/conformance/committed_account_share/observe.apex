Id sharedParent = '${sharedParent}';
Id hiddenParent = '${hiddenParent}';
Id reader = '${reader}';
System.debug('OBS|recipient|' + (UserInfo.getUserId() == reader));
System.debug('OBS|shared|' + [SELECT Id FROM Contact WHERE AccountId=:sharedParent AND LastName='Probe Match'].size());
System.debug('OBS|hidden|' + [SELECT Id FROM Contact WHERE AccountId=:hiddenParent AND LastName='Probe Match'].size());
System.debug('OBS|wrongName|' + [SELECT Id FROM Contact WHERE AccountId=:sharedParent AND LastName='Absent'].size());
