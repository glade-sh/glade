@IsTest
private without sharing class NbG3P33ScopeVERSION {
    @IsTest static void probe() {
        String result;
        try {
            NbG3P33ScopeVERSIONWork.seed();
            String query = 'SELECT Id, Name FROM Account USING SCOPE Mine WHERE Name LIKE :pattern WITH SYSTEM_MODE ORDER BY Name';
            Map<String, Object> binds = new Map<String, Object>{'pattern' => 'Nacre Orchard%'};
            Object cursor = Database.getPaginationCursorWithBinds(query, binds, AccessLevel.SYSTEM_MODE);
            result = 'actor=' + NbG3P33ScopeVERSIONWork.offsets(cursor);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        System.assert(false, 'G3OUT=' + result);
    }
}
