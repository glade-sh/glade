@IsTest
private class G3Shape50Test {
    private static String description(Schema.SObjectType token) {
        Schema.DescribeSObjectResult typeInfo = token.getDescribe();
        List<String> entries = new List<String>();
        for (Schema.RecordTypeInfo rt : typeInfo.getRecordTypeInfos()) {
            entries.add(rt.getDeveloperName() + ':' + rt.isAvailable() + ':' +
                rt.isDefaultRecordTypeMapping() + ':' + rt.isMaster());
        }
        entries.sort();
        return typeInfo.getName() + '=' + String.join(entries, ',') +
            '/rtField=' + typeInfo.fields.getMap().containsKey('RecordTypeId');
    }
    @IsTest static void observe() {
        List<String> objects = new List<String>();
        for (Schema.SObjectType token : new List<Schema.SObjectType>{
            Idea.SObjectType, Solution.SObjectType, Account.SObjectType, OpportunityLineItem.SObjectType
        }) {
            objects.add(description(token));
        }
        System.assert(false, 'OBS|' + String.join(objects, '|'));
    }
}
