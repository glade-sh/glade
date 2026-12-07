insert new Account(Name='R3 G1 Cursor Seed');
String queryText = 'SELECT Id FROM Account WHERE Name = \'R3 G1 Cursor Seed\' ORDER BY Id';
String out;
try {
    Integer beforeCount = Limits.getApexPaginationCursors();
    Database.getPaginationCursor(queryText).fetchPage(0,1);
    out = beforeCount + '>' + Limits.getApexPaginationCursors();
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
