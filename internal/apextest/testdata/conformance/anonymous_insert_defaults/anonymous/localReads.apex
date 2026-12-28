String save(List<SObject> rows) {
    List<String> replies = new List<String>();
    for (Database.SaveResult result : Database.insert(rows,false)) {
        if (result.isSuccess()) replies.add('OK');
        else replies.add(result.getErrors()[0].getStatusCode()+':'+result.getErrors()[0].getFields());
    }
    return String.join(replies,';');
}
SObjectType token = Schema.getGlobalDescribe().get('PayGroup');
if (token == null) System.assert(false,'absent');
List<SObject> rows = new List<SObject>();
for (String label : new List<String>{'Plain','Flag','Frequency','Both'}) {
    SObject row = token.newSObject(null,true);
    row.put('Name',label);
    if (label=='Flag') row.get('IsDefault');
    if (label=='Frequency') row.get('PayFrequency');
    if (label=='Both') row.getPopulatedFieldsAsMap();
    rows.add(row);
}
System.assert(false,save(rows));
