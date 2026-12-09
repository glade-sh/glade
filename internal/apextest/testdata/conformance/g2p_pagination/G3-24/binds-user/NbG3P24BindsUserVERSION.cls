public without sharing class NbG3P24BindsUserVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P24BindsUserVERSIONWork.seed();
            Object cursor = Database.getPaginationCursorWithBinds('SELECT Id, Name FROM Account WHERE Name LIKE :pattern ORDER BY Name LIMIT 2',
                new Map<String, Object>{'pattern' => 'Nacre Orchard%'}, AccessLevel.USER_MODE);
            result = 'names=' + JSON.serialize(NbG3P24BindsUserVERSIONWork.allNames(cursor, 'Name'));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
