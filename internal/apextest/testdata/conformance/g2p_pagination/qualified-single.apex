String queryText = 'SELECT Id FROM Account ORDER BY Id';
String out;
try {
    out = (System.Database.getPaginationCursor(queryText) != null) ? 'cursor' : 'null';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
