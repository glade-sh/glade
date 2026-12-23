List<String> out = new List<String>();
for (String t : new List<String>{'Swarm', 'ProductItem', 'DevopsEnvDeployment', 'ContentWorkspacePermission', 'LiveChatTranscript'}) {
    Schema.SObjectType token = Schema.getGlobalDescribe().get(t.toLowerCase());
    if (token == null) { out.add(t + '=ABSENT'); continue; }
    List<SObject> rows = PcrHelper.rows(t, 1, true);
    Savepoint sp = Database.setSavepoint();
    String value;
    try {
        insert rows;
        value = 'ok';
    } catch (DmlException e) {
        value = String.valueOf(e.getDmlType(0)) + '@' + e.getDmlIndex(0) + JSON.serialize(e.getDmlFieldNames(0));
    }
    Database.rollback(sp);
    out.add(t + '=' + value + '/helper:' + PcrHelper.go(t, 1, 'statement'));
}
System.debug('OBS ' + String.join(out, ' ; '));
