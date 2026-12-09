public without sharing class NbG3P29RowCountVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P29RowCountVERSIONWork.seed();
            Integer before = Limits.getApexPaginationCursorRows();
            Object cursor = NbG3P29RowCountVERSIONWork.open();
            Integer afterOpen = Limits.getApexPaginationCursorRows();
            NbG3P29RowCountVERSIONWork.readTwoPages(cursor);
            Integer afterFetch = Limits.getApexPaginationCursorRows();
            result = 'initial=' + before + ';openDelta=' + (afterOpen - before) + ';fetchDelta=' + (afterFetch - afterOpen);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
