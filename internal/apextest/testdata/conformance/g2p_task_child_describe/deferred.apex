Schema.DescribeSObjectResult describe = Account.SObjectType.getDescribe(SObjectDescribeOptions.DEFERRED);
String accountRelationship = 'missing';
String whatRelationship = 'missing';
for (Schema.ChildRelationship child : describe.getChildRelationships()) {
    if (child.getChildSObject() != Task.SObjectType) continue;
    String fieldName = child.getField().getDescribe().getName();
    if (fieldName == 'AccountId') accountRelationship = String.valueOf(child.getRelationshipName());
    if (fieldName == 'WhatId') whatRelationship = String.valueOf(child.getRelationshipName());
}
String observed = 'AccountId=' + accountRelationship + ';WhatId=' + whatRelationship;
