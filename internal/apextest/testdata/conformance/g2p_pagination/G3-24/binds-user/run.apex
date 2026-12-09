Savepoint cleanup = Database.setSavepoint();
try {
    System.debug(LoggingLevel.ERROR, 'G3OUT=' + NbG3P24BindsUserVERSION.probe());
} finally {
    Database.rollback(cleanup);
}
