Savepoint initialState = Database.setSavepoint();
try {
    Map<String, Object> observations = G2pTextProbe.observe();
    Database.SaveResult missingName = Database.insert(new Account(Description='no name'), false);
    observations.put('missing-name-control', String.valueOf(missingName.getErrors()[0].getStatusCode()));
    System.debug(LoggingLevel.ERROR, 'OBS|' + JSON.serialize(observations));
} finally {
    Database.rollback(initialState);
}
