public without sharing class NbG3P24StringContactVERSIONWork {
    public static List<String> names(Object value, String field) {
        List<String> names = new List<String>();
        for (SObject record : ((Database.CursorFetchResult)value).getRecords()) {
            names.add(String.valueOf(record.get(field)));
        }
        return names;
    }

    public static List<String> allNames(Object value, String field) {
        Database.PaginationCursor cursor = (Database.PaginationCursor)value;
        Integer size = cursor.getNumRecords();
        return size == 0 ? new List<String>() : names(cursor.fetchPage(0, size), field);
    }
}
