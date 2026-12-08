public without sharing class NbG3P24StringContactVERSION {
    public static String probe() {
        String result;
        try {
            insert new Contact(LastName='Tamarind Loom');
            Object cursor = Database.getPaginationCursor('SELECT Id, LastName FROM Contact WHERE LastName IN (\'Tamarind Loom\', \'Tamarind Loom X\')');
            result = 'names=' + JSON.serialize(NbG3P24StringContactVERSIONWork.allNames(cursor, 'LastName'));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
