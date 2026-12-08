public class G2CReaders {
    public class InnerOne {
        public Integer read(String q) {
            return Database.getPaginationCursor(q).getNumRecords();
        }
    }

    public class InnerTwo {
        public Integer read(String q) {
            return Database.getPaginationCursor(q, AccessLevel.SYSTEM_MODE).getNumRecords();
        }
    }

    public static Integer one(String q) {
        return Database.getPaginationCursor(q).getNumRecords();
    }

    public static Integer two(String q) {
        return Database.getPaginationCursor(q, AccessLevel.SYSTEM_MODE).getNumRecords();
    }

    public static Integer boundRead(Id target) {
        String q = 'SELECT Id FROM User WHERE Id = :wanted';
        return Database.getPaginationCursorWithBinds(q, new Map<String, Object>{'wanted' => target},
            AccessLevel.SYSTEM_MODE).getNumRecords();
    }

    public static Integer qualifiedOne(String q) {
        return System.Database.getPaginationCursor(q).getNumRecords();
    }

    public static Integer qualifiedTwo(String q) {
        return System.Database.getPaginationCursor(q, AccessLevel.SYSTEM_MODE).getNumRecords();
    }

    public static Integer localRead(String q) {
        Database.PaginationCursor item = Database.getPaginationCursor(q);
        return item.getNumRecords();
    }

    private static Database.PaginationCursor held;
    public static Integer fieldRead(String q) {
        held = Database.getPaginationCursor(q);
        return held.getNumRecords();
    }

    private static Integer consume(Database.PaginationCursor item) {
        return item.getNumRecords();
    }

    public static Integer parameterRead(String q) {
        return consume(Database.getPaginationCursor(q));
    }

    private static Database.PaginationCursor make(String q) {
        return Database.getPaginationCursor(q);
    }

    public static Integer returnedRead(String q) {
        return make(q).getNumRecords();
    }

    public static Integer regularUserParameter(String q, AccessLevel mode) {
        return Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer regularUserLocal(String q) {
        AccessLevel mode = System.AccessLevel.USER_MODE;
        return Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer regularUserConstant(String q) {
        return Database.getPaginationCursor(q, System.AccessLevel.USER_MODE).getNumRecords();
    }

    public static Integer qualifiedUserParameter(String q, AccessLevel mode) {
        return System.Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer qualifiedUserLocal(String q) {
        AccessLevel mode = System.AccessLevel.USER_MODE;
        return System.Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer qualifiedUserConstant(String q) {
        return System.Database.getPaginationCursor(q, System.AccessLevel.USER_MODE).getNumRecords();
    }

    public static Integer regularSystemParameter(String q, AccessLevel mode) {
        return Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer regularSystemLocal(String q) {
        AccessLevel mode = System.AccessLevel.SYSTEM_MODE;
        return Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer regularSystemConstant(String q) {
        return Database.getPaginationCursor(q, System.AccessLevel.SYSTEM_MODE).getNumRecords();
    }

    public static Integer qualifiedSystemParameter(String q, AccessLevel mode) {
        return System.Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer qualifiedSystemLocal(String q) {
        AccessLevel mode = System.AccessLevel.SYSTEM_MODE;
        return System.Database.getPaginationCursor(q, mode).getNumRecords();
    }

    public static Integer qualifiedSystemConstant(String q) {
        return System.Database.getPaginationCursor(q, System.AccessLevel.SYSTEM_MODE).getNumRecords();
    }
}
