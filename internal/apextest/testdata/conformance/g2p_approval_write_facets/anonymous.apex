Map<String,String> observed = new Map<String,String>();
Map<String,Schema.SObjectType> catalog = Schema.getGlobalDescribe();
for (String objectName : new List<String>{'Account','ApprovalSubmission','FacetMissing__c'}) {
    Schema.SObjectType token = catalog.get(objectName);
    if (token == null) {
        observed.put(objectName,'absent');
    } else {
        Schema.DescribeSObjectResult d = token.getDescribe();
        observed.put(objectName,(d.isCreateable()?'C':'-')+(d.isUpdateable()?'U':'-')+(d.isDeletable()?'D':'-'));
    }
}
System.assert(false, 'G2FACET|' + JSON.serialize(observed));
