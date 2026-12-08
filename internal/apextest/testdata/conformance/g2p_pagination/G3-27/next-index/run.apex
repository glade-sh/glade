Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P27NextIndexVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
