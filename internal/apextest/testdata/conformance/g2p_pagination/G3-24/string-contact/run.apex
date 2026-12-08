Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P24StringContactVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
