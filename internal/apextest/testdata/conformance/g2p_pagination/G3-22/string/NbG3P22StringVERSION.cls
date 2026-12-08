public without sharing class NbG3P22StringVERSION {
    public static String probe() {
        String result;
        try {
            Object cursor = Database.getPaginationCursor('SELECT Id FROM Account WHERE Name = \'Nacre Orchard\'');
            result = 'nonNull=' + (cursor != null);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
