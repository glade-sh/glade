List<String> results = new List<String>();
Schema.SObjectType objectType = Schema.getGlobalDescribe().get('UnitOfMeasure');
if (objectType == null) {
    results.add('object absent');
} else {
    Schema.SObjectField field = objectType.getDescribe().fields.getMap().get('Category');
    if (field == null) {
        results.add('field absent');
    } else {
        Schema.DescribeFieldResult d = field.getDescribe();
        results.add('nillable=' + d.isNillable());
        results.add('defaulted=' + d.isDefaultedOnCreate());
        for (Schema.PicklistEntry entry : d.getPicklistValues()) {
            results.add(entry.getValue() + (entry.isDefaultValue() ? '*' : ''));
        }
    }
}
System.assert(false, 'OBS|' + String.join(results, '|'));
