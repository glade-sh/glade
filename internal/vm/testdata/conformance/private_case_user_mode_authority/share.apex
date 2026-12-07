List<String> observations = new List<String>();
List<String> names = new List<String>{'unshared','edit','owned'};
List<Id> ids = new List<Id>{unsharedId,editId,ownedId};
for (Integer i=0; i<ids.size(); i++) {
    CaseShare grant = new CaseShare(CaseId=ids[i], UserOrGroupId=grantRecipient, CaseAccessLevel='Edit', RowCause='Manual');
    try {
        Database.SaveResult result = Database.insert(grant, false, AccessLevel.USER_MODE);
        observations.add('grant-'+names[i]+'='+(result.isSuccess()?'success':'row-'+result.getErrors()[0].getStatusCode()));
    } catch (DmlException e) {
        observations.add('grant-'+names[i]+'=exception-'+e.getDmlStatusCode(0));
    }
}
try {
    insert as user new CaseShare(CaseId=unsharedId, UserOrGroupId=grantRecipient, CaseAccessLevel='Read');
    observations.add('grant-statement=success');
} catch (DmlException e) {
    observations.add('grant-statement='+e.getDmlStatusCode(0));
}

System.debug(String.join(observations, '|'));
