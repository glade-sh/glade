Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get('G2ProtectedInventory__mdt').getDescribe().fields.getMap();
List<String> observationKeys = new List<String>(fields.keySet());
observationKeys.sort();
String observation = String.join(observationKeys, ',');
for (String fieldName : new List<String>{'SystemModstamp', 'DeveloperName', 'G2NoSuchField'}) {
    observation += ';' + fields.keySet().contains(fieldName.toLowerCase())
        + ',' + fields.containsKey(fieldName) + ',' + (fields.get(fieldName) != null);
}
System.debug(observation);
