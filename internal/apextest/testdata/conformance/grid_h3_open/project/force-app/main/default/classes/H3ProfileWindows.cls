public class H3ProfileWindows {
    private static void emit(String key, Object value) {
        System.debug(LoggingLevel.ERROR, 'INT6|profile|' + key + '|' + JSON.serialize(value));
    }

    private static void window(String key, List<Profile> rows) {
        List<String> names = new List<String>();
        for (Profile row : rows) {
            names.add(row.Name);
        }
        emit(key, names);
    }

    public static void capture() {
        List<Profile> fullOrder = [SELECT Name FROM Profile ORDER BY Name];
        emit('count', fullOrder.size());

        // Keep these queries distinct. Each projection, predicate and window
        // can influence which members the native engine returns.
        window('limit1', [SELECT Name FROM Profile ORDER BY Name LIMIT 1]);
        window('limit2', [SELECT Name FROM Profile ORDER BY Name LIMIT 2]);
        window('limit3', [SELECT Name FROM Profile ORDER BY Name LIMIT 3]);
        window('limit5', [SELECT Name FROM Profile ORDER BY Name LIMIT 5]);
        window('limit1-offset1', [SELECT Name FROM Profile ORDER BY Name LIMIT 1 OFFSET 1]);
        window('descending-limit1', [SELECT Name FROM Profile ORDER BY Name DESC LIMIT 1]);
        window('nonnull-limit1', [SELECT Name FROM Profile WHERE Name != null ORDER BY Name LIMIT 1]);
        List<Profile> licenseWindow = [
            SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1
        ];
        for (Profile row : licenseWindow) {
            emit('license-limit1', new List<Object>{
                row.Name, row.UserLicense == null ? null : row.UserLicense.Name
            });
        }
        emit('license-limit1-count', licenseWindow.size());

        window('limit4', [SELECT Name FROM Profile ORDER BY Name LIMIT 4]);
        window('limit2-offset1', [SELECT Name FROM Profile ORDER BY Name LIMIT 2 OFFSET 1]);
        window('limit1-offset2', [SELECT Name FROM Profile ORDER BY Name LIMIT 1 OFFSET 2]);

        for (Integer ordinal = 0; ordinal < fullOrder.size(); ordinal++) {
            emit('full', new List<Object>{ordinal, fullOrder[ordinal].Name});
        }
        // A separate inventory control supplies license names without
        // changing the Name-only queries or the unbounded order above.
        List<Profile> licensed = [SELECT Name, UserLicense.Name FROM Profile ORDER BY Name];
        emit('inventory-count', licensed.size());
        for (Profile row : licensed) {
            emit('inventory', new List<Object>{
                row.Name, row.UserLicense == null ? null : row.UserLicense.Name
            });
        }
        emit('end', true);
    }
}
