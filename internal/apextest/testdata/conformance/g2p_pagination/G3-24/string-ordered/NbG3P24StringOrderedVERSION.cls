public without sharing class NbG3P24StringOrderedVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P24StringOrderedVERSIONWork.seed();
            Object cursor = Database.getPaginationCursor('SELECT Id, Name FROM Account WHERE Name LIKE \'Nacre Orchard%\' ORDER BY Name DESC LIMIT 2');
            result = 'names=' + JSON.serialize(NbG3P24StringOrderedVERSIONWork.allNames(cursor, 'Name'));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
