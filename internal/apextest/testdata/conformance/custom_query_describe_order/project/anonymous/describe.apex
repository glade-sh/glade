Set<String> selected = new Set<String>{'ranktext__c', 'rankauto__c', 'rankindex__c', 'rankparent__c', 'ranklist__c', 'cfg__mdt'};
List<String> observed = new List<String>();
for (String k : Schema.getGlobalDescribe().keySet()) {
    if (selected.contains(k.toLowerCase())) observed.add(k);
}
System.debug('OBS|global|' + String.join(observed, ','));
observed.clear();
for (String k : RankIndex__c.SObjectType.getDescribe().fields.getMap().keySet()) observed.add(k);
System.debug('OBS|fields|' + String.join(observed, ','));
observed.clear();
for (String k : RankParent__c.SObjectType.getDescribe().getRecordTypeInfosByName().keySet()) observed.add(k);
System.debug('OBS|record_types|' + String.join(observed, ','));
observed.clear();
for (Schema.ChildRelationship r : RankParent__c.SObjectType.getDescribe().getChildRelationships()) {
    String child = String.valueOf(r.getChildSObject());
    if (selected.contains(child.toLowerCase())) observed.add(r.getRelationshipName());
}
System.debug('OBS|children|' + String.join(observed, ','));
observed.clear();
for (Schema.PicklistEntry e : RankParent__c.Shade__c.getDescribe().getPicklistValues()) observed.add(e.getValue());
System.debug('OBS|picklist|' + String.join(observed, ','));
observed.clear();
for (Schema.DescribeSObjectResult d : Schema.describeSObjects(new List<String>{'RankText__c', 'RankAuto__c', 'RankIndex__c', 'RankParent__c', 'RankList__c', 'Cfg__mdt'})) observed.add(d.getName());
System.debug('OBS|multi|' + String.join(observed, ','));
observed.clear();
for (Schema.DescribeSObjectResult d : Schema.describeSObjects(new List<String>{'Cfg__mdt', 'RankList__c', 'RankParent__c', 'RankIndex__c', 'RankAuto__c', 'RankText__c'})) observed.add(d.getName());
System.debug('OBS|multi_reverse|' + String.join(observed, ','));
observed.clear();
for (Schema.DescribeSObjectResult d : Schema.describeSObjects(new List<String>{'RankText__c', 'RankAuto__c', 'RankText__c'})) observed.add(d.getName());
System.debug('OBS|multi_repeat|' + String.join(observed, ','));
observed.clear();
