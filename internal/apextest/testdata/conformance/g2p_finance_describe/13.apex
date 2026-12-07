Schema.SObjectType transactionType = Schema.getGlobalDescribe().get('FinanceTransaction');
if (transactionType == null) {
    System.debug('R5G2|13|FinanceTransaction|unavailable');
} else {
    Map<String, Schema.SObjectField> fields = transactionType.getDescribe().fields.getMap();
    for (String name : new List<String>{'ReferenceEntityType', 'CreationMode'}) {
        Schema.SObjectField token = fields.get(name);
        if (token == null) {
            System.debug('R5G2|13|' + name + '|unavailable');
            continue;
        }
        Schema.DescribeFieldResult field = token.getDescribe();
        System.debug('R5G2|13|' + name + '|flags|type=' + field.getType()
            + '|accessible=' + field.isAccessible() + '|createable=' + field.isCreateable()
            + '|updateable=' + field.isUpdateable() + '|nillable=' + field.isNillable()
            + '|defaultedOnCreate=' + field.isDefaultedOnCreate()
            + '|restricted=' + field.isRestrictedPicklist()
            + '|default=' + JSON.serialize(field.getDefaultValue()));
        Integer position = 0;
        for (Schema.PicklistEntry entry : field.getPicklistValues()) {
            System.debug('R5G2|13|' + name + '|entry|' + position + '|'
                + entry.getValue() + '|' + entry.getLabel() + '|active=' + entry.isActive()
                + '|default=' + entry.isDefaultValue());
            position++;
        }
    }
}
