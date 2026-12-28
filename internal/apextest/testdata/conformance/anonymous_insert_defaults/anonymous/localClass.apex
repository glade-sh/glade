class LocalWriter {
    String save(List<SObject> rows) {
        List<String> replies = new List<String>();
        for (Database.SaveResult result : Database.insert(rows,false)) {
            if (result.isSuccess()) replies.add('OK');
            else replies.add(result.getErrors()[0].getStatusCode()+':'+result.getErrors()[0].getFields());
        }
        return String.join(replies,';');
    }
}
List<SObject> rows = new List<SObject>();
for (Boolean loaded : new List<Boolean>{false,true,false}) {
    SObject row = Group.SObjectType.newSObject(null, loaded);
    row.put('Name', 'Example' + rows.size());
    rows.add(row);
}
System.assert(false,new LocalWriter().save(rows));
