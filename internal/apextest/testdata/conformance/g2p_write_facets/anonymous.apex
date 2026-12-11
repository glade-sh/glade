Map<String,Object> result = new Map<String,Object>();
Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
for (String name : new List<String>{'Account','Report','BusinessHours','ContentDocument','ContentVersion','TaskStatus','ApprovalSubmission','CartCheckoutSession','WebStoreNetwork','G2Absent__c'}) {
    if (!types.containsKey(name)) {
        result.put(name, 'absent');
        continue;
    }
    Schema.DescribeSObjectResult obj = types.get(name).getDescribe();
    result.put(name, new List<Boolean>{obj.isCreateable(),obj.isUpdateable(),obj.isDeletable()});
}
System.assert(false,'G2P021|'+JSON.serialize(result));