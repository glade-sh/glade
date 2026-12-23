public with sharing class GridHop {
    public static String hop(List<SObject> rows) { return GridWriter.attempt(rows); }
}
