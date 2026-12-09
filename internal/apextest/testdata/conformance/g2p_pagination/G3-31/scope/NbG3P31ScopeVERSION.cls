@IsTest
private without sharing class NbG3P31ScopeVERSION {
    @IsTest static void probe() {
        String result;
        try {
            result = '';
            User actor = new User(Id=UserInfo.getUserId());
            User other = NbG3P31ScopeVERSIONWork.otherOwner();
            String query = 'SELECT Id, Name FROM Account USING SCOPE Mine WHERE Name LIKE :pattern ORDER BY Name';
            Map<String, Object> binds = new Map<String, Object>{'pattern' => 'Nacre Orchard%'};
            System.runAs(actor) {
                NbG3P31ScopeVERSIONWork.seedOwned(other);
                Object currentPage = Database.getPaginationCursorWithBinds(query, binds, AccessLevel.SYSTEM_MODE);
                result = 'actor=' + NbG3P31ScopeVERSIONWork.offsets(currentPage);
                System.runAs(other) {
                    Object otherPage = Database.getPaginationCursorWithBinds(query, binds, AccessLevel.SYSTEM_MODE);
                    result += ';other=' + NbG3P31ScopeVERSIONWork.offsets(otherPage);
                }
            }
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        System.assert(false, 'G3OUT=' + result);
    }
}
