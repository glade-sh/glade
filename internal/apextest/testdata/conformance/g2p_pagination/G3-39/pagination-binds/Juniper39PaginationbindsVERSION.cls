public class Juniper39PaginationbindsVERSION {
    public static Object probe() {
        return Database.getPaginationCursorWithBinds('SELECT Id FROM Account',
            new Map<String, Object>(), AccessLevel.SYSTEM_MODE);
    }
}
