Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P29CursorCountVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
