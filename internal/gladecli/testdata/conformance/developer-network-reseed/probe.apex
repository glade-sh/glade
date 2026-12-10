Map<String,Object> result = new Map<String,Object>();
Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
for (String name : new List<String>{'Network','NetworkMember'}) {
    Schema.SObjectType token = types.get(name);
    result.put(name + '.available', token != null);
    if (token != null) result.put(name + '.keyPrefix', token.getDescribe().getKeyPrefix());
}
if (types.containsKey('Network')) {
    Schema.SObjectField field = types.get('Network').getDescribe().fields.getMap().get('SelfRegProfileId');
    result.put('Network.SelfRegProfileId.present', field != null);
    if (field != null) result.put('Network.SelfRegProfileId.relationshipName', field.getDescribe().getRelationshipName());
    List<SObject> rows = Database.query('SELECT UrlPathPrefix FROM Network WHERE UrlPathPrefix = \'synthetic\'');
    result.put('Network.syntheticPrefix', rows.isEmpty() ? null : rows[0].get('UrlPathPrefix'));
}
System.assert(false, 'PROBE_RESULT|' + JSON.serialize(result));
