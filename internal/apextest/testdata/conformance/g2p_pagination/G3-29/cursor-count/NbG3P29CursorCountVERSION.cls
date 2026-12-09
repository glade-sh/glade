public without sharing class NbG3P29CursorCountVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P29CursorCountVERSIONWork.seed();
            Integer before = Limits.getApexPaginationCursors();
            Object cursor = NbG3P29CursorCountVERSIONWork.open();
            Integer afterOpen = Limits.getApexPaginationCursors();
            NbG3P29CursorCountVERSIONWork.readTwoPages(cursor);
            Integer afterFetch = Limits.getApexPaginationCursors();
            result = 'initial=' + before + ';openDelta=' + (afterOpen - before) + ';fetchDelta=' + (afterFetch - afterOpen);
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
