public without sharing class NbG3P26String {
    public static String probe() {
        String result;
        try {
            Object cursor = System.Database.getPaginationCursor('SELECT Id FROM Account WHERE Name = \'Nacre Orchard\'');
            result = 'nonNull=' + (cursor != null);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
