public without sharing class NbG3P22BindsVERSION {
    public static String probe() {
        String result;
        try {
            Object cursor = Database.getPaginationCursorWithBinds('SELECT Id FROM Account WHERE Name = :label',
                new Map<String, Object>{'label' => 'Nacre Orchard'}, AccessLevel.USER_MODE);
            result = 'nonNull=' + (cursor != null);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
