public without sharing class NbG3P26RowCount {
    public static String probe() {
        String result;
        try {
            result = 'initial=' + System.Limits.getApexPaginationCursorRows();
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
