List<String> parent = new List<String>();
for (Schema.ChildRelationship child : RankParent__c.SObjectType.getDescribe().getChildRelationships()) {
    parent.add(String.valueOf(child.getChildSObject()) + '.' + String.valueOf(child.getField()) + '.' + String.valueOf(child.getRelationshipName()));
}
System.debug('OBS|parent_relationships|' + String.join(parent, ','));
List<String> leaf = new List<String>();
for (Schema.ChildRelationship child : RankIndex__c.SObjectType.getDescribe().getChildRelationships()) {
    leaf.add(String.valueOf(child.getChildSObject()) + '.' + String.valueOf(child.getField()) + '.' + String.valueOf(child.getRelationshipName()));
}
System.debug('OBS|leaf_relationships|' + String.join(leaf, ','));
