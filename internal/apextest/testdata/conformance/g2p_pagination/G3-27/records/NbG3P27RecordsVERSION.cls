public without sharing class NbG3P27RecordsVERSION {
    public static String probe() {
        String result;
        try {
            NbG3P27RecordsVERSIONWork.seed();
            List<SObject> records = NbG3P27RecordsVERSIONWork.page().getRecords();
            result = 'size=' + records.size() + ';name=' + (records.isEmpty() ? '<none>' : String.valueOf(records[0].get('Name')));
        } catch (Exception error) {
            result = error.getTypeName() + ': ' + error.getMessage();
        }
        return result;
    }
}
