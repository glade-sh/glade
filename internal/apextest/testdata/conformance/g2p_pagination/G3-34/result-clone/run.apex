Savepoint checkpoint = Database.setSavepoint();
insert new Account(Name = 'Juniper Clone');
Database.PaginationCursor cursor = Database.getPaginationCursor(
    'SELECT Id FROM Account WHERE Name = \'Juniper Clone\' ORDER BY Id');
Database.CursorFetchResult page = cursor.fetchPage(0, 1);
try {
    Object copy = Juniper34ResultCloneVERSION.probe(page);
    Boolean ownType = copy instanceof Database.CursorFetchResult;
    System.debug(LoggingLevel.ERROR, 'G3OUT=typeMatch=' + ownType
        + ';sameReference=' + (copy === page)
        + ';rows=' + (ownType ? String.valueOf(((Database.CursorFetchResult) copy).getRecords().size()) : 'n/a'));
} catch (Exception ex) {
    System.debug(LoggingLevel.ERROR, 'G3OUT=exception=' + ex.getTypeName());
}
Database.rollback(checkpoint);
