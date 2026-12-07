Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe();
for (String name : new List<String>{'ProductCatalog','ProductCategory','ProductCategoryProduct','Account','MissingCatalogProbe__c'}) {
    System.debug(name + ':' + types.containsKey(name));
    if (types.containsKey(name) && name != 'Account') {
        List<String> fields = new List<String>(types.get(name).getDescribe().fields.getMap().keySet());
        fields.sort();
        System.debug('Fields' + name + ':' + String.join(fields, ','));
    }
}
