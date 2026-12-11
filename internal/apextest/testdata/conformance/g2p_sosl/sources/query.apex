
List<List<SObject>> groups = $EXPRESSION;
List<List<String>> values = new List<List<String>>();
for (List<SObject> groupRows : groups) {
    List<String> names = new List<String>();
    for (SObject item : groupRows) {
        if (item.getSObjectType() == EntityDefinition.SObjectType) {
            List<String> parts = new List<String>();
            for (String field : new List<String>{$FIELDS}) {
                parts.add(String.valueOf(item.get(field)));
            }
            names.add(String.join(parts,'|'));
        } else {
            names.add(String.valueOf(item.getSObjectType()));
        }
    }
    $SORT
    values.add(names);
}
r = JSON.serialize(values);
