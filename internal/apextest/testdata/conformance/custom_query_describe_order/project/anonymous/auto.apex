Map<Id, String> labels = new Map<Id, String>();
String chosenName;
for (RankAuto__c r : [SELECT Id, Name, Code__c FROM RankAuto__c]) {
    labels.put(r.Id, r.Code__c);
    if (r.Code__c == 'Key01') chosenName = r.Name;
}
Id chosenParent = [SELECT Id FROM RankParent__c WHERE Name = 'Key00'].Id;
List<String> observed = new List<String>();
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_all|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Name LIKE 'Row-%']) observed.add(labels.get(r.Id));
System.debug('OBS|auto_name_prefix|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Name = :chosenName]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_name_equal|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Bucket__c LIKE 'Group-%']) observed.add(labels.get(r.Id));
System.debug('OBS|auto_text_prefix|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Parent__c = :chosenParent]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_lookup|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Flag__c = true]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_checkbox|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Name LIKE 'Row-%' AND Flag__c = true]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_compound|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c WHERE Name LIKE 'Absent%']) observed.add(labels.get(r.Id));
System.debug('OBS|auto_empty|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c ORDER BY Id]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_id_control|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c ORDER BY Bucket__c]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_text_control|' + String.join(observed, ','));
observed.clear();
for (RankAuto__c r : [SELECT Id FROM RankAuto__c ORDER BY Name, Id]) observed.add(labels.get(r.Id));
System.debug('OBS|auto_name_control|' + String.join(observed, ','));
observed.clear();
for (RankParent__c p : [SELECT (SELECT Id FROM RankAutoItems__r) FROM RankParent__c WHERE Id = :chosenParent]) {
    for (RankAuto__c r : p.RankAutoItems__r) observed.add(labels.get(r.Id));
}
System.debug('OBS|auto_child|' + String.join(observed, ','));
observed.clear();
for (RankParent__c p : [SELECT (SELECT Id FROM RankAutoItems__r WHERE Name LIKE 'Row-%') FROM RankParent__c WHERE Id = :chosenParent]) {
    for (RankAuto__c r : p.RankAutoItems__r) observed.add(labels.get(r.Id));
}
System.debug('OBS|auto_child_prefix|' + String.join(observed, ','));
observed.clear();
for (RankParent__c p : [SELECT (SELECT Id FROM RankAutoItems__r ORDER BY Id) FROM RankParent__c WHERE Id = :chosenParent]) {
    for (RankAuto__c r : p.RankAutoItems__r) observed.add(labels.get(r.Id));
}
System.debug('OBS|auto_child_control|' + String.join(observed, ','));
observed.clear();
