Savepoint checkpoint = Database.setSavepoint();
String methodResult;
try {
    methodResult = G5SavedUserVersion.writeUser('Citrine ordinary Version');
} catch (Exception problem) {
    methodResult = problem.getTypeName();
}
Database.rollback(checkpoint);

checkpoint = Database.setSavepoint();
String triggerResult;
try {
    Database.SaveResult result = Database.insert(new Account(Name='Citrine trigger Version'), false);
    if (result.isSuccess()) {
        Integer created = [SELECT count() FROM User WHERE LastName='Citrine trigger Version'];
        triggerResult = created == 1 ? 'ok' : 'no-user';
    } else {
        triggerResult = String.valueOf(result.getErrors()[0].getStatusCode());
        if (result.getErrors()[0].getMessage().contains('MIXED_DML_OPERATION')) {
            triggerResult += '/MIXED_DML_OPERATION';
        }
    }
} catch (Exception problem) {
    triggerResult = problem.getTypeName();
}
Database.rollback(checkpoint);
System.debug('G5USER|' + methodResult + ',' + triggerResult);
