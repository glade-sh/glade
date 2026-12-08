Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P29RowCountVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
