public without sharing class NbG3P27DeletedRecordsVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P27DeletedRecordsVERSIONWork.seed();
            result = 'deleted=' + NbG3P27DeletedRecordsVERSIONWork.page().getNumDeletedRecords();
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
