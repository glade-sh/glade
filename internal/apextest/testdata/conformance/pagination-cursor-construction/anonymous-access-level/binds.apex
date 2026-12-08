String queryText = 'SELECT Id FROM Account WHERE Name = :needle ORDER BY Id';
Map<String,Object> filters = new Map<String,Object>{'needle' => 'Cobalt'};
String out;
try {
    out = (System.Database.getPaginationCursorWithBinds(queryText, filters, AccessLevel.SYSTEM_MODE) != null) ? 'cursor' : 'null';
} catch (Exception problem) {
    out = problem.getTypeName() + ': ' + problem.getMessage();
}
System.assert(false, 'R3G1=' + out);
