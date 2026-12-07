String bare = 'SELECT Name,(SELECT LastName FROM Contacts ORDER BY LastName) FROM Account';
String userMode = bare + ' WITH USER_MODE';
for (String q : new List<String>{bare, userMode}) {
    for (String label : new List<String>{'USER_MODE', 'SYSTEM_MODE'}) {
        AccessLevel mode = label == 'USER_MODE' ? AccessLevel.USER_MODE : AccessLevel.SYSTEM_MODE;
        try { Database.query(q, mode); System.debug('R4G2|03|anonymous|' + label + '|' + (q == userMode) + '|OK'); }
        catch (Exception e) { System.debug('R4G2|03|anonymous|' + label + '|' + (q == userMode) + '|' + e.getTypeName() + ':' + e.getMessage()); }
    }
    try { Database.getPaginationCursor(q); System.debug('R4G2|04|anonymous|direct|' + (q == userMode) + '|OK'); }
    catch (Exception e) { System.debug('R4G2|04|anonymous|direct|' + (q == userMode) + '|' + e.getTypeName() + ':' + e.getMessage()); }
    try { Database.getPaginationCursorWithBinds(q, new Map<String,Object>(), AccessLevel.USER_MODE); System.debug('R4G2|04|anonymous|binds|' + (q == userMode) + '|OK'); }
    catch (Exception e) { System.debug('R4G2|04|anonymous|binds|' + (q == userMode) + '|' + e.getTypeName() + ':' + e.getMessage()); }
}
