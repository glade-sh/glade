Map<String, Schema.SObjectType> g = Schema.getGlobalDescribe();
List<String> result = new List<String>();
for (String key : new List<String>{'account','accountfeed','accounthistory','accountshare','activityhistory','casefeed','casehistory','caseshare','contact','contactfeed','contacthistory','contactshare'}) {
    Schema.SObjectType token = g.get(key);
    if (token == null) { result.add('-'); continue; }
    Map<String,Schema.SObjectField> fields = token.getDescribe().fields.getMap();
    String row = '';
    for (String name : new List<String>{'Id','CreatedById','CreatedDate','LastModifiedById','LastModifiedDate','SystemModstamp'}) {
        row += fields.containsKey(name) ? 'y' : 'n';
    }
    result.add(row);
}
System.assert(false, 'AUDIT|0|' + String.join(result, ',') + '|END');
