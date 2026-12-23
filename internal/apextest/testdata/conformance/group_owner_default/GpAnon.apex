Savepoint sp = Database.setSavepoint();
List<SObject> rows = new List<SObject>();
for (Integer i = 0; i < 2; i++) {
    SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
    row.put('Name', 'NP' + (i + 1));
    rows.add(row);
}
String r;
try { insert rows; r = 'ok'; } catch (DmlException e) { r = String.valueOf(e.getDmlType(0)) + '|' + e.getDmlMessage(0); }
Database.rollback(sp);
System.debug('OBS ' + r);
