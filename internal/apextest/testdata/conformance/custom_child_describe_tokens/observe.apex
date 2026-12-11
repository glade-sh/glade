List<String> captured = new List<String>();
for (Schema.SObjectType parent : new List<Schema.SObjectType>{LinkProbe__c.SObjectType, Orchard__c.SObjectType, RankParent__c.SObjectType}) {
    List<String> rows = new List<String>();
    for (Schema.ChildRelationship edge : parent.getDescribe().getChildRelationships()) {
        if (edge.getRelationshipName() != null) continue;
        String childName;
        String fieldName;
        try { childName = edge.getChildSObject().getDescribe().getName(); }
        catch (Exception ex) { childName = ex.getTypeName(); }
        try { fieldName = edge.getField().getDescribe().getName(); }
        catch (Exception ex) { fieldName = ex.getTypeName(); }
        rows.add(String.valueOf(edge.getChildSObject()) + '.' + String.valueOf(edge.getField()) + '|' + childName + '|' + fieldName);
    }
    captured.add(String.valueOf(parent) + '|' + String.join(rows, ','));
}
