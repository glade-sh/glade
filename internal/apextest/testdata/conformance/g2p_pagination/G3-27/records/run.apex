Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P27RecordsVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
