Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
List<String> rows = new List<String>();
for (String parent : new List<String>{'Account','Contact','User'}) {
    for (Schema.ChildRelationship edge : types.get(parent).getDescribe().getChildRelationships()) {
        String child = String.valueOf(edge.getChildSObject());
        String field = String.valueOf(edge.getField());
        if (parent == 'User') {
            if (!new Set<String>{'User','RouteChild__c','Account','AccountHistory','Contact','Case','Task','AccountFeed','AccountShare'}.contains(child)) continue;
            if (!new Set<String>{'CreatedById','LastModifiedById','OwnerId','ManagerId'}.contains(field)) continue;
        } else if (!(child == parent && (field == 'MasterRecordId' || field == 'ReportsToId')) && child != 'AIInsightValue' && !(parent == 'Account' && child == 'Contact' && field == 'AccountId')) continue;
        String label = edge.getRelationshipName();
        rows.add(parent + ':' + child + '.' + field + '=' + (label == null ? 'null' : '[' + label + ']'));
    }
}
rows.sort();
System.assert(false, 'NAMES|' + String.join(rows, ',') + '|END');
