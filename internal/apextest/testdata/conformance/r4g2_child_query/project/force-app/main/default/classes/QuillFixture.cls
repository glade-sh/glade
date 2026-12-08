public without sharing class QuillFixture {
    public static void createReader() {
        Profile profile = [SELECT Id, PermissionsViewAllData, PermissionsModifyAllData FROM Profile WHERE Name = 'Minimum Access - Salesforce'];
        System.assert(!profile.PermissionsViewAllData && !profile.PermissionsModifyAllData);
        User reader = new User(
            Alias='quill', LastName=readerLabel(), Email='reader@example.invalid',
            Username='quill.' + UserInfo.getOrganizationId() + '.' + System.now().getTime() + '@example.invalid',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='GMT', ProfileId=profile.Id);
        insert reader;
        PermissionSet grant = [SELECT Id FROM PermissionSet WHERE Name='QuillRead'];
        insert new PermissionSetAssignment(AssigneeId=reader.Id, PermissionSetId=grant.Id);
    }

    private static String readerLabel() {
        return Test.isRunningTest() ? 'Quill Test Reader' : 'Quill Reader';
    }

    public static User reader() {
        String label = readerLabel();
        return [SELECT Id FROM User WHERE LastName=:label AND IsActive=true];
    }

    public static void seed(Id readerId) {
        QuillParent__c a = new QuillParent__c(Name='A', OwnerId=readerId);
        QuillParent__c b = new QuillParent__c(Name='B', OwnerId=readerId);
        insert new List<QuillParent__c>{a,b};
        List<QuillChild__c> children = new List<QuillChild__c>{
            new QuillChild__c(Name='keep-A', Parent__c=a.Id, OwnerId=readerId),
            new QuillChild__c(Name='keep-B', Parent__c=a.Id),
            new QuillChild__c(Name='keep-C', Parent__c=a.Id, OwnerId=readerId),
            new QuillChild__c(Name='drop', Parent__c=a.Id, OwnerId=readerId),
            new QuillChild__c(Name='keep-D', Parent__c=b.Id, OwnerId=readerId),
            new QuillChild__c(Name='keep-E', Parent__c=b.Id)
        };
        insert children;
        insert new QuillDetail__c(Name='detail-A', Parent__c=a.Id);
    }

    public static void shareChild(Id readerId) {
        QuillChild__c child = [SELECT Id FROM QuillChild__c WHERE Name='keep-B'];
        insert new QuillChild__Share(ParentId=child.Id, UserOrGroupId=readerId, AccessLevel='Read', RowCause='Manual');
    }

    public static void verifyReader() {
        System.assertEquals(2, [SELECT COUNT() FROM QuillParent__c WITH USER_MODE], 'fixture visible parents');
        System.assertEquals(4, [SELECT COUNT() FROM QuillChild__c WITH USER_MODE], 'fixture owned children');
    }

    public static String labels(List<SObject> parents, List<String> relationships) {
        List<String> result = new List<String>();
        for (SObject parent : parents) {
            List<String> projected = new List<String>();
            for (String relationship : relationships) {
                List<String> names = new List<String>();
                List<SObject> children = parent.getSObjects(relationship);
                if (children != null) {
                    for (SObject child : children) names.add((String) child.get('Name'));
                }
                projected.add(String.join(names, ','));
            }
            result.add((String)parent.get('Name') + ':' + String.join(projected, '/'));
        }
        return String.join(result, ';');
    }

    public static String exceptionKind(Exception error) {
        return error.getTypeName().replace('System.', '');
    }
}
