Savepoint checkpoint = Database.setSavepoint();
insert new Account(Name = 'Juniper Clone');
Database.PaginationCursor cursor = Database.getPaginationCursor(
    'SELECT Id FROM Account WHERE Name = \'Juniper Clone\' ORDER BY Id');
try {
    Object copy = Juniper34CursorCloneVERSION.probe(cursor);
    Boolean ownType = copy instanceof Database.PaginationCursor;
    System.debug(LoggingLevel.ERROR, 'G3OUT=typeMatch=' + ownType
        + ';sameReference=' + (copy === cursor)
        + ';rows=' + (ownType ? String.valueOf(((Database.PaginationCursor) copy).getNumRecords()) : 'n/a'));
} catch (Exception ex) {
    System.debug(LoggingLevel.ERROR, 'G3OUT=exception=' + ex.getTypeName());
}
Database.rollback(checkpoint);
