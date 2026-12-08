Savepoint checkpoint = Database.setSavepoint();
insert new Account(Name = 'Juniper Trigger Seed');
Database.PaginationCursor cursor = Database.getPaginationCursor(
    'SELECT Id FROM Account WHERE Name = \'Juniper Trigger Seed\' ORDER BY Id');
Database.CursorFetchResult page = cursor.fetchPage(0, 1);
Juniper36StateVERSION.seed = page;
insert new Account(Name = 'Juniper Trigger Clone');
Object copy = Juniper36StateVERSION.copy;
Boolean ownType = copy instanceof Database.CursorFetchResult;
System.debug(LoggingLevel.ERROR, 'G3OUT=typeMatch=' + ownType
    + ';sameReference=' + (copy === page)
    + ';rows=' + (ownType ? String.valueOf(((Database.CursorFetchResult) copy).getRecords().size()) : 'n/a')
    + ';exception=' + Juniper36StateVERSION.issue);
Database.rollback(checkpoint);
