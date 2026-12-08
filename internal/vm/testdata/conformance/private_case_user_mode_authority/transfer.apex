List<String> observations = new List<String>();
try {
    update as user new Case(Id=editId, Subject='Normal edit');
    observations.add('edit=success');
} catch (DmlException e) {
    observations.add('edit='+e.getDmlStatusCode(0));
}
try {
    update as user new Case(Id=editId, OwnerId=oldOwner, Subject='Same owner');
    observations.add('same-owner=success');
} catch (DmlException e) {
    observations.add('same-owner='+e.getDmlStatusCode(0));
}
try {
    update as user new Case(Id=editId, OwnerId=newOwner);
    observations.add('transfer-statement=success');
} catch (DmlException e) {
    observations.add('transfer-statement='+e.getDmlStatusCode(0));
}
for (Boolean allRows : new List<Boolean>{false, true}) {
    try {
        Database.SaveResult result = Database.update(new Case(Id=editId, OwnerId=newOwner), allRows, AccessLevel.USER_MODE);
        observations.add('transfer-update-'+allRows+'='+(result.isSuccess()?'success':'row-'+result.getErrors()[0].getStatusCode()));
    } catch (DmlException e) {
        observations.add('transfer-update-'+allRows+'=exception-'+e.getDmlStatusCode(0));
    }
}
try {
    Database.UpsertResult result = Database.upsert(new Case(Id=editId, OwnerId=newOwner), false, AccessLevel.USER_MODE);
    observations.add('transfer-upsert='+(result.isSuccess()?'success':'row-'+result.getErrors()[0].getStatusCode()));
} catch (DmlException e) {
    observations.add('transfer-upsert=exception-'+e.getDmlStatusCode(0));
}

System.debug(String.join(observations, '|'));
