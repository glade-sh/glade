public without sharing class NbG3P26CursorCount {
    public static String probe() {
        String result;
        try {
            result = 'initial=' + System.Limits.getApexPaginationCursors();
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
